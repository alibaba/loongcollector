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

package logregex

import (
	"context"
	"testing"

	"github.com/alibaba/ilogtail/plugins/processor/internal/processortest"

	"github.com/pingcap/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

var _ = check.Suite(&processorTestSuite{})

func Test(t *testing.T) {
	logger.InitTestLogger()
	check.TestingT(t)
}

type processorTestSuite struct {
	processor pipeline.Processor
}

func (s *processorTestSuite) SetUpTest(c *check.C) {
	s.processor = pipeline.Processors["processor_split_log_regex"]()
	_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))
	logger.Info(context.Background(), "set up", s.processor.Description())
}

func (s *processorTestSuite) TearDownTest(c *check.C) {

}

func (s *processorTestSuite) TestDefault(c *check.C) {
	{
		var log = "xxxx\nyyyy\nzzzz"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 3)
	}
	{
		var log = "xxxx\nyyyy\nzzzz\n"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 3)
	}
	{
		var log = "\nxxxx\nyyyy\nzzzz\n"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 4)
	}
}

func (s *processorTestSuite) TestMultiLine(c *check.C) {
	processor, _ := s.processor.(*ProcessorSplitRegex)
	processor.SplitRegex = "\\[.*"
	_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

	{
		var log = "[2017-12-12 00:00:00] 你好\nhello\n\n[2017xxxxxx]yyyy\n [zzzz\n["
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 3)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, "[2017-12-12 00:00:00] 你好\nhello\n")
		c.Assert(pipeline.GetStringValue(outLogs[1].Contents.Get("content")), check.Equals, "[2017xxxxxx]yyyy\n [zzzz")
		c.Assert(pipeline.GetStringValue(outLogs[2].Contents.Get("content")), check.Equals, "[")
	}

	// Case: only one matched line.
	{
		var log = "[2017-12-12 00:00:00] xxxxxx"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}

	// Case: only one matched line ends with line feed.
	{
		var log = "[2017-12-12 00:00:00] xxxxxx\n"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}

	// Case: one unmatched line.
	{
		var log = "xxxxxx"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}

	// Case: one unmatched line ends with line feed.
	{
		var log = "xxxxxx\n"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}

	// Case: multiple unmatched lines.
	{
		var log = "xxxxxx\nyyyyy\nzzzzzz"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}

	// Case: multiple unmatched lines end with line feed.
	{
		var log = "xxxxxx\nyyyyy\nzzzzzz\n"
		logEvent := processortest.Log("content", log)
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, log)
	}
}

func (s *processorTestSuite) TestPreserve(c *check.C) {
	{
		processor, _ := s.processor.(*ProcessorSplitRegex)
		processor.PreserveOthers = true
		processor.SplitRegex = "\\S+.*"
		processor.SplitKey = "content"
		_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

		var log = "[2017-12-12 00:00:00] 你好\n  hello\n\t\n[2017xxxxxx]yyyy\nzzzz\n\t["
		logEvent := processortest.Log("preserve_1", "1", "content", log, "preserve_2", "2")
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 3)
		c.Assert(outLogs[0].Contents.Len(), check.Equals, 3)
		c.Assert(outLogs[1].Contents.Len(), check.Equals, 3)
		c.Assert(outLogs[2].Contents.Len(), check.Equals, 3)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, "[2017-12-12 00:00:00] 你好\n  hello\n\t")
		c.Assert(pipeline.GetStringValue(outLogs[1].Contents.Get("content")), check.Equals, "[2017xxxxxx]yyyy")
		c.Assert(pipeline.GetStringValue(outLogs[2].Contents.Get("content")), check.Equals, "zzzz\n\t[")
		c.Assert(pipeline.GetStringValue(outLogs[1].Contents.Get("preserve_1")), check.Equals, "1")
		c.Assert(pipeline.GetStringValue(outLogs[1].Contents.Get("preserve_2")), check.Equals, "2")
	}

	{
		processor, _ := s.processor.(*ProcessorSplitRegex)
		processor.PreserveOthers = false
		processor.SplitRegex = "\\S+.*"
		processor.SplitKey = "content"
		_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

		var log = "[2017-12-12 00:00:00] 你好\n  hello\n\t\n[2017xxxxxx]yyyy\nzzzz\n\t["
		logEvent := processortest.Log("preserve_1", "1", "content", log, "preserve_2", "2")
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 3)
		c.Assert(outLogs[0].Contents.Len(), check.Equals, 1)
		c.Assert(outLogs[1].Contents.Len(), check.Equals, 1)
		c.Assert(outLogs[2].Contents.Len(), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, "[2017-12-12 00:00:00] 你好\n  hello\n\t")
		c.Assert(pipeline.GetStringValue(outLogs[1].Contents.Get("content")), check.Equals, "[2017xxxxxx]yyyy")
		c.Assert(pipeline.GetStringValue(outLogs[2].Contents.Get("content")), check.Equals, "zzzz\n\t[")
	}
}

func (s *processorTestSuite) TestNoKeyAlarm(c *check.C) {
	{
		processor, _ := s.processor.(*ProcessorSplitRegex)
		processor.PreserveOthers = false
		processor.NoKeyError = true
		processor.SplitRegex = "\\S+.*"
		processor.SplitKey = "no_this_key"
		_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

		var log = "[2017-12-12 00:00:00] 你好\n  hello\n\t\n[2017xxxxxx]yyyy\nzzzz\n\t["
		logEvent := processortest.Log("preserve_1", "1", "content", log, "preserve_2", "2")
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 0)
	}

	{
		processor, _ := s.processor.(*ProcessorSplitRegex)
		processor.PreserveOthers = true
		processor.NoKeyError = true
		processor.SplitRegex = "\\S+.*"
		processor.SplitKey = "no_this_key"
		_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

		var log = "[2017-12-12 00:00:00] 你好\n  hello\n\t\n[2017xxxxxx]yyyy\nzzzz\n\t["
		logEvent := processortest.Log("preserve_1", "1", "content", log, "preserve_2", "2")
		outLogs := processortest.Apply(s.processor, logEvent)
		c.Assert(len(outLogs), check.Equals, 1)
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("preserve_1")), check.Equals, "1")
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("content")), check.Equals, "[2017-12-12 00:00:00] 你好\n  hello\n\t\n[2017xxxxxx]yyyy\nzzzz\n\t[")
		c.Assert(pipeline.GetStringValue(outLogs[0].Contents.Get("preserve_2")), check.Equals, "2")
	}
}

func (s *processorTestSuite) TestEnableLogPositionMeta(c *check.C) {

	processor, _ := s.processor.(*ProcessorSplitRegex)
	processor.EnableLogPositionMeta = true
	processor.PreserveOthers = true
	processor.SplitRegex = "\\[.*"
	_ = s.processor.Init(mock.NewEmptyContext("p", "l", "c"))

	{
		{
			var log = "[2017-12-12 00:00:00] 你好\nhello\n\n[2017-12-12 00:00:00] yyyy\n[2017-12-12 00:00:00] 123"
			logEvent := processortest.Log("content", log)
			logEvent.SetOffset(1000)
			outLogs := processortest.Apply(s.processor, logEvent)
			c.Assert(len(outLogs), check.Equals, 3)
			s.assertLogPosition(c, outLogs[0], 1000)
			s.assertLogPosition(c, outLogs[1], 1036)
			s.assertLogPosition(c, outLogs[2], 1063)
		}
	}

	{
		{
			var log = "[2017-12-12 00:00:00] 你好\nhello\n\n [2017-12-12 00:00:00] yyyy\n[2017-12-12 00:00:00] 123"
			logEvent := processortest.Log("content", log)
			logEvent.SetOffset(1000)
			outLogs := processortest.Apply(s.processor, logEvent)
			c.Assert(len(outLogs), check.Equals, 2)
			s.assertLogPosition(c, outLogs[0], 1000)
			s.assertLogPosition(c, outLogs[1], 1064)
		}
	}
}

func (s *processorTestSuite) assertLogPosition(c *check.C, log *models.Log, offset uint64) {
	c.Assert(log.GetOffset(), check.Equals, offset)
}

// newSplitLogRegex builds the processor via its registered factory and
// applies the given config.
func newSplitLogRegex(t *testing.T, splitRegex, splitKey string, preserveOthers bool) *ProcessorSplitRegex {
	processor := pipeline.Processors["processor_split_log_regex"]().(*ProcessorSplitRegex)
	processor.SplitRegex = splitRegex
	processor.SplitKey = splitKey
	processor.PreserveOthers = preserveOthers
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	return processor
}

func newLogWithContent(key, value string) *models.Log {
	contents := models.NewLogContents()
	contents.Add(key, value)
	return &models.Log{Contents: contents}
}

// TestProcessorSplitLogRegex_ProcessSplitsLog asserts that a single Log whose
// SplitKey holds a multiline value is split into the expected number of Logs
// with the same segment values as TestMultiLine.
func TestProcessorSplitLogRegex_ProcessSplitsLog(t *testing.T) {
	processor := newSplitLogRegex(t, "\\[.*", "content", false)

	raw := "[2017-12-12 00:00:00] 你好\nhello\n\n[2017xxxxxx]yyyy\n [zzzz\n["
	log := newLogWithContent("content", raw)

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)

	values := make([]string, 0, len(results[0].Events))
	for _, event := range results[0].Events {
		logEvent, ok := event.(*models.Log)
		require.True(t, ok, "split result must be Log events")
		v, ok := logEvent.GetIndices().Get("content").(string)
		require.True(t, ok)
		values = append(values, v)
	}

	assert.Equal(t, []string{
		"[2017-12-12 00:00:00] 你好\nhello\n",
		"[2017xxxxxx]yyyy\n [zzzz",
		"[",
	}, values)
}

// TestProcessorSplitLogRegex_ProcessPassesThroughMetric asserts that the 1->N
// split still emits every produced Log while a Metric event in the same group
// passes through unchanged (never dropped).
func TestProcessorSplitLogRegex_ProcessPassesThroughMetric(t *testing.T) {
	processor := newSplitLogRegex(t, "\\[.*", "content", false)

	raw := "[2017-12-12 00:00:00] 你好\nhello\n\n[2017xxxxxx]yyyy\n [zzzz\n["
	log := newLogWithContent("content", raw)
	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log, metric}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)

	var logs, metrics int
	var passedMetric *models.Metric
	for _, event := range results[0].Events {
		switch e := event.(type) {
		case *models.Log:
			logs++
		case *models.Metric:
			metrics++
			passedMetric = e
		}
	}

	assert.Equal(t, 3, logs, "input log must be split into 3 logs")
	assert.Equal(t, 1, metrics, "metric event must pass through unchanged")
	require.NotNil(t, passedMetric)
	assert.Equal(t, "m", passedMetric.GetName())
}

func TestSplitLogRegexUsesFirstMatchAndByteOffsets(t *testing.T) {
	processor := newSplitLogRegex(t, "(a|ab)|(b)", "payload", true)
	processor.EnableLogPositionMeta = true
	log := processortest.Log("payload", "前\nab\n\nb\na", "other", "keep")
	log.SetOffset(42)
	log.SetRawSize(12)
	log.GetTags().Add("tenant", "keep")

	outputs := processortest.Apply(processor, log)
	require.Len(t, outputs, 3)
	for i, want := range []string{"前\nab\n", "b", "a"} {
		out := outputs[i]
		require.Equal(t, want, out.GetIndices().Get("payload"))
		require.Equal(t, []uint64{42, 50, 52}[i], out.GetOffset())
		require.Equal(t, uint64(12), out.GetRawSize())
		require.Equal(t, "keep", out.GetIndices().Get("other"))
		require.Equal(t, "keep", out.GetTags().Get("tenant"))
	}
}

func TestSplitLogRegexAnchoredMatcherAndNativeLogMetadata(t *testing.T) {
	processor := newSplitLogRegex(t, `^[AB] id=\w+,\d{12} level=INFO msg=[0-9a-f]+$`, "payload", false)
	processor.EnableLogPositionMeta = true
	require.NotNil(t, processor.ascii)
	first := "A id=a,012345678901 level=INFO msg=0123"
	second := "B id=_1,987654321012 level=INFO msg=abc"
	rejected := "A id=ñ,012345678901 level=INFO msg=0123"
	raw := first + "\n" + rejected + "\n" + second

	setUp := models.NewLogWithOrderedContents(2)
	setUp.Name, setUp.Level, setUp.SpanID, setUp.TraceID = "name", "info", "span", "trace"
	setUp.Timestamp, setUp.ObservedTimestamp = 123, 234
	setUp.Offset, setUp.RawSize = 40, 2345
	setUp.GetTags().Add("source", "native")
	setUp.GetIndices().Add("other", []byte("original"))
	setUp.GetIndices().Add("payload", raw)

	out := processortest.Apply(processor, setUp)
	require.Len(t, out, 2)
	for i, value := range []string{first + "\n" + rejected, second} {
		clone := out[i]
		require.Equal(t, value, clone.GetIndices().Get("payload"))
		require.Equal(t, 1, clone.GetIndices().Len())
		require.Equal(t, uint64(40)+[]uint64{0, uint64(len(first) + len(rejected) + 2)}[i], clone.Offset)
		require.Equal(t, setUp.RawSize, clone.RawSize)
		require.Equal(t, setUp.Timestamp, clone.Timestamp)
		require.Equal(t, setUp.ObservedTimestamp, clone.ObservedTimestamp)
		require.Equal(t, setUp.Name, clone.Name)
		require.Equal(t, setUp.Level, clone.Level)
		require.Equal(t, setUp.SpanID, clone.SpanID)
		require.Equal(t, setUp.TraceID, clone.TraceID)
		require.Equal(t, "native", clone.GetTags().Get("source"))
	}
	out[0].GetTags().Delete("source")
	require.Equal(t, "native", out[1].GetTags().Get("source"))
	require.Equal(t, "native", setUp.GetTags().Get("source"))
	require.Equal(t, []byte("original"), setUp.GetIndices().Get("other"))
}

type splitRegexWrappedTags struct{ models.Tags }

func TestSplitLogRegexCompactAndFullClones(t *testing.T) {
	const text = "前\nAB\nB\n\xffC\nA\n"
	for _, preserve := range []bool{false, true} {
		name := "only payload"
		if preserve {
			name = "preserved fields"
		}
		t.Run(name, func(t *testing.T) {
			p := newSplitLogRegex(t, "(A|AB)|B|�C", "payload", preserve)
			p.EnableLogPositionMeta = true
			for _, wrapTags := range []bool{false, true} {
				input := models.NewLogWithOrderedContents(3)
				input.Name, input.Level, input.TraceID, input.SpanID = "log", "info", "trace", "span"
				input.Timestamp, input.ObservedTimestamp = 123, 234
				input.Offset, input.RawSize = 40, 99
				input.Tags.Add("tenant", "source")
				if wrapTags {
					// A custom tag container prevents the compact clone.
					input.Tags = splitRegexWrappedTags{input.Tags}
				}
				body, before := []byte(text), []byte("field")
				input.Contents.Add("before", before)
				input.Contents.Add("payload", body)
				input.Contents.Add("after", "keep")

				outputs := processortest.Apply(p, input)
				clear(body)
				require.Len(t, outputs, 4)
				for i, want := range []string{"前\nAB", "B", "\xffC", "A\n"} {
					got := outputs[i]
					require.NotSame(t, input, got)
					require.Equal(t, want, got.Contents.Get("payload"))
					require.Equal(t, uint64(40)+[]uint64{0, 7, 9, 12}[i], got.Offset)
					require.Equal(t, input.RawSize, got.RawSize)
					require.Equal(t, input.Timestamp, got.Timestamp)
					require.Equal(t, input.ObservedTimestamp, got.ObservedTimestamp)
					require.Equal(t, input.Name, got.Name)
					require.Equal(t, input.Level, got.Level)
					require.Equal(t, input.TraceID, got.TraceID)
					require.Equal(t, input.SpanID, got.SpanID)
					require.Equal(t, "source", got.Tags.Get("tenant"))
					var keys []string
					for key := range models.LogContentEntries(got.Contents) {
						keys = append(keys, key)
					}
					if preserve {
						require.Equal(t, []string{"before", "after", "payload"}, keys)
						require.Equal(t, "field", string(got.Contents.Get("before").([]byte)))
						require.Equal(t, "keep", got.Contents.Get("after"))
					} else {
						require.Equal(t, []string{"payload"}, keys)
					}
				}

				first := outputs[0]
				first.Tags.Iterator()["tenant"] = "changed"
				first.Contents.Add("extra", "new")
				first.Contents.Iterator()["payload"] = "changed"
				if preserve {
					first.Contents.Get("before").([]byte)[0] = 'F'
				}
				for _, sibling := range outputs[1:] {
					require.NotSame(t, first, sibling)
					require.Equal(t, "source", sibling.Tags.Get("tenant"))
					require.False(t, sibling.Contents.Contains("extra"))
					require.NotEqual(t, "changed", sibling.Contents.Get("payload"))
					if preserve {
						require.Equal(t, "field", string(sibling.Contents.Get("before").([]byte)))
					}
				}
				require.Equal(t, "source", input.Tags.Get("tenant"))
				require.False(t, input.Contents.Contains("extra"))
				require.Equal(t, []byte("field"), before)
			}
		})
	}
}
