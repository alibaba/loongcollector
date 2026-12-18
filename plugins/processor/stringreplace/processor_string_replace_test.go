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

package stringreplace

import (
	"strings"
	"testing"
	"time"

	"github.com/alibaba/ilogtail/plugins/processor/internal/processortest"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	pm "github.com/alibaba/ilogtail/pluginmanager"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestInitError(t *testing.T) {
	Convey("Init error.", t, func() {
		Convey("Regex error", func() {
			processor := &ProcessorStringReplace{
				SourceKey:     "content",
				Method:        MethodRegex,
				Match:         "{\\",
				ReplaceString: "",
			}
			err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
			So(err, ShouldNotBeNil)
		})

		Convey("No SourceKey error", func() {
			processor := &ProcessorStringReplace{
				Method: MethodRegex,
				Match:  "{}",
			}
			err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
			So(err, ShouldNotBeNil)
			So(processor.ReplaceString, ShouldEqual, "")
		})

		Convey("No Method error", func() {
			processor := &ProcessorStringReplace{}
			err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
			So(err, ShouldNotBeNil)
			So(processor.ReplaceString, ShouldEqual, "")
		})

		Convey("No Match error", func() {
			processor := &ProcessorStringReplace{
				Method: MethodConst,
			}
			err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
			So(err, ShouldNotBeNil)
			So(processor.ReplaceString, ShouldEqual, "")
		})
	})

}

func TestProcessorStringReplaceWork(t *testing.T) {
	Convey("Test Match = regex.", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodRegex,
			Match:         "\\\\u\\w+\\[\\d{1,3};*\\d{1,3}m|N/A",
			ReplaceString: "",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test regex1", func() {
			record := `2022-09-16 09:03:31.013 \u001b[32mINFO \u001b[0;39m \u001b[34m[TID: N/A]\u001b[0;39m [\u001b[35mThread-30\u001b[0;39m] \u001b[36mc.s.govern.polygonsync.job.BlockTask\u001b[0;39m : 区块采集------结束------\r`
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `2022-09-16 09:03:31.013 INFO  [TID: ] [Thread-30] c.s.govern.polygonsync.job.BlockTask : 区块采集------结束------\r`)
		})

		processor = &ProcessorStringReplace{
			SourceKey:     "ip",
			Method:        MethodRegex,
			Match:         "(\\d.*\\.)\\d+",
			ReplaceString: "$1*/24",
		}
		err = processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test regex2 Group", func() {
			ipRecord := `10.10.239.16`
			log := processortest.Log()
			log.Contents.Add("ip", ipRecord)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`ip`)), ShouldEqual, `10.10.239.*/24`)
		})

		processor = &ProcessorStringReplace{
			SourceKey:     "ip",
			Method:        MethodRegex,
			Match:         ".\\d ",
			ReplaceString: "0/24 ",
		}
		err = processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test regex3 Group", func() {
			ipRecord := `10.10.239.16 10.10.238.10 `
			log := processortest.Log()
			log.Contents.Add("ip", ipRecord)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`ip`)), ShouldEqual, `10.10.239.0/24 10.10.238.0/24 `)
		})

		processor = &ProcessorStringReplace{
			SourceKey:     "attribute",
			Method:        MethodRegex,
			Match:         "(?<!(\\d|\\w))(13[0-9]|14[5-9]|15[0-35-9]|16[25-7]|17[0-8]|18[0-9]|19[0135689])(\\d{4})(\\d{4})(?!(\\d|\\w))",
			ReplaceString: "$2****$4",
		}
		err = processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test regex4 Group(match fail)", func() {
			ipRecord := "{\"http.method\":\"GET\",\"http.status_code\":\"200\",\"http.url\":\"http://\",\"requestClientIp\":\"0.0.0.0\",\"requestHeader\":\"Accept=[text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7]\\nAuth=null\\nHost=[]\",\"requestParams\":\"{\\\"userId\\\":\\\"666666\\\"}\",\"responseBody\":\"{\\\"msg\\\":\\\"OK\\\",\\\"code\\\":0,\\\"data\\\":[],\\\"success\\\":true,\\\"error\\\":false}\"}"
			log := processortest.Log()
			log.Contents.Add("attribute", ipRecord)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`attribute`)), ShouldEqual, "{\"http.method\":\"GET\",\"http.status_code\":\"200\",\"http.url\":\"http://\",\"requestClientIp\":\"0.0.0.0\",\"requestHeader\":\"Accept=[text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7]\\nAuth=null\\nHost=[]\",\"requestParams\":\"{\\\"userId\\\":\\\"666666\\\"}\",\"responseBody\":\"{\\\"msg\\\":\\\"OK\\\",\\\"code\\\":0,\\\"data\\\":[],\\\"success\\\":true,\\\"error\\\":false}\"}")
		})
	})
}

func TestProcessorConstReplaceWork(t *testing.T) {
	Convey("Test Match = const.", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodConst,
			Match:         "how old are you?",
			ReplaceString: "",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		record := `hello,how old are you? nice to meet you`
		log := processortest.Log()
		log.Contents.Add("content", record)
		logs := []*models.Log{}
		logs = append(logs, log)
		logs = processortest.Apply(processor, logs...)
		So(logs[0].Contents.Len(), ShouldEqual, 1)
		So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `hello, nice to meet you`)
	})
}

func TestProcessorUnquoteReplaceWork(t *testing.T) {
	Convey("Test Match = unquote.", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey: "content",
			Method:    MethodUnquote,
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test unquote1", func() {
			record := "{\\x22UNAME\\x22:\\x22\\x22,\\x22GID\\x22:\\x22\\x22,\\x22PAID\\x22:\\x22\\x22,\\x22UUID\\x22:\\x22\\x22,\\x22STARTTIME\\x22:\\x22\\x22,\\x22ENDTIME\\x22:\\x22\\x22,\\x22UID\\x22:\\x2212345678\\x22,\\x22page_num\\x22:1,\\x22page_size\\x22:10}"
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `{"UNAME":"","GID":"","PAID":"","UUID":"","STARTTIME":"","ENDTIME":"","UID":"12345678","page_num":1,"page_size":10}`)
		})

		Convey("Test unquote2", func() {
			record := "aaa\"\\u554a"
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `aaa"啊`)
		})

		Convey("Test unquote3", func() {
			record := "\"message\""
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `message`)
		})
	})
}

func TestProcessorRegexChinessCharacters(t *testing.T) {
	Convey("Test Chinese Match.", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodRegex,
			Match:         "\uff08[^）]*\uff09",
			ReplaceString: "",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		Convey("Test regex", func() {
			record := `替换前（需要被替换的字符）12345`
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `替换前12345`)
		})

		processor = &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodConst,
			Match:         "（需要被替换的字符）",
			ReplaceString: "",
		}
		err = processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)
		Convey("Test const", func() {
			record := `替换前（需要被替换的字符）12345`
			log := processortest.Log()
			log.Contents.Add("content", record)
			logs := []*models.Log{}
			logs = append(logs, log)
			logs = processortest.Apply(processor, logs...)
			So(logs[0].Contents.Len(), ShouldEqual, 1)
			So(pipeline.GetStringValue(logs[0].Contents.Get(`content`)), ShouldEqual, `替换前12345`)
		})
	})
}

func TestProcessorRegexDestKey(t *testing.T) {
	Convey("Test Dest key.", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "ip",
			Method:        MethodRegex,
			Match:         "(\\d.*\\.)\\d+",
			ReplaceString: "$1*/24",
			DestKey:       "ip_sebnet",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		ipRecord := `10.10.239.16`
		log := processortest.Log()
		log.Contents.Add("ip", ipRecord)
		logs := []*models.Log{}
		logs = append(logs, log)
		logs = processortest.Apply(processor, logs...)
		So(logs[0].Contents.Len(), ShouldEqual, 2)
		So(pipeline.GetStringValue(logs[0].Contents.Get(`ip`)), ShouldEqual, `10.10.239.16`)
		So(pipeline.GetStringValue(logs[0].Contents.Get(`ip_sebnet`)), ShouldEqual, `10.10.239.*/24`)
	})
}

func benchmarkReplace(b *testing.B, s *ProcessorStringReplace, replaceCount int, doubleDashCount int, totalLength int) {
	doubleDashV := "\\\\_"
	replaceV := "b_"
	value := ""
	for countIdx := 0; countIdx < replaceCount; countIdx++ {
		value += replaceV
	}
	for countIdx := 0; countIdx < doubleDashCount; countIdx++ {
		value += doubleDashV
	}
	for countIdx := replaceCount*len(replaceV) + doubleDashCount*len(doubleDashV); countIdx < totalLength; countIdx++ {
		value += "a"
	}

	b.ResetTimer()
	for loop := 0; loop < b.N; loop++ {
		processortest.Apply(s, processortest.Log(s.SourceKey, value))
	}
}

// go test -bench=. -cpu=1 -benchtime=10s
// Regex/Const/Unquote: method types
// 10: replace char length.
// 0: double dash char length.
// 100: content length.
// 209143	      5091 ns/op	    4688 B/op	      58 allocs/op
func BenchmarkSplit_Regex_10_0_100(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodRegex,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 10, 0, 100)
}

// 6149728	       201.5 ns/op	      96 B/op	       1 allocs/op
func BenchmarkSplit_Const_10_0_100(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodConst,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 10, 0, 100)
}

// 1321136         772.7 ns/op         408 B/op         5 allocs/op
func BenchmarkSplit_Unquote_0_10_100(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey: "content",
		Method:    MethodUnquote,
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 0, 10, 100)
}

// 26280	     46231 ns/op	   43648 B/op	     509 allocs/op
func BenchmarkSplit_Regex_100_0_1000(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodRegex,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 100, 0, 1000)
}

// 803905	      1482 ns/op	    1024 B/op	       1 allocs/op
func BenchmarkSplit_Const_100_0_1000(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodConst,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 100, 0, 1000)
}

// 181201           5798 ns/op       3624 B/op          5 allocs/op
func BenchmarkSplit_Unquote_0_100_1000(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey: "content",
		Method:    MethodUnquote,
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 0, 100, 1000)
}

// 129014	      8364 ns/op	    6232 B/op	      14 allocs/op
func BenchmarkSplit_Regex_1_0_512(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodRegex,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 1, 0, 512)
}

// 5886925	       233.8 ns/op	     552 B/op	       3 allocs/op
func BenchmarkSplit_Const_1_0_512(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey:     "content",
		Method:        MethodConst,
		Match:         "b",
		ReplaceString: "",
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 1, 0, 512)
}

// 283285           3819 ns/op        2024 B/op          5 allocs/op
func BenchmarkSplit_Unquote_0_1_512(b *testing.B) {
	s := &ProcessorStringReplace{
		SourceKey: "content",
		Method:    MethodUnquote,
	}
	ctx := &pm.ContextImp{}
	ctx.InitContext("test", "test", "test")
	_ = s.Init(ctx)

	benchmarkReplace(b, s, 0, 1, 512)
}

func TestZeroWidthRegexWarning(t *testing.T) {
	Convey("Init should warn about zero-width regex (matches empty string)", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodRegex,
			Match:         ".*", // matches empty string
			ReplaceString: "x",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil) // Should not error, just warn

		// Should still work despite zero-width pattern
		record := "test"
		log := processortest.Log()
		log.Contents.Add("content", record)
		logs := []*models.Log{log}
		out := processortest.Apply(processor, logs...)
		So(len(out), ShouldEqual, 1)
	})
}

func TestRegexTimeoutProtection(t *testing.T) {
	Convey("Regex replacement should be protected by timeout", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:      "content",
			Method:         MethodRegex,
			Match:          "(a+)+b", // catastrophic backtracking pattern
			ReplaceString:  "X",
			RegexTimeoutMs: 50, // very short timeout
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)

		// Input that will trigger catastrophic backtracking
		record := strings.Repeat("a", 10000) + "c" // many 'a's but no 'b'
		log := processortest.Log()
		log.Contents.Add("content", record)

		start := time.Now()
		logs := []*models.Log{log}
		out := processortest.Apply(processor, logs...)
		elapsed := time.Since(start)

		// Should complete quickly due to timeout protection
		So(elapsed.Milliseconds(), ShouldBeLessThan, 500)
		// Original value should be kept when timeout occurs
		So(pipeline.GetStringValue(out[0].Contents.Get("content")), ShouldEqual, record)
	})
}

func TestRegexTimeoutDefault(t *testing.T) {
	Convey("RegexTimeoutMs should default to 100ms when not set", t, func() {
		processor := &ProcessorStringReplace{
			SourceKey:     "content",
			Method:        MethodRegex,
			Match:         "test",
			ReplaceString: "replaced",
		}
		err := processor.Init(mock.NewEmptyContext("p", "l", "c"))
		So(err, ShouldBeNil)
		So(processor.RegexTimeoutMs, ShouldEqual, 100)
	})
}

func TestProcessorStringReplace_ProcessInPlace(t *testing.T) {
	processor := &ProcessorStringReplace{SourceKey: "k", Method: MethodConst, Match: "foo", ReplaceString: "bar"}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("k", "foobar")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	assert.Equal(t, "barbar", log.GetIndices().Get("k"))
}

func TestProcessorStringReplace_ProcessToDestKey(t *testing.T) {
	processor := &ProcessorStringReplace{SourceKey: "k", DestKey: "d", Method: MethodConst, Match: "foo", ReplaceString: "bar"}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("k", "foobar")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	assert.Equal(t, "foobar", log.GetIndices().Get("k"), "source is preserved when DestKey is set")
	assert.Equal(t, "barbar", log.GetIndices().Get("d"))
}

func TestProcessorStringReplace_ProcessPassesThroughMetric(t *testing.T) {
	processor := &ProcessorStringReplace{SourceKey: "k", Method: MethodConst, Match: "foo", ReplaceString: "bar"}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))

	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{metric}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)
	require.Len(t, results[0].Events, 1)
	_, ok := results[0].Events[0].(*models.Metric)
	assert.True(t, ok, "metric event must pass through unchanged")
}

func TestProcessorStringReplaceOwnedBody(t *testing.T) {
	for _, test := range []struct {
		name, method, match, replacement, dest, body, want string
	}{
		{name: "const match", method: MethodConst, match: "world", replacement: "planet", body: "hello world", want: "hello planet"},
		{name: "const miss", method: MethodConst, match: "world", body: "hello", want: "hello"},
		{name: "explicit in place", method: MethodConst, match: "world", replacement: "planet", dest: models.BodyKey, body: "hello world", want: "hello planet"},
		{name: "empty body", method: MethodConst, match: "world"},
		{name: "regex lookbehind and replacement captures", method: MethodRegex, match: `(?<=hello )(\w+)`, replacement: "$1-$1", body: "hello world", want: "hello world-world"},
		{name: "regex miss preserves invalid UTF-8", method: MethodRegex, match: `\d+`, body: "hello\xff", want: "hello\xff"},
		{name: "unquote plain text", method: MethodUnquote, body: "你好\rworld", want: "你好\rworld"},
		{name: "unquote quoted text", method: MethodUnquote, body: "\"hello\"", want: "hello"},
		{name: "unquote literal quote", method: MethodUnquote, body: "hello\"world", want: "hello\"world"},
		{name: "unquote escaped newline", method: MethodUnquote, body: "hello\\nworld", want: "hello\nworld"},
		{name: "unquote invalid UTF-8", method: MethodUnquote, body: "hello\xffworld", want: "hello\ufffdworld"},
		{name: "unquote invalid literal newline", method: MethodUnquote, body: "hello\nworld", want: "hello\nworld"},
	} {
		t.Run(test.name, func(t *testing.T) {
			processor := &ProcessorStringReplace{
				SourceKey: models.BodyKey, DestKey: test.dest,
				Method: test.method, Match: test.match, ReplaceString: test.replacement,
			}
			require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			log := models.NewLogWithOrderedContents(2)
			models.SetOwnedLogBody(log, []byte(test.body))
			log.Contents.Add("other", "kept")
			require.True(t, log.Contents.Contains(models.BodyKey))

			processor.processLogEvent(log)

			require.Equal(t, test.want, log.Contents.Get(models.BodyKey))
			var keys []string
			for key := range models.LogContentEntries(log.Contents) {
				keys = append(keys, key)
			}
			require.Equal(t, []string{models.BodyKey, "other"}, keys)
		})
	}
}

func TestProcessorStringReplaceCopiesBodyWhenItCanStillBeMutated(t *testing.T) {
	for _, test := range []struct {
		name, dest string
		readBody   func(*models.Log) []byte
	}{
		{name: "another destination", dest: "result"},
		{name: "body already read", readBody: (*models.Log).GetBody},
		{name: "body exposed via map", readBody: func(log *models.Log) []byte {
			return log.Contents.Iterator()[models.BodyKey].([]byte)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			processor := &ProcessorStringReplace{
				SourceKey: models.BodyKey, DestKey: test.dest,
				Method: MethodConst, Match: "not present",
			}
			require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			log := models.NewLogWithOrderedContents(2)
			body := []byte("source")
			models.SetOwnedLogBody(log, body)
			if test.readBody != nil {
				body = test.readBody(log)
			}

			processor.processLogEvent(log)

			body[0] = 'X'
			if test.dest != "" {
				require.Equal(t, []byte("Xource"), log.Contents.Get(models.BodyKey))
				require.Equal(t, "source", log.Contents.Get(test.dest))
			} else {
				require.Equal(t, "source", log.Contents.Get(models.BodyKey))
			}
		})
	}
}

func TestProcessorStringReplaceLeavesMissingBodyAbsent(t *testing.T) {
	for _, dest := range []string{models.BodyKey, "result"} {
		t.Run(dest, func(t *testing.T) {
			processor := &ProcessorStringReplace{
				SourceKey: models.BodyKey, DestKey: dest,
				Method: MethodConst, Match: "source", ReplaceString: "replacement",
			}
			require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			log := models.NewLogWithOrderedContents(2)
			log.Contents.Add("existing", "kept")

			processor.processLogEvent(log)

			require.False(t, log.Contents.Contains(dest))
			require.Equal(t, 1, log.Contents.Len())
		})
	}
}

func BenchmarkProcessorStringReplaceOwnedBody(b *testing.B) {
	for _, test := range []struct {
		name, method, match, replacement string
	}{
		{name: "const hit", method: MethodConst, match: "plain", replacement: "changed"},
		{name: "const miss", method: MethodConst, match: "not present"},
		{name: "regex hit", method: MethodRegex, match: "(plain) text", replacement: "$1"},
		{name: "unquote plain", method: MethodUnquote},
	} {
		b.Run(test.name, func(b *testing.B) {
			processor := &ProcessorStringReplace{
				SourceKey: models.BodyKey, Method: test.method,
				Match: test.match, ReplaceString: test.replacement,
			}
			require.NoError(b, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			log := models.NewLogWithOrderedContents(1)
			text := strings.Repeat("plain text with no escapes ", 16)

			b.ReportAllocs()
			for b.Loop() {
				models.SetOwnedLogBody(log, []byte(text))
				processor.processLogEvent(log)
			}
		})
	}
}

func TestProcessorStringReplaceCopiesOwnedBodyStoredAfterMapExposure(t *testing.T) {
	processor := &ProcessorStringReplace{SourceKey: models.BodyKey, Method: MethodConst, Match: "not present"}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(1)
	live := log.Contents.Iterator()
	models.SetOwnedLogBody(log, []byte("source"))
	log.Tags.Add(models.BodyKey, "tag")
	borrowed := live[models.BodyKey].([]byte)

	processor.processLogEvent(log)

	borrowed[0] = 'X'
	require.Equal(t, "source", live[models.BodyKey])
	require.Equal(t, "tag", log.Tags.Get(models.BodyKey))
}

func TestProcessorStringReplaceUnquoteDetachesStringFromBodyView(t *testing.T) {
	for _, dest := range []string{models.BodyKey, "result"} {
		t.Run(dest, func(t *testing.T) {
			processor := &ProcessorStringReplace{SourceKey: models.BodyKey, DestKey: dest, Method: MethodUnquote}
			require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
			log := models.NewLogWithOrderedContents(2)
			log.Contents.Add(models.BodyKey, strings.Clone("source"))
			borrowed := log.GetBody()

			processor.processLogEvent(log)

			borrowed[0] = 'X'
			require.Equal(t, "source", log.Contents.Get(dest))
			if dest != models.BodyKey {
				require.Equal(t, "Xource", log.Contents.Get(models.BodyKey))
			}
		})
	}
}

type replaceStringer func() string

func (f replaceStringer) String() string { return f() }

func TestProcessorStringReplaceReadsDestinationAfterFormatting(t *testing.T) {
	processor := &ProcessorStringReplace{
		SourceKey: "source", DestKey: "before", Method: MethodConst, Match: "old", ReplaceString: "new",
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	log := models.NewLogWithOrderedContents(2)
	log.Contents.Add("source", replaceStringer(func() string {
		processor.DestKey = "after"
		return "old"
	}))

	processor.processLogEvent(log)

	require.False(t, log.Contents.Contains("before"))
	require.Equal(t, "new", log.Contents.Get("after"))
}

type replacementLookupTrace struct {
	models.LogContents
	calls []string
}

func (c *replacementLookupTrace) Contains(key string) bool {
	c.calls = append(c.calls, "contains "+key)
	return c.LogContents.Contains(key)
}

func (c *replacementLookupTrace) Get(key string) any {
	c.calls = append(c.calls, "get "+key)
	return c.LogContents.Get(key)
}

func TestProcessorStringReplaceCustomContentsLookupAndMetric(t *testing.T) {
	processor := &ProcessorStringReplace{SourceKey: models.BodyKey, Method: MethodConst, Match: "old", ReplaceString: "new"}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	contents := &replacementLookupTrace{LogContents: models.NewLogContents()}
	log := &models.Log{Contents: contents}

	processor.processLogEvent(log)
	require.Equal(t, []string{"contains content"}, contents.calls)
	require.Zero(t, processor.logPairMetric.Collect().Value)

	contents.calls = nil
	contents.LogContents.Add(models.BodyKey, []byte("old"))
	processor.processLogEvent(log)
	require.Equal(t, []string{"contains content", "get content"}, contents.calls)
	require.Equal(t, "new", contents.LogContents.Get(models.BodyKey))
	require.Equal(t, float64(1), processor.logPairMetric.Collect().Value)
}
