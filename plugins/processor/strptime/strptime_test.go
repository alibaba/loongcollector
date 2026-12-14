// Copyright 2021 iLogtail Authors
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

package processorstrptime

import (
	"strconv"
	"testing"
	"time"

	"github.com/alibaba/ilogtail/plugins/processor/internal/processortest"

	"github.com/knz/strtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func init() {
	logger.InitTestLogger(logger.OptionOpenMemoryReceiver)
}

func newProcessor(format string, utcOffset int, enablePreciseTimestamp bool) (*Strptime, error) {
	ctx := mock.NewEmptyContext("p", "c", "l")
	processor := newStrptime()
	processor.Format = format
	if utcOffset != nilUTCOffset {
		processor.UTCOffset = utcOffset
		processor.AdjustUTCOffset = true
	}
	processor.EnablePreciseTimestamp = enablePreciseTimestamp
	err := processor.Init(ctx)
	return processor, err
}

func TestSourceKey(t *testing.T) {
	format := "%Y/%m/%d"
	processor, err := newProcessor(format, nilUTCOffset, true)
	require.NoError(t, err)

	nowTime := time.Now()
	tests := []struct {
		SourceKey    string
		Keys         []string
		Values       []string
		ExpectedTime int64
	}{
		// Empty SourceKey, leave time field alone.
		{"", []string{"K1", "K2"}, []string{"2016/01/02", "..."}, 0},
		{"", []string{"K2", "K1"}, []string{"2016/01/03", "..."}, 0},
		// Has SourceKey, use it.
		{"K2", []string{"K0", "K2", "K1"}, []string{"K0 value", "2016/01/02", "K1 value"}, time.Date(2016, time.January, 2, 0, 0, 0, 0, nowTime.Location()).Unix()},
		{"K0", []string{"K0", "K2", "K1"}, []string{"2016/01/02", "K2 value", "K1 value"}, time.Date(2016, time.January, 2, 0, 0, 0, 0, nowTime.Location()).Unix()},
		{"K1", []string{"K0", "K2", "K1"}, []string{"K0 value", "K2 value", "2016/01/02"}, time.Date(2016, time.January, 2, 0, 0, 0, 0, nowTime.Location()).Unix()},
	}

	for idx, test := range tests {
		log := processortest.Log()
		for idx, key := range test.Keys {
			log.Contents.Add(key, test.Values[idx])
		}

		logger.ClearMemoryLog()
		processor.SourceKey = test.SourceKey
		processortest.Apply(processor, log)
		require.Equal(t, 0, logger.GetMemoryLogCount())
		require.Equal(t, test.ExpectedTime, int64(log.GetTimestamp()/uint64(time.Second)), "Test case %v failed", idx)
		if len(test.SourceKey) == 0 {
			require.Equal(t, log.Contents.Len(), len(test.Keys))
		} else {
			require.Equal(t, log.Contents.Len(), len(test.Keys)+1)
			require.Equal(t, true, log.Contents.Contains(processor.PreciseTimestampKey))
		}
	}
}

func TestFormat(t *testing.T) {
	time.Local = time.UTC
	logger.ClearMemoryLog()
	tests := []struct {
		InputTimeStr     string
		Format           string
		ExpectedTime     int64
		PreciseTimeStamp int64
	}{
		{"2016/01/02", "%Y/%m/%d",
			time.Date(2016, time.January, 2, 0, 0, 0, 0, time.UTC).Unix(),
			time.Date(2016, time.January, 2, 0, 0, 0, 0, time.UTC).UnixNano() / 1e6},
		{"2016/01/02 12:59:59", "%Y/%m/%d %H:%M:%S",
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).UnixNano() / 1e6},
		{"2016/01/02-12:59:59", "%Y/%m/%d-%H:%M:%S",
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).UnixNano() / 1e6},
		{"2016/01/02 12:59:59.1234", "%Y/%m/%d %H:%M:%S.%f",
			time.Date(2016, time.January, 2, 12, 59, 59, 123400000, time.UTC).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 123400000, time.UTC).UnixNano() / 1e6},
		{"2016/01/02 12:59:59.987654321 +0700 (UTC)", "%Y/%m/%d %H:%M:%S.%f %z (%Z)",
			time.Date(2016, time.January, 2, 12, 59, 59, 987654321, time.FixedZone("UTC+7", 7*60*60)).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 987654321, time.FixedZone("UTC+7", 7*60*60)).UnixNano() / 1e6},
		{"1451710799", "%s",
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano() / 1e6},
		{"1451710799123", "%s",
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano() / 1e6},
		{"1451710799123456", "%s",
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano() / 1e6},
		{"2016/Jan/02 12:59:59,123456", "%Y/%b/%d %H:%M:%S,%f",
			time.Date(2016, time.January, 2, 12, 59, 59, 123456000, time.UTC).Unix(),
			time.Date(2016, time.January, 2, 12, 59, 59, 123456000, time.UTC).UnixNano() / 1e6},
		{"2019-07-15T04:16:47:123Z",
			"%Y-%m-%dT%H:%M:%S:%f",
			time.Date(2019, time.July, 15, 4, 16, 47, 123000000, time.UTC).Unix(),
			time.Date(2019, time.July, 15, 4, 16, 47, 123000000, time.UTC).UnixNano() / 1e6,
		},
	}
	for idx, test := range tests {
		processor, err := newProcessor(test.Format, nilUTCOffset, true)
		require.NoError(t, err)

		log := processortest.Log()
		log.Contents.Add(defaultSourceKey, test.InputTimeStr)
		processortest.Apply(processor, log)
		require.Equal(t, 0, logger.GetMemoryLogCount())
		require.Equal(t, test.ExpectedTime, int64(log.GetTimestamp()/uint64(time.Second)), "Test case %v failed", idx)

		require.Equal(t, log.Contents.Len(), 2) // time + precise_timestamp
		require.True(t, log.Contents.Contains(defaultSourceKey))
		require.Equal(t, test.InputTimeStr, log.Contents.Get(defaultSourceKey))
		require.True(t, log.Contents.Contains(defaultPreciseTimestampKey))
		require.Equal(t, strconv.FormatInt(test.PreciseTimeStamp, 10), log.Contents.Get(defaultPreciseTimestampKey))
	}
}

func TestUTCOffsetWithTimeZone(t *testing.T) {
	tests := []struct {
		Format       string
		InputTimeStr string
	}{
		{"%Y/%m/%d %H:%M:%S %f", "2016/01/02 12:59:59 1"},
		{"%Y/%m/%d %H:%M:%S.%f %z (%Z)", "2016/01/02 12:59:59.12 +0700 (UTC)"},
	}

	// Default processor, without UTCOffset configuration.
	{
		results := []time.Time{
			time.Date(2016, time.January, 2, 12, 59, 59, 100000000, time.Now().Location()),
			time.Date(2016, time.January, 2, 5, 59, 59, 120000000, time.FixedZone("UTC", 0)),
		}
		for idx, test := range tests {
			processor, err := newProcessor(test.Format, nilUTCOffset, true)
			require.NoError(t, err)
			log := processortest.Log()
			log.Contents.Add(defaultSourceKey, test.InputTimeStr)
			processortest.Apply(processor, log)
			require.Equal(t, 0, logger.GetMemoryLogCount())
			require.Equal(t, results[idx].Unix(), int64(log.GetTimestamp()/uint64(time.Second)))

			require.Equal(t, log.Contents.Len(), 2) // time + precise_timestamp
			require.True(t, log.Contents.Contains(defaultSourceKey))
			require.Equal(t, test.InputTimeStr, log.Contents.Get(defaultSourceKey))
			require.True(t, log.Contents.Contains(defaultPreciseTimestampKey))
			require.Equal(t, strconv.FormatInt(results[idx].UnixNano()/1e6, 10), log.Contents.Get(defaultPreciseTimestampKey))
		}
	}

	// Processor with UTCOffset enabled.
	{
		offset := -8 * 60 * 60
		results := []time.Time{
			time.Date(2016, time.January, 2, 12, 59, 59, 100000000, time.FixedZone("", offset)),
			time.Date(2016, time.January, 2, 5, 59, 59, 120000000, time.FixedZone("", offset)),
		}
		for idx, test := range tests {
			processor, err := newProcessor(test.Format, offset, true)
			require.NoError(t, err)
			processor.AdjustUTCOffset = true
			log := processortest.Log()
			log.Contents.Add(defaultSourceKey, test.InputTimeStr)
			processortest.Apply(processor, log)
			require.Equal(t, 0, logger.GetMemoryLogCount())
			require.Equal(t, int64(log.GetTimestamp()/uint64(time.Second)), results[idx].Unix())

			require.Equal(t, log.Contents.Len(), 2) // time + precise_timestamp
			require.True(t, log.Contents.Contains(defaultSourceKey))
			require.Equal(t, test.InputTimeStr, log.Contents.Get(defaultSourceKey))
			require.True(t, log.Contents.Contains(defaultPreciseTimestampKey))
			require.Equal(t, strconv.FormatInt(results[idx].UnixNano()/1e6, 10), log.Contents.Get(defaultPreciseTimestampKey))
		}
	}
}

func TestUTCOffset(t *testing.T) {
	invalidUTCOffsets := []int{
		-13 * 60 * 60, 19 * 60 * 60,
	}
	for idx, offset := range invalidUTCOffsets {
		_, err := newProcessor("%Y", offset, true)
		t.Log(err)
		require.Error(t, err, "Test case %v failed", idx)
	}

	validUTCOffsets := []int{
		8 * 60 * 60, -4 * 60 * 60, 12 * 60 * 60, -10 * 60 * 60,
	}
	for idx, offset := range validUTCOffsets {
		processor, err := newProcessor("%Y/%m/%d", offset, true)
		require.NoError(t, err, "Test case %v failed", idx)

		log := processortest.Log()
		log.Contents.Add(defaultSourceKey, "2016/01/02")
		processortest.Apply(processor, log)
		require.Equal(t, time.Date(
			2016, time.January, 2, 0, 0, 0, 0, time.FixedZone("FixedZone", offset)).Unix(),
			int64(log.GetTimestamp()/uint64(time.Second)), "Test case %v failed", idx)

		processor, err = newProcessor("%Y/%m/%d %z", offset, true)
		require.NoError(t, err, "Test case {} failed", idx)
		log.Contents.Add(defaultSourceKey, "2016/01/02 +0400")
		processortest.Apply(processor, log)
		require.Equal(t, time.Date(
			2016, time.January, 1, 20, 0, 0, 0, time.FixedZone("FixedZone", offset)).Unix(),
			int64(log.GetTimestamp()/uint64(time.Second)), "Test case %v failed", idx)
	}
}

func TestKeepSource(t *testing.T) {
	processor, err := newProcessor("%Y/%m/%d", nilUTCOffset, true)
	require.NoError(t, err)
	{
		log := processortest.Log()
		log.Contents.Add(defaultSourceKey, "2016/01/02")
		processortest.Apply(processor, log)
		require.Equal(t, time.Date(
			2016, time.January, 2, 0, 0, 0, 0, time.Now().Location()).Unix(), int64(log.GetTimestamp()/uint64(time.Second)))
		require.Equal(t, 2, log.Contents.Len()) // time + precise_timestamp
	}

	{
		log := processortest.Log()
		log.Contents.Add(defaultSourceKey, "2016/01/02")
		processor.KeepSource = false
		log.Timestamp = 0
		processortest.Apply(processor, log)
		require.Equal(t, time.Date(
			2016, time.January, 2, 0, 0, 0, 0, time.Now().Location()).Unix(), int64(log.GetTimestamp()/uint64(time.Second)))
		require.Equal(t, 1, log.Contents.Len()) // precise_timestamp
		require.True(t, log.Contents.Contains(defaultPreciseTimestampKey))
	}
}

func TestAlarmIfFail(t *testing.T) {
	processor, err := newProcessor("%Y/%m/%d", nilUTCOffset, true)
	require.NoError(t, err)

	log := processortest.Log()
	log.Contents.Add(defaultSourceKey, "/01/02")
	processortest.Apply(processor, log)
	require.Equal(t, 1, logger.GetMemoryLogCount())
	require.Equal(t, log.Contents.Len(), 1)

	processor.AlarmIfFail = false
	logger.ClearMemoryLog()
	processortest.Apply(processor, log)
	require.Equal(t, 0, logger.GetMemoryLogCount())
	require.Equal(t, log.Contents.Len(), 1)
}

func TestPreciseTimestamp(t *testing.T) {
	{
		time.Local = time.UTC
		logger.ClearMemoryLog()
		tests := []struct {
			InputTimeStr        string
			Format              string
			PreciseTimestampKey string
			PreciseTimeUint     string
			ExpectedTime        int64
			PreciseTimeStamp    int64
		}{
			{"2016/01/02", "%Y/%m/%d", defaultPreciseTimestampKey, timeStampMilliSecond,
				time.Date(2016, time.January, 2, 0, 0, 0, 0, time.UTC).Unix(),
				time.Date(2016, time.January, 2, 0, 0, 0, 0, time.UTC).UnixNano() / 1e6},
			{"2016/01/02 12:59:59", "%Y/%m/%d %H:%M:%S", defaultPreciseTimestampKey, timeStampMicroSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC).UnixNano() / 1e3},
			{"2016/01/02-12:59:59.1", "%Y/%m/%d-%H:%M:%S.%f", defaultPreciseTimestampKey, timeStampNanoSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 100000000, time.UTC).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 100000000, time.UTC).UnixNano()},
			{"2016/01/02 12:59:59.1234", "%Y/%m/%d %H:%M:%S.%f", "new_key", timeStampMicroSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 123400000, time.UTC).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 123400000, time.UTC).UnixNano() / 1e3},
			{"2016/01/02 12:59:59.987654321 +0700 (UTC)", "%Y/%m/%d %H:%M:%S.%f %z (%Z)", "new_key", timeStampNanoSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 987654321, time.FixedZone("UTC+7", 7*60*60)).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 987654321, time.FixedZone("UTC+7", 7*60*60)).UnixNano()},
			{"1451710799", "%s", "new_key", timeStampNanoSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano()},
			{"1451710799123", "%s", "new_key", timeStampMicroSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano() / 1e3},
			{"1451710799123456", "%s", "new_key", timeStampMicroSecond,
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 0, time.FixedZone("UTC+8", 8*60*60)).UnixNano() / 1e3},
			{"2016/Jan/02 12:59:59,123456", "%Y/%b/%d %H:%M:%S,%f", "new_key", "",
				time.Date(2016, time.January, 2, 12, 59, 59, 123456000, time.UTC).Unix(),
				time.Date(2016, time.January, 2, 12, 59, 59, 123456000, time.UTC).UnixNano() / 1e6},
			{"2019-07-15T04:16:47:123Z", "%Y-%m-%dT%H:%M:%S:%f", "new_key", timeStampMicroSecond,
				time.Date(2019, time.July, 15, 4, 16, 47, 123000000, time.UTC).Unix(),
				time.Date(2019, time.July, 15, 4, 16, 47, 123000000, time.UTC).UnixNano() / 1e3,
			},
		}
		for idx, test := range tests {
			processor, err := newProcessor(test.Format, nilUTCOffset, true)
			processor.PreciseTimestampKey = test.PreciseTimestampKey
			processor.PreciseTimestampUnit = test.PreciseTimeUint
			require.NoError(t, err)

			log := processortest.Log()
			log.Contents.Add(defaultSourceKey, test.InputTimeStr)
			processortest.Apply(processor, log)
			require.Equal(t, 0, logger.GetMemoryLogCount())
			require.Equal(t, test.ExpectedTime, int64(log.GetTimestamp()/uint64(time.Second)), "Test case %v failed", idx)

			require.Equal(t, log.Contents.Len(), 2) // time + precise_timestamp
			require.True(t, log.Contents.Contains(defaultSourceKey))
			require.Equal(t, test.InputTimeStr, log.Contents.Get(defaultSourceKey))
			require.True(t, log.Contents.Contains(test.PreciseTimestampKey))
			require.Equal(t, strconv.FormatInt(test.PreciseTimeStamp, 10), log.Contents.Get(test.PreciseTimestampKey))
		}
	}

	{
		processor, _ := newProcessor("%Y/%m/%d", nilUTCOffset, false)
		log := processortest.Log()
		log.Contents.Add(defaultSourceKey, "2016/01/02")
		processor.KeepSource = false
		log.Timestamp = 0
		processortest.Apply(processor, log)
		require.Equal(t, time.Date(
			2016, time.January, 2, 0, 0, 0, 0, time.Now().Location()).Unix(), int64(log.GetTimestamp()/uint64(time.Second)))
		require.Equal(t, 0, log.Contents.Len()) // precise_timestamp
	}
}

func TestStrptime_ProcessSetsTimestamp(t *testing.T) {
	time.Local = time.UTC
	processor, err := newProcessor("%Y/%m/%d %H:%M:%S", nilUTCOffset, true)
	require.NoError(t, err)

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add(defaultSourceKey, "2016/01/02 12:59:59")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	expected := time.Date(2016, time.January, 2, 12, 59, 59, 0, time.UTC)
	// models.Log.Timestamp is in nanoseconds.
	assert.Equal(t, uint64(expected.Unix())*uint64(time.Second), log.GetTimestamp())
	// Source key kept by default, precise timestamp written.
	assert.True(t, log.GetIndices().Contains(defaultSourceKey))
	require.True(t, log.GetIndices().Contains(defaultPreciseTimestampKey))
	assert.Equal(t, strconv.FormatInt(expected.UnixNano()/1e6, 10),
		log.GetIndices().Get(defaultPreciseTimestampKey))
}

func TestStrptime_ProcessKeepSourceFalse(t *testing.T) {
	time.Local = time.UTC
	processor, err := newProcessor("%Y/%m/%d", nilUTCOffset, false)
	require.NoError(t, err)
	processor.KeepSource = false

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add(defaultSourceKey, "2016/01/02")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	expected := time.Date(2016, time.January, 2, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, uint64(expected.Unix())*uint64(time.Second), log.GetTimestamp())
	assert.False(t, log.GetIndices().Contains(defaultSourceKey), "source key must be removed when KeepSource is false")
}

func TestStrptime_ProcessPassesThroughMetric(t *testing.T) {
	processor, err := newProcessor("%Y/%m/%d", nilUTCOffset, true)
	require.NoError(t, err)

	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{metric}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)
	require.Len(t, results[0].Events, 1)
	_, ok := results[0].Events[0].(*models.Metric)
	assert.True(t, ok, "metric event must pass through unchanged")
}

func TestParseTimeUnixSecondsMatchesStrptime(t *testing.T) {
	for _, value := range []string{
		"1577836800",
		"2147483647", // The largest signed long on 32-bit platforms.
		"2147483648", // Use the C implementation for a wider value.
		"9999999999",
		"0000000000",
		"-000000001",
		"+000000001",
		" 157783680",
		"12345extra",
		"\x00123456789",
		"invalid___",
	} {
		t.Run(strconv.Quote(value), func(t *testing.T) {
			want, wantErr := strtime.Strptime(value, "%s")
			got, gotErr := parseTime(value, "%s")
			if wantErr != nil {
				require.EqualError(t, gotErr, wantErr.Error())
				return
			}
			require.NoError(t, gotErr)
			require.True(t, got.Equal(want), "expected %s, got %s", want, got)
		})
	}
}

func TestStrptimeUnixSecondsTruncatesBeforeApplyingOffset(t *testing.T) {
	if !nativeUnixSeconds {
		t.Skip("the C strptime implementation requires cgo")
	}

	const offset = 8 * 60 * 60
	processor, err := newProcessor("%s", offset, true)
	require.NoError(t, err)
	processor.SourceKey = models.BodyKey

	log := models.NewLogWithOrderedContents(1)
	body := []byte("1577836800123 id=example")
	models.SetOwnedLogBody(log, body)
	processor.processLogEvent(log)

	want := time.Unix(1577836800-offset, 0)
	require.Equal(t, uint64(want.Unix())*uint64(time.Second), log.GetTimestamp())
	require.Equal(t, strconv.FormatInt(want.UnixMilli(), 10), log.GetIndices().Get(defaultPreciseTimestampKey))
	require.Equal(t, body, log.GetIndices().Get(models.BodyKey))
}

func TestStrptimeUnixSecondsKeepsShortInputBoundsBehavior(t *testing.T) {
	processor, err := newProcessor("%s", nilUTCOffset, false)
	require.NoError(t, err)
	processor.SourceKey = models.BodyKey

	log := models.NewLogWithOrderedContents(1)
	body := append(make([]byte, 0, 32), "12345"...)
	models.SetOwnedLogBody(log, body)
	require.Panics(t, func() { processor.processLogEvent(log) })
}
