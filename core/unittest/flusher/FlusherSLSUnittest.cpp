// Copyright 2023 iLogtail Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

#include <memory>
#include <random>
#include <string>

#include "gflags/gflags.h"
#include "json/json.h"

#include "TagConstants.h"
#include "app_config/AppConfig.h"
#include "collection_pipeline/CollectionPipeline.h"
#include "collection_pipeline/CollectionPipelineContext.h"
#include "collection_pipeline/queue/ExactlyOnceQueueManager.h"
#include "collection_pipeline/queue/ProcessQueueManager.h"
#include "collection_pipeline/queue/QueueKeyManager.h"
#include "collection_pipeline/queue/SLSSenderQueueItem.h"
#include "collection_pipeline/queue/SenderQueueManager.h"
#include "collection_pipeline/serializer/SLSSerializer.h"
#include "common/HashUtil.h"
#include "common/JsonUtil.h"
#include "common/LogtailCommonFlags.h"
#include "common/StringTools.h"
#include "common/compression/CompressorFactory.h"
#include "common/http/Constant.h"
#include "monitor/Monitor.h"
#include "plugin/flusher/sls/FlusherSLS.h"
#include "plugin/flusher/sls/PackIdManager.h"
#include "plugin/flusher/sls/SLSClientManager.h"
#include "plugin/flusher/sls/SLSConstant.h"
#include "protobuf/models/ProtocolConversion.h"
#include "protobuf/models/pipeline_event_group.pb.h"
#include "unittest/Unittest.h"
#ifdef __ENTERPRISE__
#include "config/provider/EnterpriseConfigProvider.h"
#include "plugin/flusher/sls/EnterpriseCredentialsProvider.h"
#include "unittest/flusher/SLSNetworkRequestMock.h"
#endif

DECLARE_FLAG_INT32(batch_send_interval);
DECLARE_FLAG_INT32(merge_log_count_limit);
DECLARE_FLAG_INT32(batch_send_metric_size);
DECLARE_FLAG_INT32(max_send_log_group_size);
DECLARE_FLAG_DOUBLE(sls_serialize_size_expansion_ratio);
DECLARE_FLAG_BOOL(send_prefer_real_ip);
DECLARE_FLAG_BOOL(enable_metricstore_channel);
DECLARE_FLAG_STRING(default_access_key_id);
DECLARE_FLAG_STRING(default_access_key);

using namespace std;

namespace logtail {

class FailingEventGroupListSerializer : public Serializer<vector<CompressedLogGroup>> {
public:
    explicit FailingEventGroupListSerializer(Flusher* f) : Serializer<vector<CompressedLogGroup>>(f) {}

private:
    bool Serialize(vector<CompressedLogGroup>&&, string&, string& errorMsg) override {
        errorMsg = "mock serialize fail";
        return false;
    }
};

class FlusherSLSUnittest : public testing::Test {
public:
    void OnSuccessfulInit();
    void OnFailedInit();
    void OnPipelineUpdate();
    void TestBuildRequest();
    void TestSend();
    void TestFlush();
    void TestFlushAll();
    void TestSerializeAndPushAllEmptyGroups();
    void TestSerializeAndPushGroupListSerializeFail();
    void OnGoPipelineSend();
    void TestSendPipelineEventGroup();
    void TestSendMetricNamesUnchanged();
    void TestSendPipelineEventGroupProfile();
    void TestSendPipelineEventGroupSourcePackId();

protected:
    static void SetUpTestCase() {
#ifdef __ENTERPRISE__
        EnterpriseSLSClientManager::GetInstance()->mDoProbeNetwork = ProbeNetworkMock::DoProbeNetwork;
        EnterpriseSLSClientManager::GetInstance()->mGetEndpointRealIp = GetRealIpMock::GetEndpointRealIp;
#endif
    }

    void SetUp() override {
        ctx.SetConfigName("test_config");
        ctx.SetPipeline(pipeline);
    }

    void TearDown() override {
        PackIdManager::GetInstance()->mPackIdSeq.clear();
        QueueKeyManager::GetInstance()->Clear();
        SenderQueueManager::GetInstance()->Clear();
        ExactlyOnceQueueManager::GetInstance()->Clear();
#ifdef __ENTERPRISE__
        EnterpriseSLSClientManager::GetInstance()->Clear();
#endif
    }

private:
    CollectionPipeline pipeline;
    CollectionPipelineContext ctx;
};

void FlusherSLSUnittest::OnSuccessfulInit() {
    unique_ptr<FlusherSLS> flusher;
    Json::Value configJson, optionalGoPipelineJson, optionalGoPipeline;
    string configStr, optionalGoPipelineStr, errorMsg;

    // only mandatory param
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
#ifndef __ENTERPRISE__
    configJson["Endpoint"] = "test_region.log.aliyuncs.com";
#endif
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_TRUE(optionalGoPipeline.isNull());
    APSARA_TEST_EQUAL("test_project", flusher->mProject);
    APSARA_TEST_EQUAL("test_logstore", flusher->mLogstore);
    APSARA_TEST_EQUAL(STRING_FLAG(default_region_name), flusher->mRegion);
#ifndef __ENTERPRISE__
    APSARA_TEST_EQUAL("test_region.log.aliyuncs.com", flusher->mEndpoint);
#endif
    APSARA_TEST_EQUAL("", flusher->mAliuid);
    APSARA_TEST_EQUAL(sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_LOGS, flusher->mTelemetryType);
    APSARA_TEST_TRUE(flusher->mShardHashKeys.empty());
    APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(merge_log_count_limit)),
                      flusher->mBatcher.GetEventFlushStrategy().GetMinCnt());
    APSARA_TEST_EQUAL(
        static_cast<uint32_t>(INT32_FLAG(max_send_log_group_size) / DOUBLE_FLAG(sls_serialize_size_expansion_ratio)),
        flusher->mBatcher.GetEventFlushStrategy().GetMaxSizeBytes());
    APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(batch_send_metric_size)),
                      flusher->mBatcher.GetEventFlushStrategy().GetMinSizeBytes());
    uint32_t timeout = static_cast<uint32_t>(INT32_FLAG(batch_send_interval)) / 2;
    APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(batch_send_interval)) - timeout,
                      flusher->mBatcher.GetEventFlushStrategy().GetTimeoutSecs());
    APSARA_TEST_TRUE(flusher->mBatcher.GetGroupFlushStrategy().has_value());
    APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(batch_send_metric_size)),
                      flusher->mBatcher.GetGroupFlushStrategy()->GetMinSizeBytes());
    APSARA_TEST_EQUAL(timeout, flusher->mBatcher.GetGroupFlushStrategy()->GetTimeoutSecs());
    APSARA_TEST_TRUE(flusher->mGroupSerializer);
    APSARA_TEST_TRUE(flusher->mGroupListSerializer);
    APSARA_TEST_EQUAL(CompressType::LZ4, flusher->mCompressor->GetCompressType());
    APSARA_TEST_EQUAL(QueueKeyManager::GetInstance()->GetKey("test_config-flusher_sls-test_project#test_logstore"),
                      flusher->GetQueueKey());
    auto que = SenderQueueManager::GetInstance()->GetQueue(flusher->GetQueueKey());
    APSARA_TEST_NOT_EQUAL(nullptr, que);
    APSARA_TEST_FALSE(que->GetRateLimiter().has_value());
    APSARA_TEST_EQUAL(3U, que->GetConcurrencyLimiters().size());

    // valid optional param
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "Aliuid": "123456789",
            "TelemetryType": "logs",
            "ShardHashKeys": [
                "__source__"
            ],
            "ExtraHeaders": {
                "x-header-key": "value"
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
#ifndef __ENTERPRISE__
    configJson["EndpointMode"] = "default";
#endif
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL("test_region", flusher->mRegion);
#ifdef __ENTERPRISE__
    APSARA_TEST_EQUAL("123456789", flusher->mAliuid);
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mEndpointMode);
#else
    APSARA_TEST_EQUAL("", flusher->mAliuid);
#endif
    APSARA_TEST_EQUAL("test_region.log.aliyuncs.com", flusher->mEndpoint);
    APSARA_TEST_EQUAL(sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_LOGS, flusher->mTelemetryType);
    APSARA_TEST_EQUAL(1U, flusher->mShardHashKeys.size());
    APSARA_TEST_EQUAL("__source__", flusher->mShardHashKeys[0]);
    APSARA_TEST_EQUAL(1U, flusher->mExtraHeaders.size());
    APSARA_TEST_EQUAL("value", flusher->mExtraHeaders["x-header-key"]);
    SenderQueueManager::GetInstance()->Clear();

    // invalid optional param
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": true,
            "Aliuid": true,
            "TelemetryType": true,
            "ShardHashKeys": true,
            "ExtraHeaders": true
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
#ifdef __ENTERPRISE__
    configJson["EndpointMode"] = true;
    configJson["Endpoint"] = true;
#else
    configJson["Endpoint"] = "test_region.log.aliyuncs.com";
#endif
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(STRING_FLAG(default_region_name), flusher->mRegion);
#ifdef __ENTERPRISE__
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mEndpointMode);
    APSARA_TEST_EQUAL("", flusher->mEndpoint);
#endif
    APSARA_TEST_EQUAL("", flusher->mAliuid);
    APSARA_TEST_EQUAL(sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_LOGS, flusher->mTelemetryType);
    APSARA_TEST_TRUE(flusher->mShardHashKeys.empty());
    APSARA_TEST_TRUE(flusher->mExtraHeaders.empty());
    SenderQueueManager::GetInstance()->Clear();

#ifdef __ENTERPRISE__
    // region
    EnterpriseConfigProvider::GetInstance()->mIsPrivateCloud = true;
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(STRING_FLAG(default_region_name), flusher->mRegion);
    EnterpriseConfigProvider::GetInstance()->mIsPrivateCloud = false;
    SenderQueueManager::GetInstance()->Clear();
#endif

#ifdef __ENTERPRISE__
    // EndpointMode && Endpoint
    EnterpriseSLSClientManager::GetInstance()->Clear();
    // Endpoint ignored in accelerate mode
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "EndpointMode": "accelerate",
            "Endpoint": "  test_region.log.aliyuncs.com   "
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(EndpointMode::ACCELERATE, flusher->mEndpointMode);
    APSARA_TEST_EQUAL(EnterpriseSLSClientManager::GetInstance()->mRegionCandidateEndpointsMap.end(),
                      EnterpriseSLSClientManager::GetInstance()->mRegionCandidateEndpointsMap.find("test_region"));
    APSARA_TEST_EQUAL(flusher->mProject, flusher->mCandidateDomainsInfo->GetProject());
    APSARA_TEST_EQUAL(flusher->mRegion, flusher->mCandidateDomainsInfo->GetRegion());
    APSARA_TEST_EQUAL(EndpointMode::ACCELERATE, flusher->mCandidateDomainsInfo->GetMode());
    SenderQueueManager::GetInstance()->Clear();

    // region remote endpoints not existed
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "EndpointMode": "unknown",
            "Endpoint": "  test_region.log.aliyuncs.com   "
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mEndpointMode);
    auto& endpoints
        = EnterpriseSLSClientManager::GetInstance()->mRegionCandidateEndpointsMap["test_region"].mRemoteEndpoints;
    APSARA_TEST_EQUAL(1U, endpoints.size());
    APSARA_TEST_EQUAL("test_region.log.aliyuncs.com", endpoints[0]);
    APSARA_TEST_EQUAL(flusher->mProject, flusher->mCandidateDomainsInfo->GetProject());
    APSARA_TEST_EQUAL(flusher->mRegion, flusher->mCandidateDomainsInfo->GetRegion());
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mCandidateDomainsInfo->GetMode());
    SenderQueueManager::GetInstance()->Clear();

    // region remote endpoints existed
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "EndpointMode": "default",
            "Endpoint": "  test_region-intranet.log.aliyuncs.com   "
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mEndpointMode);
    endpoints = EnterpriseSLSClientManager::GetInstance()->mRegionCandidateEndpointsMap["test_region"].mRemoteEndpoints;
    APSARA_TEST_EQUAL(2U, endpoints.size());
    APSARA_TEST_EQUAL("test_region.log.aliyuncs.com", endpoints[0]);
    APSARA_TEST_EQUAL("test_region-intranet.log.aliyuncs.com", endpoints[1]);
    APSARA_TEST_EQUAL(flusher->mProject, flusher->mCandidateDomainsInfo->GetProject());
    APSARA_TEST_EQUAL(flusher->mRegion, flusher->mCandidateDomainsInfo->GetRegion());
    APSARA_TEST_EQUAL(EndpointMode::DEFAULT, flusher->mCandidateDomainsInfo->GetMode());
    SenderQueueManager::GetInstance()->Clear();
#endif

#ifndef __ENTERPRISE__
    // Endpoint
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "  test_region.log.aliyuncs.com   "
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL("test_region.log.aliyuncs.com", flusher->mEndpoint);
    SenderQueueManager::GetInstance()->Clear();
#endif

    // TelemetryType
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "TelemetryType": "metrics"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_METRICS, flusher->mTelemetryType);
    SenderQueueManager::GetInstance()->Clear();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "TelemetryType": "unknown"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_LOGS, flusher->mTelemetryType);
    SenderQueueManager::GetInstance()->Clear();

    // ShardHashKeys
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "ShardHashKeys": [
                "__source__"
            ]
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    ctx.SetExactlyOnceFlag(true);
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_TRUE(flusher->mShardHashKeys.empty());
    ctx.SetExactlyOnceFlag(false);
    SenderQueueManager::GetInstance()->Clear();

    // ExtraHeaders
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "ExtraHeaders": {
                "x-header-key": "value"
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    ctx.SetExactlyOnceFlag(true);
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(1U, flusher->mExtraHeaders.size());
    APSARA_TEST_EQUAL("value", flusher->mExtraHeaders["x-header-key"]);
    ctx.SetExactlyOnceFlag(false);
    SenderQueueManager::GetInstance()->Clear();

    // group batch && sender queue
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "ShardHashKeys": [
                "__source__"
            ]
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_FALSE(flusher->mBatcher.GetGroupFlushStrategy().has_value());
    SenderQueueManager::GetInstance()->Clear();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    ctx.SetExactlyOnceFlag(true);
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_FALSE(flusher->mBatcher.GetGroupFlushStrategy().has_value());
    APSARA_TEST_EQUAL(nullptr, SenderQueueManager::GetInstance()->GetQueue(flusher->GetQueueKey()));
    ctx.SetExactlyOnceFlag(false);
    SenderQueueManager::GetInstance()->Clear();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "TelemetryType": "metrics"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_FALSE(flusher->mBatcher.GetGroupFlushStrategy().has_value());
    SenderQueueManager::GetInstance()->Clear();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "TelemetryType": "metrics_multivalue"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_FALSE(flusher->mBatcher.GetGroupFlushStrategy().has_value());
    SenderQueueManager::GetInstance()->Clear();

    // apm
    std::vector<std::string> apmConfigStr = {R"(
        {
            "Type": "flusher_sls",
            "TelemetryType": "arms_traces",
            "Project": "test_project",
            "Region": "test_region",
            "Endpoint": "test_endpoint",
            "Match": {
                "Type": "tag",
                "Key": "data_type",
                "Value": "trace"
            }
        }
    )",
                                             R"(
        {
            "Type": "flusher_sls",
            "TelemetryType": "arms_metrics",
            "Project": "test_project",
            "Region": "test_region",
            "Endpoint": "test_endpoint",
            "Match": {
                "Type": "tag",
                "Key": "data_type",
                "Value": "metric"
            }
        }
    )",
                                             R"(
        {
            "Type": "flusher_sls",
            "TelemetryType": "arms_agentinfo",
            "Project": "test_project",
            "Region": "test_region",
            "Endpoint": "test_endpoint",
            "Match": {
                "Type": "tag",
                "Key": "data_type",
                "Value": "agent_info"
            }
        }
    )"};
    std::vector<std::string> apmSubpath = {APM_TRACES_URL, APM_METRICS_URL, APM_AGENTINFOS_URL};
    std::vector<sls_logs::SlsTelemetryType> apmTelemetryTypes = {
        sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_APM_TRACES,
        sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_APM_METRICS,
        sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_APM_AGENTINFOS,
    };
    for (size_t ii = 0; ii < apmConfigStr.size(); ii++) {
        auto& cfg = apmConfigStr[ii];
        APSARA_TEST_TRUE(ParseJsonTable(cfg, configJson, errorMsg));
        flusher.reset(new FlusherSLS());
        flusher->SetContext(ctx);
        flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
        APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
        flusher->CommitMetricsRecordRef();
        APSARA_TEST_EQUAL(flusher->mSubpath, apmSubpath[ii]);
        APSARA_TEST_EQUAL(flusher->mTelemetryType, apmTelemetryTypes[ii]);
        SenderQueueManager::GetInstance()->Clear();
    }

    // go param
    ctx.SetIsFlushingThroughGoPipelineFlag(true);
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "cn-hangzhou",
            "Endpoint": "cn-hangzhou.log.aliyuncs.com"
        }
    )";
    optionalGoPipelineStr = R"(
        {
            "flushers": [
                {
                    "type": "flusher_sls/4",
                    "detail": {}
                }
            ]
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    APSARA_TEST_TRUE(ParseJsonTable(optionalGoPipelineStr, optionalGoPipelineJson, errorMsg));
    pipeline.mPluginID.store(4);
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_TRUE(optionalGoPipelineJson == optionalGoPipeline);
    optionalGoPipeline.clear();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "EnableShardHash": false
        }
    )";
    optionalGoPipelineStr = R"(
        {
            "flushers": [
                {
                    "type": "flusher_sls/4",
                    "detail": {
                        "EnableShardHash": false
                    }
                }
            ]
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    APSARA_TEST_TRUE(ParseJsonTable(optionalGoPipelineStr, optionalGoPipelineJson, errorMsg));
    pipeline.mPluginID.store(4);
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
    APSARA_TEST_EQUAL(optionalGoPipelineJson.toStyledString(), optionalGoPipeline.toStyledString());
    ctx.SetIsFlushingThroughGoPipelineFlag(false);
    SenderQueueManager::GetInstance()->Clear();
}

void FlusherSLSUnittest::OnFailedInit() {
    unique_ptr<FlusherSLS> flusher;
    Json::Value configJson, optionalGoPipeline;
    string configStr, errorMsg;

    // invalid Project
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Logstore": "test_logstore",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": true,
            "Logstore": "test_logstore",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();

    // invalid Logstore
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": true,
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();

#ifndef __ENTERPRISE__
    // invalid Endpoint
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Endpoint": true
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    flusher.reset(new FlusherSLS());
    flusher->SetContext(ctx);
    flusher->CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_FALSE(flusher->Init(configJson, optionalGoPipeline));
    flusher->CommitMetricsRecordRef();
#endif
}

void FlusherSLSUnittest::OnPipelineUpdate() {
    CollectionPipelineContext ctx1;
    ctx1.SetConfigName("test_config_1");

    Json::Value configJson, optionalGoPipeline;
    FlusherSLS flusher1;
    flusher1.SetContext(ctx1);
    flusher1.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    string configStr, errorMsg;

    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com"
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    APSARA_TEST_TRUE(flusher1.Init(configJson, optionalGoPipeline));
    flusher1.CommitMetricsRecordRef();
    APSARA_TEST_TRUE(flusher1.Start());
    APSARA_TEST_EQUAL(1U, FlusherSLS::sProjectRefCntMap.size());

    {
        CollectionPipelineContext ctx2;
        ctx2.SetConfigName("test_config_2");
        FlusherSLS flusher2;
        flusher2.SetContext(ctx2);
        flusher2.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project_2",
                "Logstore": "test_logstore_2",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789"
            }
        )";
        APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
        APSARA_TEST_TRUE(flusher2.Init(configJson, optionalGoPipeline));
        flusher2.CommitMetricsRecordRef();

        APSARA_TEST_TRUE(flusher1.Stop(false));
        APSARA_TEST_TRUE(FlusherSLS::sProjectRefCntMap.empty());
        APSARA_TEST_TRUE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher1.GetQueueKey()));

        APSARA_TEST_TRUE(flusher2.Start());
        APSARA_TEST_EQUAL(1U, FlusherSLS::sProjectRefCntMap.size());
        APSARA_TEST_TRUE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher1.GetQueueKey()));
        APSARA_TEST_FALSE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher2.GetQueueKey()));
        flusher2.Stop(true);
        flusher1.Start();
    }
    {
        CollectionPipelineContext ctx2;
        ctx2.SetConfigName("test_config_1");
        FlusherSLS flusher2;
        flusher2.SetContext(ctx2);
        flusher2.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project",
                "Logstore": "test_logstore",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789"
            }
        )";
        APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
        APSARA_TEST_TRUE(flusher2.Init(configJson, optionalGoPipeline));
        flusher2.CommitMetricsRecordRef();

        APSARA_TEST_TRUE(flusher1.Stop(false));
        APSARA_TEST_TRUE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher1.GetQueueKey()));

        APSARA_TEST_TRUE(flusher2.Start());
        APSARA_TEST_FALSE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher1.GetQueueKey()));
        APSARA_TEST_FALSE(SenderQueueManager::GetInstance()->IsQueueMarkedDeleted(flusher2.GetQueueKey()));
        flusher2.Stop(true);
    }
}

void FlusherSLSUnittest::TestBuildRequest() {
#ifdef __ENTERPRISE__
    EnterpriseSLSClientManager::GetInstance()->UpdateLocalRegionEndpointsAndHttpsInfo("test_region",
                                                                                      {kAccelerationDataEndpoint});
    EnterpriseSLSClientManager::GetInstance()->UpdateRemoteRegionEndpoints(
        "test_region", {"test_region-intranet.log.aliyuncs.com", "test_region.log.aliyuncs.com"});
    EnterpriseSLSClientManager::GetInstance()->UpdateRemoteRegionEndpoints(
        "test_region-b", {"test_region-b-intranet.log.aliyuncs.com", "test_region-b.log.aliyuncs.com"});
#endif
    Json::Value configJson, optionalGoPipeline;
    string errorMsg;
    string configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region-b",
            "Aliuid": "1234567890",
            "Endpoint": "test_endpoint",
            "ExtraHeaders": {
                "x-header-key": "value"
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, configJson, errorMsg));
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    APSARA_TEST_TRUE(flusher.Init(configJson, optionalGoPipeline));
    flusher.CommitMetricsRecordRef();

    string body = "hello, world!";
    string bodyLenStr = to_string(body.size());
    uint32_t rawSize = 100;
    string rawSizeStr = "100";

    SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);
    unique_ptr<HttpSinkRequest> req;
    bool keepItem = false;
    string errMsg;
#ifdef __ENTERPRISE__
    {
        // empty ak, first try
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        // empty ak, second try
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(nullptr, req);
        APSARA_TEST_TRUE(keepItem);
    }
    auto provider = std::make_unique<StaticCredentialsProvider>("test_ak", "test_sk");
    provider->SetAuthType(AuthType::ANONYMOUS);
    EnterpriseSLSClientManager::GetInstance()->SetCredentialsProvider("1234567890", std::move(provider));
    {
        // no available host, uninitialized
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(nullptr, req);
        APSARA_TEST_TRUE(keepItem);
        APSARA_TEST_EQUAL(static_cast<uint32_t>(AppConfig::GetInstance()->GetSendRequestConcurrency()),
                          FlusherSLS::GetRegionConcurrencyLimiter(flusher.mRegion)->GetCurrentLimit());
    }
    {
        // no available host, initialized
        flusher.mCandidateDomainsInfo->SetInitialized();
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(nullptr, req);
        APSARA_TEST_TRUE(keepItem);
        APSARA_TEST_EQUAL(static_cast<uint32_t>(AppConfig::GetInstance()->GetSendRequestConcurrency()),
                          FlusherSLS::GetRegionConcurrencyLimiter(flusher.mRegion)->GetCurrentLimit());
    }
    EnterpriseSLSClientManager::GetInstance()->UpdateDomainLatency("test_project",
                                                                   EndpointMode::DEFAULT,
                                                                   "test_project.test_region-b.log.aliyuncs.com",
                                                                   chrono::milliseconds(100));
    flusher.mCandidateDomainsInfo->SelectBestDomain();
#endif
    // log telemetry type
    {
        // normal
        auto provider = std::make_unique<StaticCredentialsProvider>(STRING_FLAG(default_access_key_id),
                                                                    STRING_FLAG(default_access_key));
        provider->SetAuthType(AuthType::AK);
        SLSClientManager::GetInstance()->mCredentialsProvider = std::move(provider);
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL("/logstores/test_logstore/shards/lb", req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(12U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    // arms_traces telemetry type
    {
        flusher.mTelemetryType = sls_logs::SLS_TELEMETRY_TYPE_APM_TRACES;
        flusher.mSubpath = APM_TRACES_URL;
        // normal
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);

        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL(APM_TRACES_URL, req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(15U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(14U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    // arms_metrics telemetry type
    {
        flusher.mTelemetryType = sls_logs::SLS_TELEMETRY_TYPE_APM_METRICS;
        flusher.mSubpath = APM_METRICS_URL;
        // normal
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);

        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL(APM_METRICS_URL, req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(15U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(14U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    // arms_agentinfo telemetry type
    {
        flusher.mTelemetryType = sls_logs::SLS_TELEMETRY_TYPE_APM_AGENTINFOS;
        flusher.mSubpath = APM_AGENTINFOS_URL;
        // normal
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);

        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL(APM_AGENTINFOS_URL, req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(15U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(14U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    flusher.mTelemetryType = sls_logs::SLS_TELEMETRY_TYPE_LOGS;

    {
        // event group list
        SLSSenderQueueItem item("hello, world!",
                                rawSize,
                                &flusher,
                                flusher.GetQueueKey(),
                                flusher.mLogstore,
                                RawDataType::EVENT_GROUP_LIST);
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL("/logstores/test_logstore/shards/lb", req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(14U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL(LOG_MODE_BATCH_GROUP, req->mHeader[X_LOG_MODE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    {
        // shard hash
        SLSSenderQueueItem item("hello, world!",
                                rawSize,
                                &flusher,
                                flusher.GetQueueKey(),
                                flusher.mLogstore,
                                RawDataType::EVENT_GROUP,
                                "hash_key");
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL("/logstores/test_logstore/shards/route", req->mUrl);
        map<string, string> params{{"key", "hash_key"}};
        APSARA_TEST_EQUAL(GetQueryString(params), req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(12U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    {
        // exactly once
        auto cpt = make_shared<RangeCheckpoint>();
        cpt->index = 0;
        cpt->data.set_hash_key("hash_key_0");
        cpt->data.set_sequence_id(1);
        SLSSenderQueueItem item("hello, world!",
                                rawSize,
                                &flusher,
                                flusher.GetQueueKey(),
                                flusher.mLogstore,
                                RawDataType::EVENT_GROUP,
                                "hash_key_0",
                                std::move(cpt));
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL("/logstores/test_logstore/shards/route", req->mUrl);
        map<string, string> params{{"key", "hash_key_0"}, {"seqid", "1"}};
        APSARA_TEST_EQUAL(GetQueryString(params), req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(12U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    // metric telemtery type
    flusher.mTelemetryType = sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_METRICS;
    {
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
#ifdef __ENTERPRISE__
        APSARA_TEST_FALSE(req->mHTTPSFlag);
#else
        APSARA_TEST_TRUE(req->mHTTPSFlag);
#endif
        APSARA_TEST_EQUAL("/prometheus/test_project/test_logstore/api/v1/write", req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
#else
        APSARA_TEST_EQUAL(12U, req->mHeader.size());
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHeader[HOST]);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHeader[HOST]);
#endif
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
#endif
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", req->mHost);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", req->mHost);
#endif
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL(80, req->mPort);
#else
        APSARA_TEST_EQUAL(443, req->mPort);
#endif
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
#ifdef __ENTERPRISE__
        APSARA_TEST_EQUAL("test_project.test_region-b.log.aliyuncs.com", item.mCurrentDomain);
#else
        APSARA_TEST_EQUAL("test_project.test_endpoint", item.mCurrentDomain);
#endif
    }
    flusher.mTelemetryType = sls_logs::SlsTelemetryType::SLS_TELEMETRY_TYPE_LOGS;
#ifdef __ENTERPRISE__
    {
        // region mode changed
        EnterpriseSLSClientManager::GetInstance()->CopyLocalRegionEndpointsAndHttpsInfoIfNotExisted("test_region",
                                                                                                    "test_region-b");
        auto old = flusher.mCandidateDomainsInfo.get();
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_NOT_EQUAL(old, flusher.mCandidateDomainsInfo.get());

        EnterpriseSLSClientManager::GetInstance()->UpdateDomainLatency("test_project",
                                                                       EndpointMode::ACCELERATE,
                                                                       "test_project." + kAccelerationDataEndpoint,
                                                                       chrono::milliseconds(10));
        flusher.mCandidateDomainsInfo->SelectBestDomain();
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL("test_project." + kAccelerationDataEndpoint, req->mHost);
    }
    // real ip
    BOOL_FLAG(send_prefer_real_ip) = true;
    {
        // ip not empty
        EnterpriseSLSClientManager::GetInstance()->SetRealIp("test_region-b", "192.168.0.1");
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL(HTTP_POST, req->mMethod);
        APSARA_TEST_FALSE(req->mHTTPSFlag);
        APSARA_TEST_EQUAL("/logstores/test_logstore/shards/lb", req->mUrl);
        APSARA_TEST_EQUAL("", req->mQueryString);
        APSARA_TEST_EQUAL(13U, req->mHeader.size());
        APSARA_TEST_EQUAL("test_project.192.168.0.1", req->mHeader[HOST]);
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
        APSARA_TEST_EQUAL("192.168.0.1", req->mHost);
        APSARA_TEST_EQUAL(80, req->mPort);
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_TRUE(item.mUseIPFlag);
        APSARA_TEST_EQUAL("192.168.0.1", item.mCurrentDomain);
    }
    {
        // ip empty
        EnterpriseSLSClientManager::GetInstance()->SetRealIp("test_region-b", "");
        SLSSenderQueueItem item("hello, world!", rawSize, &flusher, flusher.GetQueueKey(), flusher.mLogstore);
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL("test_project." + kAccelerationDataEndpoint, req->mHeader[HOST]);
        APSARA_TEST_EQUAL(SLSClientManager::GetInstance()->GetUserAgent(), req->mHeader[USER_AGENT]);
        APSARA_TEST_FALSE(req->mHeader[DATE].empty());
        APSARA_TEST_EQUAL(TYPE_LOG_PROTOBUF, req->mHeader[CONTENT_TYPE]);
        APSARA_TEST_EQUAL(bodyLenStr, req->mHeader[CONTENT_LENGTH]);
        APSARA_TEST_EQUAL(CalcMD5(req->mBody), req->mHeader[CONTENT_MD5]);
        APSARA_TEST_EQUAL(LOG_API_VERSION, req->mHeader[X_LOG_APIVERSION]);
        APSARA_TEST_EQUAL(HMAC_SHA1, req->mHeader[X_LOG_SIGNATUREMETHOD]);
        APSARA_TEST_EQUAL("lz4", req->mHeader[X_LOG_COMPRESSTYPE]);
        APSARA_TEST_EQUAL(rawSizeStr, req->mHeader[X_LOG_BODYRAWSIZE]);
        APSARA_TEST_EQUAL("value", req->mHeader["x-header-key"]);
        APSARA_TEST_EQUAL(MD5_SHA1_SALT_KEYPROVIDER, req->mHeader[X_LOG_KEYPROVIDER]);
        APSARA_TEST_FALSE(req->mHeader[AUTHORIZATION].empty());
        APSARA_TEST_EQUAL(body, req->mBody);
        APSARA_TEST_EQUAL("test_project." + kAccelerationDataEndpoint, req->mHost);
        APSARA_TEST_EQUAL(80, req->mPort);
        APSARA_TEST_EQUAL(static_cast<uint32_t>(INT32_FLAG(default_http_request_timeout_sec)), req->mTimeout);
        APSARA_TEST_EQUAL(1U, req->mMaxTryCnt);
        APSARA_TEST_FALSE(req->mFollowRedirects);
        APSARA_TEST_EQUAL(&item, req->mItem);
        APSARA_TEST_FALSE(item.mUseIPFlag);
        APSARA_TEST_EQUAL("test_project." + kAccelerationDataEndpoint, item.mCurrentDomain);
    }
    {
        // ip empty, and region mode changed
        auto& endpoints = EnterpriseSLSClientManager::GetInstance()->mRegionCandidateEndpointsMap["test_region-b"];
        endpoints.mMode = EndpointMode::CUSTOM;
        endpoints.mLocalEndpoints = {"custom.endpoint"};

        auto old = flusher.mCandidateDomainsInfo.get();
        APSARA_TEST_FALSE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_NOT_EQUAL(old, flusher.mCandidateDomainsInfo.get());

        EnterpriseSLSClientManager::GetInstance()->UpdateDomainLatency(
            "test_project", EndpointMode::CUSTOM, "test_project.custom.endpoint", chrono::milliseconds(10));
        flusher.mCandidateDomainsInfo->SelectBestDomain();
        APSARA_TEST_TRUE(flusher.BuildRequest(&item, req, &keepItem, &errMsg));
        APSARA_TEST_EQUAL("test_project.custom.endpoint", req->mHost);
    }
    BOOL_FLAG(send_prefer_real_ip) = false;
#endif
}

void FlusherSLSUnittest::TestSend() {
    {
        // exactly once enabled
        // create flusher
        Json::Value configJson, optionalGoPipeline;
        string configStr, errorMsg;
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project",
                "Logstore": "test_logstore",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789"
            }
        )";
        ParseJsonTable(configStr, configJson, errorMsg);
        FlusherSLS flusher;
        CollectionPipelineContext ctx;
        ctx.SetConfigName("test_config");
        ctx.SetExactlyOnceFlag(true);
        flusher.SetContext(ctx);
        flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        flusher.Init(configJson, optionalGoPipeline);
        flusher.CommitMetricsRecordRef();

        // create exactly once queue
        vector<RangeCheckpointPtr> checkpoints;
        for (size_t i = 0; i < 2; ++i) {
            auto cpt = make_shared<RangeCheckpoint>();
            cpt->index = i;
            cpt->data.set_hash_key("hash_key_" + ToString(i));
            cpt->data.set_sequence_id(0);
            checkpoints.emplace_back(cpt);
        }
        QueueKey eooKey = QueueKeyManager::GetInstance()->GetKey("eoo");
        ExactlyOnceQueueManager::GetInstance()->CreateOrUpdateQueue(
            eooKey, ProcessQueueManager::sMaxPriority, flusher.GetContext(), checkpoints);

        {
            // replayed group
            PipelineEventGroup group(make_shared<SourceBuffer>());
            group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
            group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
            group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
            group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
            auto cpt = make_shared<RangeCheckpoint>();
            cpt->index = 1;
            cpt->fbKey = eooKey;
            cpt->data.set_hash_key("hash_key_1");
            cpt->data.set_sequence_id(0);
            cpt->data.set_read_offset(0);
            cpt->data.set_read_length(10);
            group.SetExactlyOnceCheckpoint(cpt);
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567890);
            e->SetContent(string("content_key"), string("content_value"));

            APSARA_TEST_TRUE(flusher.Send(std::move(group)));
            vector<SenderQueueItem*> res;
            ExactlyOnceQueueManager::GetInstance()->GetAvailableSenderQueueItems(res, 80);
            APSARA_TEST_EQUAL(1U, res.size());
            auto item = static_cast<SLSSenderQueueItem*>(res[0]);
            APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP, item->mType);
            APSARA_TEST_FALSE(item->mBufferOrNot);
            APSARA_TEST_EQUAL(&flusher, item->mFlusher);
            APSARA_TEST_EQUAL(eooKey, item->mQueueKey);
            APSARA_TEST_EQUAL("hash_key_1", item->mShardHashKey);
            APSARA_TEST_EQUAL(flusher.mLogstore, item->mLogstore);
            APSARA_TEST_EQUAL(cpt, item->mExactlyOnceCheckpoint);

            auto compressor
                = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);
            string output, errorMsg;
            output.resize(item->mRawSize);
            APSARA_TEST_TRUE(compressor->UnCompress(item->mData, output, errorMsg));

            sls_logs::LogGroup logGroup;
            APSARA_TEST_TRUE(logGroup.ParseFromString(output));
            APSARA_TEST_EQUAL("topic", logGroup.topic());
            APSARA_TEST_EQUAL("uuid", logGroup.machineuuid());
            APSARA_TEST_EQUAL("172.0.0.1", logGroup.source());
            APSARA_TEST_EQUAL(1, logGroup.logtags_size());
            APSARA_TEST_EQUAL("__pack_id__", logGroup.logtags(0).key());
            APSARA_TEST_EQUAL(1, logGroup.logs_size());
            APSARA_TEST_EQUAL(1234567890U, logGroup.logs(0).time());
            APSARA_TEST_EQUAL(1, logGroup.logs(0).contents_size());
            APSARA_TEST_EQUAL("content_key", logGroup.logs(0).contents(0).key());
            APSARA_TEST_EQUAL("content_value", logGroup.logs(0).contents(0).value());

            ExactlyOnceQueueManager::GetInstance()->RemoveSenderQueueItem(eooKey, item);
        }
        {
            // non-replay group
            flusher.mBatcher.GetEventFlushStrategy().SetMinCnt(1);
            PipelineEventGroup group(make_shared<SourceBuffer>());
            group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
            group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
            group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
            group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
            auto cpt = make_shared<RangeCheckpoint>();
            cpt->fbKey = eooKey;
            cpt->data.set_read_offset(0);
            cpt->data.set_read_length(10);
            group.SetExactlyOnceCheckpoint(cpt);
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567890);
            e->SetContent(string("content_key"), string("content_value"));

            APSARA_TEST_TRUE(flusher.Send(std::move(group)));
            vector<SenderQueueItem*> res;
            ExactlyOnceQueueManager::GetInstance()->GetAvailableSenderQueueItems(res, 80);
            APSARA_TEST_EQUAL(1U, res.size());
            auto item = static_cast<SLSSenderQueueItem*>(res[0]);
            APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP, item->mType);
            APSARA_TEST_FALSE(item->mBufferOrNot);
            APSARA_TEST_EQUAL(&flusher, item->mFlusher);
            APSARA_TEST_EQUAL(eooKey, item->mQueueKey);
            APSARA_TEST_EQUAL("hash_key_0", item->mShardHashKey);
            APSARA_TEST_EQUAL(flusher.mLogstore, item->mLogstore);
            APSARA_TEST_EQUAL(checkpoints[0], item->mExactlyOnceCheckpoint);

            auto compressor
                = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);
            string output, errorMsg;
            output.resize(item->mRawSize);
            APSARA_TEST_TRUE(compressor->UnCompress(item->mData, output, errorMsg));

            sls_logs::LogGroup logGroup;
            APSARA_TEST_TRUE(logGroup.ParseFromString(output));
            APSARA_TEST_EQUAL("topic", logGroup.topic());
            APSARA_TEST_EQUAL("uuid", logGroup.machineuuid());
            APSARA_TEST_EQUAL("172.0.0.1", logGroup.source());
            APSARA_TEST_EQUAL(1, logGroup.logtags_size());
            APSARA_TEST_EQUAL("__pack_id__", logGroup.logtags(0).key());
            APSARA_TEST_EQUAL(1, logGroup.logs_size());
            APSARA_TEST_EQUAL(1234567890U, logGroup.logs(0).time());
            APSARA_TEST_EQUAL(1, logGroup.logs(0).contents_size());
            APSARA_TEST_EQUAL("content_key", logGroup.logs(0).contents(0).key());
            APSARA_TEST_EQUAL("content_value", logGroup.logs(0).contents(0).value());

            ExactlyOnceQueueManager::GetInstance()->RemoveSenderQueueItem(eooKey, item);
        }
    }
    {
        // normal flusher, without group batch
        Json::Value configJson, optionalGoPipeline;
        string configStr, errorMsg;
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project",
                "Logstore": "test_logstore",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789",
                "ShardHashKeys": [
                    "tag_key"
                ]
            }
        )";
        ParseJsonTable(configStr, configJson, errorMsg);
        FlusherSLS flusher;
        flusher.SetContext(ctx);
        flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        flusher.Init(configJson, optionalGoPipeline);
        flusher.CommitMetricsRecordRef();
        {
            // empty group
            PipelineEventGroup group(make_shared<SourceBuffer>());
            APSARA_TEST_TRUE(flusher.Send(std::move(group)));
            vector<SenderQueueItem*> res;
            SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
            APSARA_TEST_TRUE(res.empty());
        }
        {
            // group
            flusher.mBatcher.GetEventFlushStrategy().SetMinCnt(1);
            PipelineEventGroup group(make_shared<SourceBuffer>());
            group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
            group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
            group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
            group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
            group.SetTag(string("tag_key"), string("tag_value"));
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567890);
            e->SetContent(string("content_key"), string("content_value"));

            APSARA_TEST_TRUE(flusher.Send(std::move(group)));
            vector<SenderQueueItem*> res;
            SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
            APSARA_TEST_EQUAL(1U, res.size());
            auto item = static_cast<SLSSenderQueueItem*>(res[0]);
            APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP, item->mType);
            APSARA_TEST_TRUE(item->mBufferOrNot);
            APSARA_TEST_EQUAL(&flusher, item->mFlusher);
            APSARA_TEST_EQUAL(flusher.mQueueKey, item->mQueueKey);
            APSARA_TEST_EQUAL(CalcMD5("tag_value"), item->mShardHashKey);
            APSARA_TEST_EQUAL(flusher.mLogstore, item->mLogstore);

            auto compressor
                = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);
            string output, errorMsg;
            output.resize(item->mRawSize);
            APSARA_TEST_TRUE(compressor->UnCompress(item->mData, output, errorMsg));

            sls_logs::LogGroup logGroup;
            APSARA_TEST_TRUE(logGroup.ParseFromString(output));
            APSARA_TEST_EQUAL("topic", logGroup.topic());
            APSARA_TEST_EQUAL("uuid", logGroup.machineuuid());
            APSARA_TEST_EQUAL("172.0.0.1", logGroup.source());
            APSARA_TEST_EQUAL(2, logGroup.logtags_size());
            APSARA_TEST_EQUAL("__pack_id__", logGroup.logtags(0).key());
            APSARA_TEST_EQUAL("tag_key", logGroup.logtags(1).key());
            APSARA_TEST_EQUAL("tag_value", logGroup.logtags(1).value());
            APSARA_TEST_EQUAL(1, logGroup.logs_size());
            APSARA_TEST_EQUAL(1234567890U, logGroup.logs(0).time());
            APSARA_TEST_EQUAL(1, logGroup.logs(0).contents_size());
            APSARA_TEST_EQUAL("content_key", logGroup.logs(0).contents(0).key());
            APSARA_TEST_EQUAL("content_value", logGroup.logs(0).contents(0).value());

            SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
            flusher.mBatcher.GetEventFlushStrategy().SetMinCnt(4000);
        }
        {
            // oversized group
            INT32_FLAG(max_send_log_group_size) = 1;
            flusher.mBatcher.GetEventFlushStrategy().SetMinCnt(1);
            PipelineEventGroup group(make_shared<SourceBuffer>());
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567890);
            e->SetContent(string("content_key"), string("content_value"));
            APSARA_TEST_FALSE(flusher.Send(std::move(group)));
            INT32_FLAG(max_send_log_group_size) = 10 * 1024 * 1024;
            flusher.mBatcher.GetEventFlushStrategy().SetMinCnt(4000);
        }
    }
    {
        // normal flusher, with group batch
        Json::Value configJson, optionalGoPipeline;
        string configStr, errorMsg;
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project",
                "Logstore": "test_logstore",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789"
            }
        )";
        ParseJsonTable(configStr, configJson, errorMsg);
        FlusherSLS flusher;
        flusher.SetContext(ctx);
        flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        flusher.Init(configJson, optionalGoPipeline);
        flusher.CommitMetricsRecordRef();

        PipelineEventGroup group(make_shared<SourceBuffer>());
        group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
        group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
        group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
        group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
        {
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567890);
            e->SetContent(string("content_key"), string("content_value"));
        }
        {
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234567990);
            e->SetContent(string("content_key"), string("content_value"));
        }
        flusher.mBatcher.GetGroupFlushStrategy()->SetMinSizeBytes(group.DataSize());
        // flush the above two events from group item by the following event
        {
            auto e = group.AddLogEvent();
            e->SetTimestamp(1234568990);
            e->SetContent(string("content_key"), string("content_value"));
        }

        APSARA_TEST_TRUE(flusher.Send(std::move(group)));
        vector<SenderQueueItem*> res;
        SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
        APSARA_TEST_EQUAL(1U, res.size());
        auto item = static_cast<SLSSenderQueueItem*>(res[0]);
        APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP_LIST, item->mType);
        APSARA_TEST_TRUE(item->mBufferOrNot);
        APSARA_TEST_EQUAL(&flusher, item->mFlusher);
        APSARA_TEST_EQUAL(flusher.mQueueKey, item->mQueueKey);
        APSARA_TEST_EQUAL("", item->mShardHashKey);
        APSARA_TEST_EQUAL(flusher.mLogstore, item->mLogstore);

        auto compressor
            = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);

        sls_logs::SlsLogPackageList packageList;
        APSARA_TEST_TRUE(packageList.ParseFromString(item->mData));
        APSARA_TEST_EQUAL(2, packageList.packages_size());
        uint32_t rawSize = 0;
        for (size_t i = 0; i < 2; ++i) {
            APSARA_TEST_EQUAL(sls_logs::SlsCompressType::SLS_CMP_LZ4, packageList.packages(i).compress_type());

            string output, errorMsg;
            rawSize += packageList.packages(i).uncompress_size();
            output.resize(packageList.packages(i).uncompress_size());
            APSARA_TEST_TRUE(compressor->UnCompress(packageList.packages(i).data(), output, errorMsg));

            sls_logs::LogGroup logGroup;
            APSARA_TEST_TRUE(logGroup.ParseFromString(output));
            APSARA_TEST_EQUAL("topic", logGroup.topic());
            APSARA_TEST_EQUAL("uuid", logGroup.machineuuid());
            APSARA_TEST_EQUAL("172.0.0.1", logGroup.source());
            APSARA_TEST_EQUAL(1, logGroup.logtags_size());
            APSARA_TEST_EQUAL("__pack_id__", logGroup.logtags(0).key());
            APSARA_TEST_EQUAL(1, logGroup.logs_size());
            if (i == 0) {
                APSARA_TEST_EQUAL(1234567890U, logGroup.logs(0).time());
            } else {
                APSARA_TEST_EQUAL(1234567990U, logGroup.logs(0).time());
            }
            APSARA_TEST_EQUAL(1, logGroup.logs(0).contents_size());
            APSARA_TEST_EQUAL("content_key", logGroup.logs(0).contents(0).key());
            APSARA_TEST_EQUAL("content_value", logGroup.logs(0).contents(0).value());
        }
        APSARA_TEST_EQUAL(rawSize, item->mRawSize);

        SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
        flusher.FlushAll();
        res.clear();
        SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
        for (auto& tmp : res) {
            SenderQueueManager::GetInstance()->RemoveItem(tmp->mQueueKey, tmp);
        }
        flusher.mBatcher.GetGroupFlushStrategy()->SetMinSizeBytes(256 * 1024);
    }
}

void FlusherSLSUnittest::TestFlush() {
    Json::Value configJson, optionalGoPipeline;
    string configStr, errorMsg;
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "Aliuid": "123456789"
        }
    )";
    ParseJsonTable(configStr, configJson, errorMsg);
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    flusher.Init(configJson, optionalGoPipeline);
    flusher.CommitMetricsRecordRef();

    PipelineEventGroup group(make_shared<SourceBuffer>());
    group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
    group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
    group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
    group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
    {
        auto e = group.AddLogEvent();
        e->SetTimestamp(1234567890);
        e->SetContent(string("content_key"), string("content_value"));
    }

    size_t batchKey = group.GetTagsHash();
    flusher.Send(std::move(group));

    flusher.Flush(batchKey);
    vector<SenderQueueItem*> res;
    SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
    APSARA_TEST_EQUAL(0U, res.size());

    flusher.Flush(0);
    SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
    APSARA_TEST_EQUAL(1U, res.size());
}

void FlusherSLSUnittest::TestFlushAll() {
    Json::Value configJson, optionalGoPipeline;
    string configStr, errorMsg;
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "Aliuid": "123456789"
        }
    )";
    ParseJsonTable(configStr, configJson, errorMsg);
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    flusher.Init(configJson, optionalGoPipeline);
    flusher.CommitMetricsRecordRef();

    PipelineEventGroup group(make_shared<SourceBuffer>());
    group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
    group.SetTag(LOG_RESERVED_KEY_SOURCE, "172.0.0.1");
    group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "uuid");
    group.SetTag(LOG_RESERVED_KEY_TOPIC, "topic");
    {
        auto e = group.AddLogEvent();
        e->SetTimestamp(1234567890);
        e->SetContent(string("content_key"), string("content_value"));
    }

    flusher.Send(std::move(group));

    flusher.FlushAll();
    vector<SenderQueueItem*> res;
    SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
    APSARA_TEST_EQUAL(1U, res.size());
}

void FlusherSLSUnittest::TestSerializeAndPushAllEmptyGroups() {
    // package list is enabled when there are more than 1 group in the batch. if all of them fail to be serialized
    // (e.g. logs with empty content only), nothing should be pushed to the sender queue, otherwise a request with
    // an empty package list would be sent, which can never succeed and would be retried repeatedly
    Json::Value configJson, optionalGoPipeline;
    string configStr, errorMsg;
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "Aliuid": "123456789"
        }
    )";
    ParseJsonTable(configStr, configJson, errorMsg);
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    flusher.Init(configJson, optionalGoPipeline);
    flusher.CommitMetricsRecordRef();

    BatchedEventsList batchedEventsList;
    for (size_t i = 0; i < 2; ++i) {
        PipelineEventGroup group(make_shared<SourceBuffer>());
        group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
        auto e = group.AddLogEvent();
        e->SetTimestamp(1234567890); // no content at all, so the serialized log group is empty
        batchedEventsList.emplace_back(std::move(group.MutableEvents()),
                                       std::move(group.GetSizedTags()),
                                       std::move(group.GetSourceBuffer()),
                                       group.GetMetadata(EventGroupMetaKey::SOURCE_ID),
                                       std::move(group.GetExactlyOnceCheckpoint()));
    }

    APSARA_TEST_FALSE(flusher.SerializeAndPush(std::move(batchedEventsList)));

    vector<SenderQueueItem*> res;
    SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
    APSARA_TEST_TRUE(res.empty());
}

void FlusherSLSUnittest::TestSerializeAndPushGroupListSerializeFail() {
    // package list is enabled when there are more than 1 group. if groups are serialized and compressed
    // successfully but the package list itself fails to serialize, the request must be discarded instead
    // of pushing leftover bytes from serializedData
    Json::Value configJson, optionalGoPipeline;
    string configStr, errorMsg;
    configStr = R"(
        {
            "Type": "flusher_sls",
            "Project": "test_project",
            "Logstore": "test_logstore",
            "Region": "test_region",
            "Endpoint": "test_region.log.aliyuncs.com",
            "Aliuid": "123456789"
        }
    )";
    ParseJsonTable(configStr, configJson, errorMsg);
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    flusher.Init(configJson, optionalGoPipeline);
    flusher.CommitMetricsRecordRef();
    flusher.mGroupListSerializer = make_unique<FailingEventGroupListSerializer>(&flusher);

    BatchedEventsList batchedEventsList;
    for (size_t i = 0; i < 2; ++i) {
        PipelineEventGroup group(make_shared<SourceBuffer>());
        group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
        auto e = group.AddLogEvent();
        e->SetTimestamp(1234567890);
        e->SetContent(string("content_key"), string("content_value"));
        batchedEventsList.emplace_back(std::move(group.MutableEvents()),
                                       std::move(group.GetSizedTags()),
                                       std::move(group.GetSourceBuffer()),
                                       group.GetMetadata(EventGroupMetaKey::SOURCE_ID),
                                       std::move(group.GetExactlyOnceCheckpoint()));
    }

    APSARA_TEST_FALSE(flusher.SerializeAndPush(std::move(batchedEventsList)));

    vector<SenderQueueItem*> res;
    SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);
    APSARA_TEST_TRUE(res.empty());
}

void FlusherSLSUnittest::OnGoPipelineSend() {
    {
        Json::Value configJson, optionalGoPipeline;
        string configStr, errorMsg;
        configStr = R"(
            {
                "Type": "flusher_sls",
                "Project": "test_project",
                "Logstore": "test_logstore",
                "Region": "test_region",
                "Endpoint": "test_region.log.aliyuncs.com",
                "Aliuid": "123456789"
            }
        )";
        ParseJsonTable(configStr, configJson, errorMsg);
        FlusherSLS flusher;
        flusher.SetContext(ctx);
        flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        flusher.Init(configJson, optionalGoPipeline);
        flusher.CommitMetricsRecordRef();
        {
            APSARA_TEST_TRUE(flusher.sendSerializedGroup("content", "shardhash_key", "other_logstore"));

            vector<SenderQueueItem*> res;
            SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);

            APSARA_TEST_EQUAL(1U, res.size());
            auto item = static_cast<SLSSenderQueueItem*>(res[0]);
            APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP, item->mType);
            APSARA_TEST_TRUE(item->mBufferOrNot);
            APSARA_TEST_EQUAL(&flusher, item->mFlusher);
            APSARA_TEST_EQUAL(flusher.mQueueKey, item->mQueueKey);
            APSARA_TEST_EQUAL("shardhash_key", item->mShardHashKey);
            APSARA_TEST_EQUAL("other_logstore", item->mLogstore);

            auto compressor
                = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);
            string output;
            output.resize(item->mRawSize);
            APSARA_TEST_TRUE(compressor->UnCompress(item->mData, output, errorMsg));
            APSARA_TEST_EQUAL("content", output);
        }
        {
            APSARA_TEST_TRUE(flusher.sendSerializedGroup("content", "shardhash_key", ""));

            vector<SenderQueueItem*> res;
            SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);

            APSARA_TEST_EQUAL(1U, res.size());
            auto item = static_cast<SLSSenderQueueItem*>(res[0]);
            APSARA_TEST_EQUAL("test_logstore", item->mLogstore);
        }
    }
    {
        // go profile flusher has no context
        FlusherSLS flusher;
        flusher.mProject = "test_project";
        flusher.mLogstore = "test_logstore";
        flusher.mCompressor = CompressorFactory::GetInstance()->Create(
            Json::Value(), CollectionPipelineContext(), "flusher_sls", "1", CompressType::LZ4);

        APSARA_TEST_TRUE(flusher.sendSerializedGroup("content", "", ""));

        auto key = QueueKeyManager::GetInstance()->GetKey("test_project-test_logstore");

        APSARA_TEST_NOT_EQUAL(nullptr, SenderQueueManager::GetInstance()->GetQueue(key));

        vector<SenderQueueItem*> res;
        SenderQueueManager::GetInstance()->GetAvailableItems(res, 80);

        APSARA_TEST_EQUAL(1U, res.size());
        auto item = static_cast<SLSSenderQueueItem*>(res[0]);
        APSARA_TEST_EQUAL(RawDataType::EVENT_GROUP, item->mType);
        APSARA_TEST_TRUE(item->mBufferOrNot);
        APSARA_TEST_EQUAL(&flusher, item->mFlusher);
        APSARA_TEST_EQUAL(key, item->mQueueKey);
        APSARA_TEST_EQUAL("test_logstore", item->mLogstore);

        auto compressor
            = CompressorFactory::GetInstance()->Create(Json::Value(), ctx, "flusher_sls", "1", CompressType::LZ4);
        string output;
        output.resize(item->mRawSize);
        string errorMsg;
        APSARA_TEST_TRUE(compressor->UnCompress(item->mData, output, errorMsg));
        APSARA_TEST_EQUAL("content", output);
    }
}


void FlusherSLSUnittest::TestSendPipelineEventGroup() {
    Json::Value globals, extendedParams;
    globals["EnableTimestampNanosecond"] = true;
    ASSERT_TRUE(ctx.InitGlobalConfig(globals, extendedParams));

    Json::Value config, optionalGoPipeline;
    config["Type"] = "flusher_sls";
    config["Project"] = "test_project";
    config["Logstore"] = "test_logstore";
    config["Region"] = "test_region";
    config["Endpoint"] = "test_region.log.aliyuncs.com";
    FlusherSLS flusher;
    flusher.SetContext(ctx);
    flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
    ASSERT_TRUE(flusher.Init(config, optionalGoPipeline));
    flusher.CommitMetricsRecordRef();
    flusher.mShardHashKeys = {"route"};
    const string replacement(4096, 'x');
    const string binaryValue("left\0right", 10);
    for (int type = 0; type < 3; ++type) {
        PipelineEventGroup group(make_shared<SourceBuffer>());
        group.SetMetadata(EventGroupMetaKey::SOURCE_ID, string("source-id"));
        group.SetTag(LOG_RESERVED_KEY_SOURCE, "127.0.0.1");
        group.SetTag(LOG_RESERVED_KEY_TOPIC, "go-topic");
        group.SetTag(LOG_RESERVED_KEY_MACHINE_UUID, "go-uuid");
        group.SetTag(string("route"), string("configured-route"));
        if (type == 0) {
            auto* log = group.AddLogEvent();
            log->SetTimestamp(1700000000, 123);
            log->SetContent(string("content"), string("original"));
            log->SetContent(string("binary"), binaryValue);
        } else if (type == 1) {
            auto* metric = group.AddMetricEvent();
            metric->SetTimestamp(1700000000);
            metric->SetName("go_counter");
            metric->SetValue(UntypedSingleValue{42});
        } else {
            auto* span = group.AddSpanEvent();
            span->SetTimestamp(1700000000);
            span->SetName("go-span");
            span->SetTraceId("trace-id");
            span->SetSpanId("span-id");
        }
        string error;
        {
            models::PipelineEventGroup pb;
            ASSERT_TRUE(TransferPipelineEventGroupToPB(group, pb, error)) << error;
            if (type == 0) {
                auto* duplicate = pb.mutable_logs()->mutable_events(0)->add_contents();
                duplicate->set_key("content");
                duplicate->set_value(replacement);
            }
            // A per-call override must not leak into the next request.
            ASSERT_TRUE(flusher.Send(pb, type == 0 ? "explicit-hash" : "", type == 0 ? "override" : ""));
        }
        vector<SenderQueueItem*> items;
        SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
        ASSERT_EQ(1U, items.size());
        auto* item = static_cast<SLSSenderQueueItem*>(items[0]);
        EXPECT_EQ(type == 0 ? "override" : "test_logstore", item->mLogstore);
        BatchedEvents tags;
        tags.mTags.Insert("route", "configured-route");
        EXPECT_EQ(type == 0 ? "explicit-hash" : flusher.GetShardHashKey(tags.mTags.mInner), item->mShardHashKey);
        EXPECT_EQ(RawDataType::EVENT_GROUP, item->mType);
        string data;
        data.resize(item->mRawSize);
        ASSERT_TRUE(flusher.mCompressor->UnCompress(item->mData, data, error)) << error;
        sls_logs::LogGroup result;
        ASSERT_TRUE(result.ParseFromString(data));
        ASSERT_EQ(1, result.logs_size());
        EXPECT_EQ("go-topic", result.topic());
        EXPECT_EQ("127.0.0.1", result.source());
        EXPECT_EQ("go-uuid", result.machineuuid());
        map<string, string> contents;
        for (const auto& content : result.logs(0).contents()) {
            contents[content.key()] = content.value();
        }
        if (type == 0) {
            const auto& log = result.logs(0);
            EXPECT_EQ(1700000000U, log.time());
            ASSERT_TRUE(log.has_time_ns());
            EXPECT_EQ(123U, log.time_ns());
            ASSERT_EQ(2, log.contents_size());
            EXPECT_EQ("content", log.contents(0).key());
            EXPECT_EQ(replacement, log.contents(0).value());
            EXPECT_EQ("binary", log.contents(1).key());
            EXPECT_EQ(binaryValue, log.contents(1).value());
        } else if (type == 1) {
            EXPECT_EQ("go_counter", contents["__name__"]);
            EXPECT_EQ("42", contents["__value__"]);
        } else {
            EXPECT_NE(string::npos, data.find("go-span"));
            EXPECT_NE(string::npos, data.find("trace-id"));
        }
        bool packId = false;
        for (const auto& tag : result.logtags()) {
            if (tag.key() == "__pack_id__") {
                packId = true;
            }
        }
        EXPECT_TRUE(packId);
        SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
    }
    EXPECT_EQ("test_logstore", flusher.mLogstore);
    models::PipelineEventGroup empty;
    EXPECT_FALSE(flusher.Send(empty, ""));
    empty.mutable_logs();
    EXPECT_FALSE(flusher.Send(empty, ""));
    empty.mutable_logs()->add_events(); // Empty log serializes to no usable SLS payload.
    EXPECT_FALSE(flusher.Send(empty, ""));
}

void FlusherSLSUnittest::TestSendMetricNamesUnchanged() {
    const vector<string> metricNames{"system.cpu.utilization", "123", "queue_depth"};
    models::PipelineEventGroup pb;
    for (const auto& name : metricNames) {
        auto* metric = pb.mutable_metrics()->add_events();
        metric->set_timestamp(1700000000000000000ULL);
        metric->set_name(name);
        metric->mutable_untypedsinglevalue()->set_value(1);
    }
    Json::Value config, optionalGoPipeline;
    config["Type"] = "flusher_sls";
    config["Project"] = "test_project";
    config["Logstore"] = "test_store";
    config["Region"] = "test_region";
    config["Endpoint"] = "test_region.log.aliyuncs.com";
    config["CompressType"] = "none";

    GFLAGS_NAMESPACE::FlagSaver savedFlags;
    auto checkNames = [&](const char* telemetryType, bool enableMetricStoreChannel) {
        SCOPED_TRACE(testing::Message() << telemetryType
                                        << ", enable_metricstore_channel=" << enableMetricStoreChannel);
        BOOL_FLAG(enable_metricstore_channel) = enableMetricStoreChannel;
        config["TelemetryType"] = telemetryType;
        FlusherSLS flusher;
        flusher.SetContext(ctx);
        flusher.CreateMetricsRecordRef(FlusherSLS::sName, "1");
        ASSERT_TRUE(flusher.Init(config, optionalGoPipeline));
        flusher.CommitMetricsRecordRef();
        ASSERT_TRUE(flusher.Send(pb, ""));

        vector<SenderQueueItem*> items;
        SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
        ASSERT_EQ(1U, items.size());
        auto* item = static_cast<SLSSenderQueueItem*>(items.front());
        sls_logs::LogGroup result;
        ASSERT_TRUE(result.ParseFromString(item->mData));
        SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
        vector<string> names;
        for (const auto& log : result.logs()) {
            for (const auto& content : log.contents()) {
                if (content.key() == "__name__") {
                    names.push_back(content.value());
                }
            }
        }
        EXPECT_EQ(metricNames, names);
    };
    checkNames("logs", true);
    checkNames("metrics", true);
    checkNames("metrics", false);
}

void FlusherSLSUnittest::TestSendPipelineEventGroupProfile() {
    FlusherSLS flusher;
    flusher.mProject = "profile-project";
    flusher.mLogstore = "logtail_containers";
    models::PipelineEventGroup pb;
    auto* log = pb.mutable_logs()->add_events();
    log->set_timestamp(1700000000000000000ULL);
    auto* content = log->add_contents();
    content->set_key("container");
    content->set_value("profile-container");
    (*pb.mutable_metadata())["0" + to_string(static_cast<int>(EventGroupMetaKey::SOURCE_ID))] = "source-id";
    (*pb.mutable_tags())["route"] = "configured-route";
    (*pb.mutable_tags())[LOG_RESERVED_KEY_PACKAGE_ID] = "incoming-pack";
    ASSERT_TRUE(flusher.InitForProfile(ctx));
    ASSERT_TRUE(flusher.HasContext());
    const string previousIp = LoongCollectorMonitor::mIpAddr;
    LoongCollectorMonitor::mIpAddr = "192.0.2.1";
    const bool sent = flusher.Send(pb, "profile-hash", "profile-override");
    LoongCollectorMonitor::mIpAddr = previousIp;
    ASSERT_TRUE(sent);
    vector<SenderQueueItem*> items;
    SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
    ASSERT_EQ(1U, items.size());
    auto* item = static_cast<SLSSenderQueueItem*>(items[0]);
    EXPECT_EQ("profile-override", item->mLogstore);
    EXPECT_EQ("profile-hash", item->mShardHashKey);
    sls_logs::LogGroup result;
    ASSERT_TRUE(result.ParseFromString(item->mData));
    ASSERT_EQ(1, result.logs_size());
    EXPECT_EQ("profile-container", result.logs(0).contents(0).value());
    EXPECT_EQ("192.0.2.1", result.source());
    ASSERT_EQ(2, result.logtags_size());
    EXPECT_EQ(LOG_RESERVED_KEY_PACKAGE_ID, result.logtags(0).key());
    EXPECT_EQ("34451096883514E2-0", result.logtags(0).value());
    SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
    // Without configured keys or an explicit hash, preserve the empty value.
    ASSERT_TRUE(flusher.Send(pb, ""));
    items.clear();
    SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
    ASSERT_EQ(1U, items.size());
    item = static_cast<SLSSenderQueueItem*>(items[0]);
    EXPECT_TRUE(item->mShardHashKey.empty());
    EXPECT_EQ("logtail_containers", item->mLogstore);
    ASSERT_TRUE(result.ParseFromString(item->mData));
    ASSERT_EQ(2, result.logtags_size());
    EXPECT_EQ("34451096883514E2-0", result.logtags(0).value());
    SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);

    flusher.mShardHashKeys = {"route", "missing", LOG_RESERVED_KEY_PACKAGE_ID};
    ASSERT_TRUE(flusher.Send(pb, ""));
    items.clear();
    SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
    ASSERT_EQ(1U, items.size());
    item = static_cast<SLSSenderQueueItem*>(items[0]);
    EXPECT_EQ(CalcMD5("configured-route__incoming-pack"), item->mShardHashKey);
    ASSERT_TRUE(result.ParseFromString(item->mData));
    ASSERT_EQ(2, result.logtags_size());
    EXPECT_EQ("34451096883514E2-1", result.logtags(0).value());
    SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
}

void FlusherSLSUnittest::TestSendPipelineEventGroupSourcePackId() {
    FlusherSLS flusher;
    flusher.mProject = "test_project";
    flusher.mLogstore = "test_logstore";
    ASSERT_TRUE(flusher.InitForProfile(ctx));

    models::PipelineEventGroup pb;
    auto* log = pb.mutable_logs()->add_events();
    log->set_timestamp(1700000000000000000ULL);
    auto* content = log->add_contents();
    content->set_key("content");
    content->set_value("container log");
    const string sourceIdKey = to_string(static_cast<int>(EventGroupMetaKey::SOURCE_ID));
    const struct {
        const char* legacySource;
        const char* sourceId;
        const char* expectedSource;
        int sequence;
    } cases[] = {
        {"container-a-source", nullptr, "container-a-source", 0},
        {"container-b-source", nullptr, "container-b-source", 0},
        {"container-a-source", nullptr, "container-a-source", 1},
        {"container-b-source", "container-a-source", "container-a-source", 2},
        {"container-b-source", "", "", 0},
    };

    for (const auto& test : cases) {
        SCOPED_TRACE(test.legacySource);
        pb.clear_metadata();
        (*pb.mutable_metadata())["source"] = test.legacySource;
        if (test.sourceId != nullptr) {
            (*pb.mutable_metadata())[sourceIdKey] = test.sourceId;
        }

        const string serialized = pb.SerializeAsString();
        auto wire = SLSLogGroupWireView::Parse(serialized, 1);
        ASSERT_TRUE(wire.has_value());
        models::PipelineEventGroup header;
        ASSERT_TRUE(header.ParseFromArray(wire->mHeader.data(), wire->mHeader.size()));
        ASSERT_TRUE(flusher.SendPBLogWire(header, *wire, "", "", nullptr));

        vector<SenderQueueItem*> items;
        SenderQueueManager::GetInstance()->GetAvailableItems(items, 80);
        ASSERT_EQ(1U, items.size());
        auto* item = static_cast<SLSSenderQueueItem*>(items[0]);
        EXPECT_EQ("test_logstore", item->mLogstore);
        sls_logs::LogGroup result;
        ASSERT_TRUE(result.ParseFromString(item->mData));
        ASSERT_EQ(1, result.logtags_size());
        EXPECT_EQ(LOG_RESERVED_KEY_PACKAGE_ID, result.logtags(0).key());
        EXPECT_EQ(ToHexString(HashString(test.expectedSource)) + "-" + ToHexString(test.sequence),
                  result.logtags(0).value());
        SenderQueueManager::GetInstance()->RemoveItem(item->mQueueKey, item);
    }
}

UNIT_TEST_CASE(FlusherSLSUnittest, TestSendPipelineEventGroup)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSendPipelineEventGroupSourcePackId)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSendMetricNamesUnchanged)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSendPipelineEventGroupProfile)
UNIT_TEST_CASE(FlusherSLSUnittest, OnSuccessfulInit)
UNIT_TEST_CASE(FlusherSLSUnittest, OnFailedInit)
UNIT_TEST_CASE(FlusherSLSUnittest, OnPipelineUpdate)
UNIT_TEST_CASE(FlusherSLSUnittest, TestBuildRequest)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSend)
UNIT_TEST_CASE(FlusherSLSUnittest, TestFlush)
UNIT_TEST_CASE(FlusherSLSUnittest, TestFlushAll)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSerializeAndPushAllEmptyGroups)
UNIT_TEST_CASE(FlusherSLSUnittest, TestSerializeAndPushGroupListSerializeFail)
UNIT_TEST_CASE(FlusherSLSUnittest, OnGoPipelineSend)

} // namespace logtail

UNIT_TEST_MAIN
