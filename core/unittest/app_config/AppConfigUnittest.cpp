// Copyright 2022 iLogtail Authors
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

#include "app_config/AppConfig.h"
#include "common/CgroupUtil.h"
#include "common/FileSystemUtil.h"
#include "common/Flags.h"
#include "common/JsonUtil.h"
#include "common/LogtailCommonFlags.h"
#include "common/MachineInfoUtil.h"
#include "common/RuntimeUtil.h"
#include "monitor/Monitor.h"
#include "unittest/Unittest.h"

#if defined(__linux__)
#include <filesystem>
#include <fstream>
#endif

DECLARE_FLAG_INT32(checkpoint_find_max_file_count);
DECLARE_FLAG_BOOL(logtail_mode);
DECLARE_FLAG_STRING(host_path_blacklist);
DECLARE_FLAG_DOUBLE(default_machine_cpu_usage_threshold);
DECLARE_FLAG_STRING(ALIYUN_LOG_FILE_TAGS);
DECLARE_FLAG_STRING(LOONG_FILE_TAGS);
DECLARE_FLAG_BOOL(resource_limit_from_cgroup);
DECLARE_FLAG_STRING(cgroup_root_path);
DECLARE_FLAG_DOUBLE(cpu_usage_up_limit);
DECLARE_FLAG_INT64(memory_usage_up_limit);
DECLARE_FLAG_INT32(polling_max_stat_count);
DECLARE_FLAG_INT32(polling_max_stat_count_per_dir);
DECLARE_FLAG_INT32(polling_max_stat_count_per_config);
DECLARE_FLAG_INT32(config_match_max_cache_size);
DECLARE_FLAG_INT32(modify_cache_max);
DECLARE_FLAG_INT32(max_watch_dir_count);
DECLARE_FLAG_INT32(max_open_files_limit);
DECLARE_FLAG_INT32(max_reader_open_files);
DECLARE_FLAG_INT32(process_thread_count);
DEFINE_FLAG_INT32(test_receive_event_chan_cap, "test receive kernel event queue size", 4096);
DEFINE_FLAG_BOOL(test_admin_config_debug_mode, "test admin config debug mode", false);
DEFINE_FLAG_STRING(test_admin_config_log_level, "test admin config log level", "warn");
DEFINE_FLAG_BOOL(test_admin_config_push_all_span, "if admin config push all span", false);
DEFINE_FLAG_INT32(test_aggregation_config_agg_window_second, "test data aggregation window time", 15);
DEFINE_FLAG_STRING(test_converage_config_strategy, "test converage strategy", "combine");
DEFINE_FLAG_STRING(test_sample_config_strategy, "test sample strategy", "fixedRate");
DEFINE_FLAG_DOUBLE(test_sample_config_config_rate, "test sample rate", 0.01);

namespace logtail {

class AppConfigUnittest : public ::testing::Test {
public:
    void TestRecurseParseJsonToFlags();
    void TestParseEnvToFlags();
    void TestLoadSingleValueEnvConfig();
    void TestLoadStringParameter();
    void TestGenerateFileTagsDir();
    void TestIgnoredInterfacesConfig();
    void TestIgnoredInterfacesEnv();
    void TestBindInterfaceWorkingInterfacePrecedence();
#if defined(__linux__)
    void TestCgroupResourceLimitFlagOff();
    void TestCgroupResourceLimitV2();
    void TestCgroupV2ProcessHierarchy();
    void TestCgroupNamespacedMount();
    void TestCgroupV1ControllerMounts();
    void TestCgroupResourceLimitPrecedence();
    void TestCgroupResourceLimitReadFailFallback();
    void TestCgroupResourceLimitUnlimited();
    void TestCgroupResourceLimitPerResourceIndependence();
    void TestCgroupResourceLimitV1();
    void TestCgroupResourceLimitV1CpuAcct();
    void TestCgroupResourceLimitV1UnlimitedSentinels();
    void TestCgroupResourceLimitMalformed();
    void TestCgroupResourceLimitTinyValues();
    void TestCgroupResourceLimitAutoScale();
    void TestCgroupInputFlowControlOnIdleHost();
    void TestCgroupResourceLimitEnvOptIn();
    void TestCgroupResourceLimitFeedsAdjustParameters();
    void TestCgroupProcessThreadCountAutoDerive();
    void TestCgroupProcessThreadCountSubCore();
    void TestCgroupProcessThreadCountFractionalRound();
    void TestCgroupProcessThreadCountExplicitEnv();
    void TestCgroupProcessThreadCountExplicitJson();
    void TestCgroupProcessThreadCountCpuUnreadable();
    void TestCgroupProcessThreadCountFlagOff();
    void TestCgroupProcessThreadCountCap();
#endif

private:
    static Json::Value MakeDefaultIgnoredInterfacesConfig() {
        Json::Value conf;
        conf[kIgnoredInterfacesKey] = "kube-ipvs0,nodelocaldns,docker0";
        return conf;
    }

    void writeLogtailConfigJSON(const Json::Value& v) {
        LOG_INFO(sLogger, ("writeLogtailConfigJSON", v.toStyledString()));
        if (BOOL_FLAG(logtail_mode)) {
            OverwriteFile(STRING_FLAG(ilogtail_config), v.toStyledString());
        } else {
            CreateAgentDir();
            std::string conf = GetAgentConfDir() + "/instance_config/local/loongcollector_config.json";
            AppConfig::GetInstance()->LoadAppConfig(conf);
            OverwriteFile(conf, v.toStyledString());
        }
    }

    template <typename T>
    void setEnv(const std::string& key, const T& value) {
        SetEnv(key.c_str(), ToString(value).c_str());
        mEnvKeys.push_back(key);
    }

    void unsetEnvKeys() {
        for (size_t idx = 0; idx < mEnvKeys.size(); ++idx) {
            UnsetEnv(mEnvKeys[idx].c_str());
        }
        mEnvKeys.clear();
    }

    std::vector<std::string> mEnvKeys;

    template <typename T>
    void setJSON(Json::Value& v, const std::string& key, const T& value) {
        v[key] = value;
    }
};

#if defined(__linux__)
namespace {
namespace fs = std::filesystem;

void WriteCgroupFile(const fs::path& path, const std::string& content) {
    fs::create_directories(path.parent_path());
    std::ofstream ofs(path);
    ofs << content;
}

struct CgroupTempRoot {
    fs::path root;
    CgroupTempRoot() : root(fs::path(GetProcessExecutionDir()) / "AppConfigCgroupUnittestDir") {
        fs::remove_all(root);
        fs::create_directories(root);
    }
    ~CgroupTempRoot() { fs::remove_all(root); }
};

// Saves and restores every piece of state the cgroup tests touch, so the never-reset AppConfig
// singleton and global gflags do not leak across cases (even on non-fatal EXPECT failures).
struct ResourceLimitGuard {
    AppConfig* cfg = AppConfig::GetInstance();
    float cpu = cfg->mCpuUsageUpLimit;
    float scaled = cfg->mScaledCpuUsageUpLimit;
    int64_t mem = cfg->mMemUsageUpLimit;
    bool autoScale = cfg->mResourceAutoScale;
    bool cpuLimitFromCgroup = cfg->mCpuUsageLimitFromCgroup;
    bool inputFlowControl = cfg->mInputFlowControl;
    float machineCpuThreshold = cfg->mMachineCpuUsageThreshold;
    bool fromCgroup = BOOL_FLAG(resource_limit_from_cgroup);
    std::string rootPath = STRING_FLAG(cgroup_root_path);
    double cpuFlag = DOUBLE_FLAG(cpu_usage_up_limit);
    int64_t memFlag = INT64_FLAG(memory_usage_up_limit);
    int32_t statCount = INT32_FLAG(polling_max_stat_count);
    int32_t statPerDir = INT32_FLAG(polling_max_stat_count_per_dir);
    int32_t statPerConfig = INT32_FLAG(polling_max_stat_count_per_config);
    int32_t cacheSize = INT32_FLAG(config_match_max_cache_size);
    int32_t modifyCache = INT32_FLAG(modify_cache_max);
    int32_t watchDir = INT32_FLAG(max_watch_dir_count);
    int32_t openFiles = INT32_FLAG(max_open_files_limit);
    int32_t readerOpenFiles = INT32_FLAG(max_reader_open_files);
    int32_t threadCount = cfg->mProcessThreadCount;
    int32_t threadFlag = INT32_FLAG(process_thread_count);

    ResourceLimitGuard() {
        UnsetEnv("cpu_usage_limit");
        UnsetEnv("LOONG_CPU_USAGE_LIMIT");
        UnsetEnv("mem_usage_limit");
        UnsetEnv("LOONG_MEM_USAGE_LIMIT");
        UnsetEnv("process_thread_count");
        UnsetEnv("LOONG_PROCESS_THREAD_COUNT");
    }
    ~ResourceLimitGuard() {
        cfg->mCpuUsageUpLimit = cpu;
        cfg->mScaledCpuUsageUpLimit = scaled;
        cfg->mMemUsageUpLimit = mem;
        cfg->mResourceAutoScale = autoScale;
        cfg->mCpuUsageLimitFromCgroup = cpuLimitFromCgroup;
        cfg->mInputFlowControl = inputFlowControl;
        cfg->mMachineCpuUsageThreshold = machineCpuThreshold;
        BOOL_FLAG(resource_limit_from_cgroup) = fromCgroup;
        STRING_FLAG(cgroup_root_path) = rootPath;
        DOUBLE_FLAG(cpu_usage_up_limit) = cpuFlag;
        INT64_FLAG(memory_usage_up_limit) = memFlag;
        INT32_FLAG(polling_max_stat_count) = statCount;
        INT32_FLAG(polling_max_stat_count_per_dir) = statPerDir;
        INT32_FLAG(polling_max_stat_count_per_config) = statPerConfig;
        INT32_FLAG(config_match_max_cache_size) = cacheSize;
        INT32_FLAG(modify_cache_max) = modifyCache;
        INT32_FLAG(max_watch_dir_count) = watchDir;
        INT32_FLAG(max_open_files_limit) = openFiles;
        INT32_FLAG(max_reader_open_files) = readerOpenFiles;
        cfg->mProcessThreadCount = threadCount;
        INT32_FLAG(process_thread_count) = threadFlag;
        UnsetEnv("cpu_usage_limit");
        UnsetEnv("LOONG_CPU_USAGE_LIMIT");
        UnsetEnv("mem_usage_limit");
        UnsetEnv("LOONG_MEM_USAGE_LIMIT");
        UnsetEnv("process_thread_count");
        UnsetEnv("LOONG_PROCESS_THREAD_COUNT");
    }
};
} // namespace
#endif

void AppConfigUnittest::TestRecurseParseJsonToFlags() {
    Json::Value value;
    std::string configStr, errorMsg;
    // test single layer json
    configStr = R"(
        {
            "checkpoint_find_max_file_count": 600
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, value, errorMsg));
    value["logtail_sys_conf_dir"] = GetProcessExecutionDir();
    writeLogtailConfigJSON(value);
    AppConfig* app_config = AppConfig::GetInstance();
    app_config->LoadAppConfig(STRING_FLAG(ilogtail_config));
    APSARA_TEST_EQUAL(INT32_FLAG(checkpoint_find_max_file_count), 600);

    // test multi-layer json, include bool, string, int, double
    configStr = R"(
        {
            "test": {
                "receive_event_chan_cap": 1024,
                "admin_config": {
                    "debug_mode": true,
                    "log_level": "error",
                    "push_all_span": true
                },
                "aggregation_config": {
                    "agg_window_second": 8
                },
                "converage_config": {
                    "strategy": "combine1"
                },
                "sample_config": {
                    "strategy": "fixedRate1",
                    "config": {
                        "rate": 0.001
                    }
                }
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, value, errorMsg));
    value["logtail_sys_conf_dir"] = GetProcessExecutionDir();
    writeLogtailConfigJSON(value);
    app_config->LoadAppConfig(STRING_FLAG(ilogtail_config));
    APSARA_TEST_EQUAL(INT32_FLAG(test_receive_event_chan_cap), 1024);
    APSARA_TEST_EQUAL(BOOL_FLAG(test_admin_config_debug_mode), true);
    APSARA_TEST_EQUAL(STRING_FLAG(test_admin_config_log_level), "error");
    APSARA_TEST_EQUAL(BOOL_FLAG(test_admin_config_push_all_span), true);
    APSARA_TEST_EQUAL(INT32_FLAG(test_aggregation_config_agg_window_second), 8);
    APSARA_TEST_EQUAL(STRING_FLAG(test_converage_config_strategy), "combine1");
    APSARA_TEST_EQUAL(STRING_FLAG(test_sample_config_strategy), "fixedRate1");
    APSARA_TEST_EQUAL(DOUBLE_FLAG(test_sample_config_config_rate), 0.001);

    // test json with array
    configStr = R"(
        {
            "test": {
                "receive_event_chan_cap": [1,2,3],
                "admin_config": {
                    "debug_mode": true,
                    "log_level": "error",
                    "push_all_span": true
                }
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, value, errorMsg));
    value["logtail_sys_conf_dir"] = GetProcessExecutionDir();
    writeLogtailConfigJSON(value);
    app_config->LoadAppConfig(STRING_FLAG(ilogtail_config));
    auto old_test_receive_event_chan_cap = INT32_FLAG(test_receive_event_chan_cap);
    // array is not supported, so the value should not be changed
    APSARA_TEST_EQUAL(INT32_FLAG(test_receive_event_chan_cap), old_test_receive_event_chan_cap);
    // other values should be changed
    APSARA_TEST_EQUAL(BOOL_FLAG(test_admin_config_debug_mode), true);
    APSARA_TEST_EQUAL(STRING_FLAG(test_admin_config_log_level), "error");
    APSARA_TEST_EQUAL(BOOL_FLAG(test_admin_config_push_all_span), true);

    // test null object in json
    configStr = R"(
        {
            "test": {
                "admin_config": {},
                "receive_event_chan_cap": 55
            }
        }
    )";
    APSARA_TEST_TRUE(ParseJsonTable(configStr, value, errorMsg));
    value["logtail_sys_conf_dir"] = GetProcessExecutionDir();
    writeLogtailConfigJSON(value);
    app_config->LoadAppConfig(STRING_FLAG(ilogtail_config));
    // admin_config is null, so the value should not be changed
    auto old_test_admin_config_debug_mode = BOOL_FLAG(test_admin_config_debug_mode);
    APSARA_TEST_EQUAL(BOOL_FLAG(test_admin_config_debug_mode), old_test_admin_config_debug_mode);
    // other values should be changed
    APSARA_TEST_EQUAL(INT32_FLAG(test_receive_event_chan_cap), 55);
}

void AppConfigUnittest::TestParseEnvToFlags() {
    {
        SetEnv("host_path_blacklist", "test1");
        AppConfig::GetInstance()->ParseEnvToFlags();
        APSARA_TEST_EQUAL(STRING_FLAG(host_path_blacklist), "test1");
        UnsetEnv("host_path_blacklist");

        SetEnv("LOONG_host_path_blacklist", "test2");
        AppConfig::GetInstance()->ParseEnvToFlags();
        APSARA_TEST_EQUAL(STRING_FLAG(host_path_blacklist), "test2");
    }
    {
        SetEnv("default_machine_cpu_usage_threshold", "1");
        AppConfig::GetInstance()->ParseEnvToFlags();
        APSARA_TEST_EQUAL(DOUBLE_FLAG(default_machine_cpu_usage_threshold), 1);
        UnsetEnv("default_machine_cpu_usage_threshold");

        SetEnv("LOONG_DEFAULT_MACHINE_CPU_USAGE_THRESHOLD", "2");
        AppConfig::GetInstance()->ParseEnvToFlags();
        APSARA_TEST_EQUAL(DOUBLE_FLAG(default_machine_cpu_usage_threshold), 2);
    }
}

void AppConfigUnittest::TestLoadSingleValueEnvConfig() {
    SetEnv("cpu_usage_limit", "0.5");
    AppConfig::GetInstance()->LoadEnvResourceLimit();
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), 0.5);
    UnsetEnv("cpu_usage_limit");
    SetEnv("LOONG_CPU_USAGE_LIMIT", "0.6");
    AppConfig::GetInstance()->LoadEnvResourceLimit();
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.6));
    UnsetEnv("LOONG_CPU_USAGE_LIMIT");
}

void AppConfigUnittest::TestLoadStringParameter() {
    Json::Value value;
    std::string res;
    SetEnv("cpu_usage_limit_env", "0.5");
    LoadStringParameter(res, value, "cpu_usage_limit", "cpu_usage_limit_env");
    APSARA_TEST_EQUAL(res, "0.5");

    SetEnv("LOONG_CPU_USAGE_LIMIT", "0.6");
    LoadStringParameter(res, value, "cpu_usage_limit", "cpu_usage_limit_env");
    APSARA_TEST_EQUAL(res, "0.6");

    value["cpu_usage_limit"] = "0.7";
    LoadStringParameter(res, value, "cpu_usage_limit", "cpu_usage_limit_env");
    APSARA_TEST_EQUAL(res, "0.7");
}

void AppConfigUnittest::TestIgnoredInterfacesConfig() {
    AppConfig* cfg = AppConfig::GetInstance();
    cfg->ParseJsonToFlags(MakeDefaultIgnoredInterfacesConfig());
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("kube-ipvs0"));
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("docker0"));

    // JSON array is not applied as a gflag; flag value stays unchanged.
    Json::Value bad;
    bad[kIgnoredInterfacesKey] = Json::arrayValue;
    bad[kIgnoredInterfacesKey].append("x");
    cfg->ParseJsonToFlags(bad);
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("kube-ipvs0"));

    Json::Value good;
    good[kIgnoredInterfacesKey] = "iface-a, iface-b";
    cfg->ParseJsonToFlags(good);
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("iface-a"));
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("iface-b"));
    APSARA_TEST_FALSE(IsIgnoredInterfaceForHostIdentity("kube-ipvs0"));

    Json::Value empty;
    empty[kIgnoredInterfacesKey] = "";
    cfg->ParseJsonToFlags(empty);
    APSARA_TEST_FALSE(IsIgnoredInterfaceForHostIdentity("kube-ipvs0"));

    cfg->ParseJsonToFlags(MakeDefaultIgnoredInterfacesConfig());
}

void AppConfigUnittest::TestIgnoredInterfacesEnv() {
    AppConfig* cfg = AppConfig::GetInstance();
    cfg->ParseJsonToFlags(MakeDefaultIgnoredInterfacesConfig());

    SetEnv(kIgnoredInterfacesKey, "env-a, env-b");
    cfg->ParseEnvToFlags();
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("env-a"));
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("env-b"));
    UnsetEnv(kIgnoredInterfacesKey);

    SetEnv("LOONG_IGNORED_INTERFACES", "p,q");
    cfg->ParseEnvToFlags();
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("p"));
    APSARA_TEST_TRUE(IsIgnoredInterfaceForHostIdentity("q"));
    UnsetEnv("LOONG_IGNORED_INTERFACES");

    cfg->ParseJsonToFlags(MakeDefaultIgnoredInterfacesConfig());
}

void AppConfigUnittest::TestBindInterfaceWorkingInterfacePrecedence() {
    AppConfig* cfg = AppConfig::GetInstance();
    std::string savedWorking = STRING_FLAG(working_interface);
    std::string savedBind = cfg->mBindInterface;

    // working_interface empty: LoadResourceConf keeps the configured bind_interface as-is.
    STRING_FLAG(working_interface) = "";
    {
        Json::Value conf;
        conf["bind_interface"] = "eth0";
        cfg->LoadResourceConf(conf);
        APSARA_TEST_EQUAL(cfg->GetBindInterface(), "eth0");
    }

    // working_interface set: it overrides bind_interface at load time, so GetBindInterface (and thus
    // the curl egress binding) uses the same interface from which GetHostIp resolves the reported IP.
    STRING_FLAG(working_interface) = "eth1";
    {
        Json::Value conf;
        conf["bind_interface"] = "eth0";
        cfg->LoadResourceConf(conf);
        APSARA_TEST_EQUAL(cfg->GetBindInterface(), "eth1");
    }

    // The override applies even when bind_interface is absent from the config.
    cfg->mBindInterface = "eth2";
    {
        Json::Value conf; // no bind_interface key
        cfg->LoadResourceConf(conf);
        APSARA_TEST_EQUAL(cfg->GetBindInterface(), "eth1");
    }

    STRING_FLAG(working_interface) = savedWorking;
    cfg->mBindInterface = savedBind;
}

void AppConfigUnittest::TestGenerateFileTagsDir() {
    {
        STRING_FLAG(ALIYUN_LOG_FILE_TAGS) = "";
        STRING_FLAG(LOONG_FILE_TAGS) = "";

        std::string result = GenerateFileTagsDir();
        APSARA_TEST_EQUAL(result, "");
    }

    {
        STRING_FLAG(ALIYUN_LOG_FILE_TAGS) = "/path/to/aliyun/tags";
        STRING_FLAG(LOONG_FILE_TAGS) = "";
        BOOL_FLAG(logtail_mode) = true;

        std::string result = GenerateFileTagsDir();
        APSARA_TEST_EQUAL(result, "/path/to/aliyun/tags");
    }

    {
        STRING_FLAG(ALIYUN_LOG_FILE_TAGS) = "";
        STRING_FLAG(LOONG_FILE_TAGS) = "/path/to/loong/tags";
        BOOL_FLAG(logtail_mode) = true;

        std::string result = GenerateFileTagsDir();
        APSARA_TEST_EQUAL(result, "/path/to/loong/tags");
    }

    {
        STRING_FLAG(ALIYUN_LOG_FILE_TAGS) = "/path/to/aliyun/tags";
        STRING_FLAG(LOONG_FILE_TAGS) = "/path/to/loong/tags";
        BOOL_FLAG(logtail_mode) = true;

        std::string result = GenerateFileTagsDir();
        APSARA_TEST_EQUAL(result, "/path/to/loong/tags");
    }

    {
        STRING_FLAG(ALIYUN_LOG_FILE_TAGS) = "";
        STRING_FLAG(LOONG_FILE_TAGS) = "relative/path/tags";
        BOOL_FLAG(logtail_mode) = false;

        std::string result = GenerateFileTagsDir();
        APSARA_TEST_EQUAL(result,
                          AbsolutePath("relative/path/tags", AppConfig::GetInstance()->GetLoongcollectorConfDir()));
    }
}

#if defined(__linux__)
void AppConfigUnittest::TestCgroupResourceLimitFlagOff() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = false;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    DOUBLE_FLAG(cpu_usage_up_limit) = 2.0;
    INT64_FLAG(memory_usage_up_limit) = 2048;
    Json::Value conf;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(2.0));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(2048));
}

void AppConfigUnittest::TestCgroupResourceLimitV2() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetScaledCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
}

void AppConfigUnittest::TestCgroupV2ProcessHierarchy() {
    CgroupTempRoot tmp;
    const auto mount = tmp.root / "unified";
    const auto proc = tmp.root / "proc";
    WriteCgroupFile(proc / "cgroup", "0::/system.slice/collector.service\n");
    WriteCgroupFile(proc / "mountinfo", "12 1 0:7 / " + mount.string() + " rw shared:3 - cgroup2 none rw\n");
    const auto parent = mount / "system.slice";
    const auto leaf = parent / "collector.service";
    WriteCgroupFile(parent / "cpu.max", "100000 50000\n"); // 2 cores
    WriteCgroupFile(parent / "memory.max", "268435456\n");
    WriteCgroupFile(leaf / "cpu.max", "max 100000\n");
    WriteCgroupFile(leaf / "memory.max", "max\n");
    auto limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_EQUAL(limits.cpuCores.value_or(0), 2.0F);
    APSARA_TEST_EQUAL(limits.memoryMiB.value_or(0), int64_t(256));

    WriteCgroupFile(leaf / "cpu.max", "40000 10000\n"); // 4 cores, smaller raw quota than parent
    WriteCgroupFile(leaf / "memory.max", "134217728\n");
    limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_EQUAL(limits.cpuCores.value_or(0), 2.0F);
    APSARA_TEST_EQUAL(limits.memoryMiB.value_or(0), int64_t(128));
}

void AppConfigUnittest::TestCgroupNamespacedMount() {
    CgroupTempRoot tmp;
    const auto proc = tmp.root / "proc";
    const auto mount = tmp.root / "cgroup mount";
    const auto other = tmp.root / "other";
    const auto mountInfo = "10 1 0:5 /neighbor " + other.string() + " ro - cgroup2 none ro\n11 1 0:5 / "
        + tmp.root.string() + "/cgroup\\040mount ro - cgroup2 none ro\n";
    WriteCgroupFile(proc / "mountinfo", mountInfo);
    WriteCgroupFile(proc / "cgroup", "0::/\n"); // the visible mount root is the process cgroup
    WriteCgroupFile(mount / "cpu.max", "50000 100000\n");
    WriteCgroupFile(other / "cpu.max", "10000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "1048576\n"); // outside the mount
    auto limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_EQUAL(limits.cpuCores.value_or(0), 0.5F);
    APSARA_TEST_FALSE(limits.memoryMiB.has_value());

    WriteCgroupFile(proc / "cgroup", "0::/../outside\n");
    limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_FALSE(limits.cpuCores.has_value());
    APSARA_TEST_FALSE(limits.memoryMiB.has_value());
}

void AppConfigUnittest::TestCgroupV1ControllerMounts() {
    CgroupTempRoot tmp;
    const auto proc = tmp.root / "proc";
    const auto cpu = tmp.root / "scheduler";
    const auto mem = tmp.root / "memcg";
    WriteCgroupFile(proc / "cgroup", "2:cpuacct,cpu:/tenant/app\n3:memory:/services/agent\n0::/\n");
    WriteCgroupFile(proc / "mountinfo",
                    "20 1 0:2 /tenant " + cpu.string() + " rw - cgroup cgroup rw,cpu,cpuacct\n21 1 0:3 / "
                        + mem.string() + " rw - cgroup cgroup rw,memory\n");
    WriteCgroupFile(cpu / "cpu.cfs_quota_us", "150000\n");
    WriteCgroupFile(cpu / "cpu.cfs_period_us", "100000\n");
    WriteCgroupFile(cpu / "app" / "cpu.cfs_quota_us", "-1\n");
    WriteCgroupFile(mem / "services" / "memory.limit_in_bytes", "268435456\n");
    WriteCgroupFile(mem / "services" / "agent" / "memory.limit_in_bytes", "9223372036854771712\n");
    auto limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_EQUAL(limits.cpuCores.value_or(0), 1.5F);
    APSARA_TEST_EQUAL(limits.memoryMiB.value_or(0), int64_t(256));

    WriteCgroupFile(mem / "services" / "memory.use_hierarchy", "0\n");
    WriteCgroupFile(cpu / "app" / "cpu.cfs_quota_us", "75000\n");
    WriteCgroupFile(cpu / "app" / "cpu.cfs_period_us", "100000\n");
    limits = ReadCgroupLimits(kDefaultCgroupRoot, proc.string());
    APSARA_TEST_EQUAL(limits.cpuCores.value_or(0), 0.75F);
    APSARA_TEST_FALSE(limits.memoryMiB.has_value());
}

void AppConfigUnittest::TestCgroupResourceLimitPrecedence() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    SetEnv("cpu_usage_limit", "1.5");
    SetEnv("mem_usage_limit", "1024");
    Json::Value conf;
    conf["cpu_usage_limit"] = 2.5;
    conf["mem_usage_limit"] = 2048;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    // cgroup wins over both env and json when enabled and readable.
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
}

void AppConfigUnittest::TestCgroupResourceLimitReadFailFallback() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp; // empty root: no limit files
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    // (a) env baseline kept
    SetEnv("cpu_usage_limit", "0.8");
    SetEnv("mem_usage_limit", "1024");
    Json::Value conf;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.8));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
    UnsetEnv("cpu_usage_limit");
    UnsetEnv("mem_usage_limit");
    // (b) json baseline kept
    conf["cpu_usage_limit"] = 1.2;
    conf["mem_usage_limit"] = 768;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(1.2));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(768));
    // (c) flag default kept
    DOUBLE_FLAG(cpu_usage_up_limit) = 2.0;
    INT64_FLAG(memory_usage_up_limit) = 2048;
    Json::Value empty;
    AppConfig::GetInstance()->LoadResourceConf(empty);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(2.0));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(2048));
}

void AppConfigUnittest::TestCgroupResourceLimitUnlimited() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "max 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "max\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    AppConfig::GetInstance()->mCpuUsageUpLimit = 1.0F;
    AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(1.0));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
}

void AppConfigUnittest::TestCgroupResourceLimitPerResourceIndependence() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    // cpu finite, mem unlimited -> cpu applied, mem kept
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "max\n");
    AppConfig::GetInstance()->mCpuUsageUpLimit = 1.0F;
    AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
    // mirror: cpu unlimited, mem finite -> cpu kept, mem applied
    WriteCgroupFile(tmp.root / "cpu.max", "max 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    AppConfig::GetInstance()->mCpuUsageUpLimit = 1.0F;
    AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(1.0));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
}

void AppConfigUnittest::TestCgroupResourceLimitV1() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu" / "cpu.cfs_quota_us", "40000\n");
    WriteCgroupFile(tmp.root / "cpu" / "cpu.cfs_period_us", "100000\n");
    WriteCgroupFile(tmp.root / "memory" / "memory.limit_in_bytes", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
}

void AppConfigUnittest::TestCgroupResourceLimitV1CpuAcct() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu,cpuacct" / "cpu.cfs_quota_us", "40000\n");
    WriteCgroupFile(tmp.root / "cpu,cpuacct" / "cpu.cfs_period_us", "100000\n");
    WriteCgroupFile(tmp.root / "memory" / "memory.limit_in_bytes", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
}

void AppConfigUnittest::TestCgroupResourceLimitV1UnlimitedSentinels() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    WriteCgroupFile(tmp.root / "cpu" / "cpu.cfs_quota_us", "-1\n");
    WriteCgroupFile(tmp.root / "cpu" / "cpu.cfs_period_us", "100000\n");
    WriteCgroupFile(tmp.root / "memory" / "memory.limit_in_bytes", "9223372036854771712\n");
    AppConfig::GetInstance()->mCpuUsageUpLimit = 1.0F;
    AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(1.0));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
    // old-kernel LONG_MAX sentinel
    WriteCgroupFile(tmp.root / "memory" / "memory.limit_in_bytes", "9223372036854775807\n");
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
}

void AppConfigUnittest::TestCgroupResourceLimitMalformed() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    const std::vector<std::string> badCpu = {"abc 100000", "40000", "40000 0", "0 100000", "", "inf 100000"};
    for (const auto& content : badCpu) {
        WriteCgroupFile(tmp.root / "cpu.max", content);
        AppConfig::GetInstance()->mCpuUsageUpLimit = 1.0F;
        AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
        APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(1.0));
    }
    // double space is valid
    WriteCgroupFile(tmp.root / "cpu.max", "40000  100000");
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    // malformed memory
    const std::vector<std::string> badMem = {"abc", "", "inf", "-5"};
    for (const auto& content : badMem) {
        WriteCgroupFile(tmp.root / "memory.max", content);
        AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
        AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
        APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
    }
}

void AppConfigUnittest::TestCgroupResourceLimitTinyValues() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    WriteCgroupFile(tmp.root / "cpu.max", "1000 100000\n"); // 0.01 core, below 0.4 floor but accepted
    WriteCgroupFile(tmp.root / "memory.max", "524288\n"); // 0.5 MiB -> 0 MiB, rejected
    AppConfig::GetInstance()->mMemUsageUpLimit = 1024;
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.01));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(1024));
    // 128 MiB accepted below the 384 floor
    WriteCgroupFile(tmp.root / "memory.max", "134217728\n");
    AppConfig::GetInstance()->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(128));
}

void AppConfigUnittest::TestCgroupResourceLimitAutoScale() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    Json::Value conf;
    conf["resource_auto_scale"] = true;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_TRUE(AppConfig::GetInstance()->IsResourceAutoScale());
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetCpuUsageUpLimit(), float(0.4));
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetScaledCpuUsageUpLimit(), float(0.4));
}

void AppConfigUnittest::TestCgroupInputFlowControlOnIdleHost() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n");
    Json::Value conf;
    conf["input_flow_control"] = true;
    conf["resource_auto_scale"] = true;
    conf["cpu_usage_limit"] = 0.5;
    conf["machine_cpu_usage_threshold"] = 0.5;

    // A busy collector on an idle 8-core host is eligible for a scale-up on every full sample window.
    LogtailMonitor monitor;
    monitor.mCpuCores = 8;
    monitor.mScaledCpuUsageStep = 0.1F;
    monitor.mOsCpuStatForScale.mOsCpuUsage = 0.1F;
    monitor.mRealtimeCpuStat.mCpuUsage = 0.5F;
    monitor.mCpuArrayForScaleIdx = LogtailMonitor::CPU_STAT_FOR_SCALE_ARRAY_SIZE;
    for (int32_t i = 0; i < LogtailMonitor::CPU_STAT_FOR_SCALE_ARRAY_SIZE; ++i) {
        monitor.mOsCpuArrayForScale[i] = monitor.mOsCpuStatForScale.mOsCpuUsage;
        monitor.mCpuArrayForScale[i] = monitor.mRealtimeCpuStat.mCpuUsage;
    }

    auto cpuLevelAfterScaleCheck = [&]() {
        auto* cfg = AppConfig::GetInstance();
        cfg->LoadResourceConf(conf);
        monitor.mScaledCpuUsageUpLimit = cfg->GetCpuUsageUpLimit(); // same starting threshold as Init()
        monitor.CheckScaledCpuUsageUpLimit();
        return monitor.GetRealtimeCpuLevel();
    };

    WriteCgroupFile(tmp.root / "cpu.max", "50000 100000\n");
    APSARA_TEST_EQUAL(cpuLevelAfterScaleCheck(), 1.0F);
    BOOL_FLAG(resource_limit_from_cgroup) = false;
    APSARA_TEST_TRUE(cpuLevelAfterScaleCheck() < 1.0F);

    BOOL_FLAG(resource_limit_from_cgroup) = true;
    APSARA_TEST_EQUAL(cpuLevelAfterScaleCheck(), 1.0F);
    WriteCgroupFile(tmp.root / "cpu.max", "max 100000\n");
    APSARA_TEST_TRUE(cpuLevelAfterScaleCheck() < 1.0F);
    fs::remove(tmp.root / "cpu.max");
    APSARA_TEST_TRUE(cpuLevelAfterScaleCheck() < 1.0F);
}

void AppConfigUnittest::TestCgroupResourceLimitEnvOptIn() {
    ResourceLimitGuard guard;
    // Lowercase bare env name, same style as cpu_usage_limit / mem_usage_limit.
    BOOL_FLAG(resource_limit_from_cgroup) = false;
    SetEnv("resource_limit_from_cgroup", "true");
    AppConfig::GetInstance()->ParseEnvToFlags();
    APSARA_TEST_TRUE(BOOL_FLAG(resource_limit_from_cgroup));
    UnsetEnv("resource_limit_from_cgroup");
    // Lowercase cgroup_root_path.
    SetEnv("cgroup_root_path", "/tmp/some-cgroup-root");
    AppConfig::GetInstance()->ParseEnvToFlags();
    APSARA_TEST_EQUAL(STRING_FLAG(cgroup_root_path), std::string("/tmp/some-cgroup-root"));
    UnsetEnv("cgroup_root_path");
    // LOONG_ uppercase variant is equivalent.
    BOOL_FLAG(resource_limit_from_cgroup) = false;
    SetEnv("LOONG_RESOURCE_LIMIT_FROM_CGROUP", "true");
    AppConfig::GetInstance()->ParseEnvToFlags();
    APSARA_TEST_TRUE(BOOL_FLAG(resource_limit_from_cgroup));
    UnsetEnv("LOONG_RESOURCE_LIMIT_FROM_CGROUP");
}

void AppConfigUnittest::TestCgroupResourceLimitFeedsAdjustParameters() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    WriteCgroupFile(tmp.root / "memory.max", "536870912\n"); // 512 MiB
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    INT32_FLAG(polling_max_stat_count) = 200000;
    Json::Value conf;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    // scaleRatio = 512 / 100 = 5; nowMaxStatCount = 200000 / 20 = 10000; 10000 * 5 = 50000 (< 200000 cap)
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetMemUsageUpLimit(), int64_t(512));
    APSARA_TEST_EQUAL(INT32_FLAG(polling_max_stat_count), 50000);
}

void AppConfigUnittest::TestCgroupProcessThreadCountAutoDerive() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    WriteCgroupFile(tmp.root / "cpu.max", "40000 100000\n");
    auto* cfg = AppConfig::GetInstance();
    cfg->mProcessThreadCount = 7;
    cfg->LoadCgroupResourceLimit(Json::Value());
    APSARA_TEST_EQUAL(cfg->GetProcessThreadCount(), 1);
}

void AppConfigUnittest::TestCgroupProcessThreadCountSubCore() {
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(0.4F, 8), 1);
}

void AppConfigUnittest::TestCgroupProcessThreadCountFractionalRound() {
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(2.49F, 8), 2);
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(2.5F, 8), 3);
}

void AppConfigUnittest::TestCgroupProcessThreadCountExplicitEnv() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    WriteCgroupFile(tmp.root / "cpu.max", "400000 100000\n"); // 4 cores
    Json::Value conf;
    SetEnv("process_thread_count", "5");
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetProcessThreadCount(), 5);
    UnsetEnv("process_thread_count");
    SetEnv("LOONG_PROCESS_THREAD_COUNT", "6");
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetProcessThreadCount(), 6);
    UnsetEnv("LOONG_PROCESS_THREAD_COUNT");
}

void AppConfigUnittest::TestCgroupProcessThreadCountExplicitJson() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    WriteCgroupFile(tmp.root / "cpu.max", "400000 100000\n"); // 4 cores
    Json::Value conf;
    conf["process_thread_count"] = 5;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetProcessThreadCount(), 5);
}

void AppConfigUnittest::TestCgroupProcessThreadCountCpuUnreadable() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp; // empty root: no cpu limit file
    BOOL_FLAG(resource_limit_from_cgroup) = true;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    Json::Value conf;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetProcessThreadCount(), INT32_FLAG(process_thread_count));
}

void AppConfigUnittest::TestCgroupProcessThreadCountFlagOff() {
    ResourceLimitGuard guard;
    CgroupTempRoot tmp;
    WriteCgroupFile(tmp.root / "cpu.max", "400000 100000\n"); // 4 cores
    BOOL_FLAG(resource_limit_from_cgroup) = false;
    STRING_FLAG(cgroup_root_path) = tmp.root.string();
    Json::Value conf;
    AppConfig::GetInstance()->LoadResourceConf(conf);
    APSARA_TEST_EQUAL(AppConfig::GetInstance()->GetProcessThreadCount(), INT32_FLAG(process_thread_count));
}

void AppConfigUnittest::TestCgroupProcessThreadCountCap() {
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(10.0F, 1), 1);
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(10.0F, 2), 2);
    APSARA_TEST_EQUAL(AppConfig::deriveProcessThreadCount(10.0F, 0), 10); // unknown hardware concurrency
}
#endif

UNIT_TEST_CASE(AppConfigUnittest, TestRecurseParseJsonToFlags);
UNIT_TEST_CASE(AppConfigUnittest, TestParseEnvToFlags);
UNIT_TEST_CASE(AppConfigUnittest, TestLoadSingleValueEnvConfig);
UNIT_TEST_CASE(AppConfigUnittest, TestLoadStringParameter);
UNIT_TEST_CASE(AppConfigUnittest, TestIgnoredInterfacesConfig);
UNIT_TEST_CASE(AppConfigUnittest, TestIgnoredInterfacesEnv);
UNIT_TEST_CASE(AppConfigUnittest, TestBindInterfaceWorkingInterfacePrecedence);
UNIT_TEST_CASE(AppConfigUnittest, TestGenerateFileTagsDir);
#if defined(__linux__)
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitFlagOff);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitV2);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupV2ProcessHierarchy);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupNamespacedMount);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupV1ControllerMounts);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitPrecedence);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitReadFailFallback);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitUnlimited);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitPerResourceIndependence);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitV1);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitV1CpuAcct);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitV1UnlimitedSentinels);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitMalformed);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitTinyValues);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitAutoScale);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupInputFlowControlOnIdleHost);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitEnvOptIn);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupResourceLimitFeedsAdjustParameters);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountAutoDerive);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountSubCore);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountFractionalRound);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountExplicitEnv);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountExplicitJson);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountCpuUnreadable);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountFlagOff);
UNIT_TEST_CASE(AppConfigUnittest, TestCgroupProcessThreadCountCap);
#endif

} // namespace logtail

UNIT_TEST_MAIN
