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

package encrypt

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/alibaba/ilogtail/plugins/processor/internal/processortest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alibaba/ilogtail/pkg/helper"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
	pluginmanager "github.com/alibaba/ilogtail/pluginmanager"
	"github.com/alibaba/ilogtail/plugins/test/mock"
)

func getRandomBytes(len int) []byte {
	b := make([]byte, len)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return b
}

// nil means default value.
func newProcessor(sourceKeys []string, key []byte, iv []byte, keyFilePath string) *ProcessorEncrypt {
	p := newProcessorEncrypt()
	if sourceKeys != nil {
		p.SourceKeys = sourceKeys
	} else {
		p.SourceKeys = []string{"source", "source2"}
	}
	if len(key) == 0 {
		p.EncryptionParameters.Key = hex.EncodeToString(getRandomBytes(32))
	} else {
		p.EncryptionParameters.Key = string(key)
	}
	if iv != nil {
		p.EncryptionParameters.IV = string(iv)
	}
	p.EncryptionParameters.KeyFilePath = keyFilePath

	ctxImpl := &pluginmanager.ContextImp{}
	ctxImpl.InitContext("test", "test", "test")
	ctxImpl.RegisterMetricRecord(make([]selfmonitor.LabelPair, 0))
	_ = p.Init(ctxImpl)
	return p
}

func testProcess(t *testing.T, p *ProcessorEncrypt) {
	logCount := 3
	testF := func(text string) {
		var inputArray []*models.Log
		for c := 0; c < logCount; c++ {
			lg := processortest.Log()
			lg.Contents.Add("test", "test")
			for _, sourceName := range p.SourceKeys {
				lg.Contents.Add(sourceName, text)
			}
			lg.Contents.Add("test2", "test")
			inputArray = append(inputArray, lg)
		}
		logArray := processortest.Apply(p, inputArray...)
		require.Equal(t, 3, len(logArray))

		for idx := 0; idx < logCount; idx++ {
			ciphertext := pipeline.GetStringValue(logArray[idx].Contents.Get(p.SourceKeys[1]))
			require.Equal(t, 0, len(ciphertext)%(p.blockSize*2))
			iv := p.EncryptionParameters.IV
			if len(iv) == 0 { // IV is generated randomly, read from ciphertext.
				iv = ciphertext[:p.blockSize*2]
				ciphertext = ciphertext[p.blockSize*2:]
			}

			inputFilePath := "/tmp/test_aes_input"
			outputFilePath := "/tmp/test_aes_output"
			ciphertextBytes, err := hex.DecodeString(ciphertext)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(inputFilePath, ciphertextBytes, 0600|0755))
			require.NoError(t, exec.Command("openssl", "enc", "-d", "-aes-256-cbc", "-iv", iv, //nolint:gosec
				"-K", p.EncryptionParameters.Key, "-in", inputFilePath, "-out", outputFilePath).Run())

			plaintext, err := os.ReadFile(outputFilePath)
			require.NoError(t, err)
			require.Equal(t, text, string(plaintext))
		}
	}

	testF("0123456")          // padding
	testF("0123456789012345") // padding all
	testF("")                 // empty
}

func TestDefault(t *testing.T) {
	p := newProcessor(nil, nil, nil, "")
	testProcess(t, p)
}

func TestKeyFile(t *testing.T) {
	fileBytes, err := json.Marshal(struct{ Key string }{hex.EncodeToString(getRandomBytes(32))})
	require.NoError(t, err)
	keyFilePath := "/tmp/test_aes_key.json"
	require.NoError(t, os.WriteFile(keyFilePath, fileBytes, 0600|0755))
	p := newProcessor(nil, []byte("file://"+keyFilePath), nil, keyFilePath)

	testProcess(t, p)
}

// [DISABLED] Random IV
// func TestRandomIV(t *testing.T) {
//	p := newProcessor(nil, nil, []byte(""))
//
//	testProcess(t, p)
// }

func benchmarkEncrypt(b *testing.B, p *ProcessorEncrypt, valueLen int) {
	valueBytes := make([]byte, valueLen)
	_, err := io.ReadFull(rand.Reader, valueBytes)
	require.NoError(b, err)
	value := string(valueBytes)

	b.ResetTimer()
	for loop := 0; loop < b.N; loop++ {
		processortest.Apply(p, processortest.Log(p.SourceKeys[0], value))
	}
}

func BenchmarkConstantIV(b *testing.B) {
	p := newProcessor([]string{"source"}, nil, nil, "")

	benchmarkEncrypt(b, p, 255)
}

// [DISABLED] Random IV
// func BenchmarkRandomIV(b *testing.B) {
//	p := newProcessor([]string{"source"}, nil, []byte(""))
//
//	benchmarkEncrypt(b, p, 255)
// }

func newEncrypt(t testing.TB, sourceKeys ...string) *ProcessorEncrypt {
	processor := &ProcessorEncrypt{
		SourceKeys: sourceKeys,
		EncryptionParameters: &EncryptionInfo{
			Key: "00112233445566778899aabbccddeeff",
			IV:  strings.Repeat("0", 32),
		},
	}
	require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
	return processor
}

func TestProcessorEncrypt_ProcessEncryptsSourceKey(t *testing.T) {
	processor := newEncrypt(t, "secret")

	log := models.NewLog("", nil, "", "", "", models.NewTags(), 0)
	log.GetIndices().Add("secret", "plaintext")
	log.GetIndices().Add("plain", "kept")

	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{log}}, context)

	encrypted, _ := log.GetIndices().Get("secret").(string)
	assert.NotEqual(t, "plaintext", encrypted, "source value must be encrypted")
	assert.NotEqual(t, encryptErrorText, encrypted, "encryption must succeed")
	_, err := hex.DecodeString(encrypted)
	assert.NoError(t, err, "ciphertext must be hex-encoded")
	assert.Equal(t, "kept", log.GetIndices().Get("plain"), "non-source keys are untouched")
}

func TestProcessorEncrypt_ProcessPassesThroughMetric(t *testing.T) {
	processor := newEncrypt(t, "secret")

	metric := models.NewSingleValueMetric("m", models.MetricTypeGauge, models.NewTags(), 0, 1.0)
	context := helper.NewObservePipelineContext(10)
	processor.Process(&models.PipelineGroupEvents{Events: []models.PipelineEvent{metric}}, context)

	results := context.Collector().ToArray()
	require.Len(t, results, 1)
	require.Len(t, results[0].Events, 1)
	_, ok := results[0].Events[0].(*models.Metric)
	assert.True(t, ok, "metric event must pass through unchanged")
}

func TestProcessorEncryptFixedIVVectors(t *testing.T) {
	processor := newEncrypt(t, models.BodyKey)

	for _, test := range []struct {
		name  string
		input any
		want  string
	}{
		{"string", "hello world", "c1727c593f54b2747b5ef73976b6999c"},
		{"bytes", []byte("hello world"), "c1727c593f54b2747b5ef73976b6999c"},
		{"empty string", "", "00657ea140655a44782747705d422fad"},
		{"empty byte slice", []byte{}, "00657ea140655a44782747705d422fad"},
		{"nil byte slice", []byte(nil), "00657ea140655a44782747705d422fad"},
		{"aligned block", "0123456789abcdef", "aebdd39b144089d5e31cacd35b7a113a3461d3366532dec39dba73e01b32b804"},
		{"one beyond block", []byte("0123456789abcdef!"), "aebdd39b144089d5e31cacd35b7a113a65bd39d09917777842172f0d9aa787e6"},
		{"binary", []byte{0, 0xff, 0x7f, 0x80, 0x10}, "f0ea55df6fb7334450b1b9371144f7b8"},
		{"repeat first vector", "hello world", "c1727c593f54b2747b5ef73976b6999c"},
	} {
		t.Run(test.name, func(t *testing.T) {
			log := models.NewLogWithOrderedContents(2)
			log.Contents.Add(models.BodyKey, test.input)
			log.Contents.Add("other", "kept")
			// Retain the original bytes across replacement to check for writes to the source.
			body, isBytes := test.input.([]byte)
			original := slices.Clone(body)
			fields := log.Contents.Iterator()

			var scratch encryptionScratch
			processor.processLogEvent(log, &scratch)

			require.Equal(t, test.want, fields[models.BodyKey])
			require.Equal(t, "kept", fields["other"])
			if isBytes {
				require.Equal(t, original, body)
			}
		})
	}
}

func TestProcessorEncryptProcessesDuplicateSourceKeysOnce(t *testing.T) {
	processor := newEncrypt(t, models.BodyKey, models.BodyKey)
	log := models.NewLogWithOrderedContents(1)
	models.SetOwnedLogBody(log, []byte("hello world"))

	var scratch encryptionScratch
	processor.processLogEvent(log, &scratch)

	require.Equal(t, "c1727c593f54b2747b5ef73976b6999c", log.Contents.Get(models.BodyKey))
	require.Equal(t, []string{models.BodyKey, models.BodyKey}, processor.SourceKeys)
}

func TestProcessorEncryptRandomIVPrefixAndFailure(t *testing.T) {
	originalReader := rand.Reader
	t.Cleanup(func() { rand.Reader = originalReader })

	for _, test := range []struct {
		name   string
		random string
		keep   bool
		want   any
	}{
		{
			name:   "prefixed IV",
			random: "\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f",
			want:   "000102030405060708090a0b0c0d0e0fd47ce1ef6e473cf906f86866f2fc701f",
		},
		{name: "read failure marks field", random: "short", want: encryptErrorText},
		{name: "read failure keeps field", random: "short", keep: true, want: []byte("hello world")},
	} {
		t.Run(test.name, func(t *testing.T) {
			processor := newEncrypt(t, models.BodyKey)
			// Configure the internal random-IV branch directly because Init requires an IV.
			processor.iv = nil
			processor.KeepSourceValueIfError = test.keep
			rand.Reader = strings.NewReader(test.random)
			log := models.NewLogWithOrderedContents(1)
			models.SetOwnedLogBody(log, []byte("hello world"))

			var scratch encryptionScratch
			processor.processLogEvent(log, &scratch)

			require.Equal(t, test.want, log.Contents.Get(models.BodyKey))
		})
	}
}

func BenchmarkProcessorEncryptFixedIV(b *testing.B) {
	for _, asBytes := range []bool{false, true} {
		name := "string"
		if asBytes {
			name = "bytes"
		}
		b.Run(name, func(b *testing.B) {
			processor := newEncrypt(b, models.BodyKey)
			input := strings.Repeat("wire-format text", 16)
			log := models.NewLogWithOrderedContents(1)

			var scratch encryptionScratch
			b.ReportAllocs()
			for b.Loop() {
				if asBytes {
					models.SetOwnedLogBody(log, []byte(input))
				} else {
					log.Contents.Add(models.BodyKey, input)
				}
				processor.processLogEvent(log, &scratch)
			}
		})
	}
}

type encryptContentsTrace struct {
	models.LogContents
	calls  []string
	writes []string
}

func (c *encryptContentsTrace) Contains(key string) bool {
	c.calls = append(c.calls, "contains "+key)
	return c.LogContents.Contains(key)
}

func (c *encryptContentsTrace) Get(key string) any {
	c.calls = append(c.calls, "get "+key)
	return c.LogContents.Get(key)
}

func (c *encryptContentsTrace) Add(key string, value any) {
	c.calls = append(c.calls, "add "+key)
	c.writes = append(c.writes, value.(string))
	c.LogContents.Add(key, value)
}

func TestProcessorEncryptPreservesCustomContentsWriteOrder(t *testing.T) {
	processor := newEncrypt(t, "missing", models.BodyKey, "other", models.BodyKey)
	log := models.NewLogWithOrderedContents(2)
	body := []byte("hello world")
	log.Contents.Add("other", "hello world")
	models.SetOwnedLogBody(log, body)
	traced := &encryptContentsTrace{LogContents: log.Contents}
	log.Contents = traced

	var scratch encryptionScratch
	processor.processLogEvent(log, &scratch)

	require.Equal(t, []string{
		"contains missing",
		"contains content", "get content", "add content",
		"contains other", "get other", "add other",
	}, traced.calls)
	require.Equal(t, []string{
		"c1727c593f54b2747b5ef73976b6999c",
		"c1727c593f54b2747b5ef73976b6999c",
	}, traced.writes)
	require.Equal(t, []byte("hello world"), body)
}

type encryptStringer func() string

func (s encryptStringer) String() string { return s() }

func TestProcessorEncryptUsesIVAfterFormattingCustomValue(t *testing.T) {
	processor := newEncrypt(t, models.BodyKey)
	log := models.NewLogWithOrderedContents(1)
	log.Contents.Add(models.BodyKey, encryptStringer(func() string {
		processor.EncryptionParameters.IV = "000102030405060708090a0b0c0d0e0f"
		require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
		return "hello world"
	}))

	var scratch encryptionScratch
	processor.processLogEvent(log, &scratch)

	require.Equal(t, "d47ce1ef6e473cf906f86866f2fc701f", log.Contents.Get(models.BodyKey))
}

type encryptIVReader func([]byte) (int, error)

func (r encryptIVReader) Read(out []byte) (int, error) { return r(out) }

func TestProcessorEncryptPreservesRandomIVReaderReentry(t *testing.T) {
	processor := newEncrypt(t, models.BodyKey)
	processor.iv = nil
	originalReader := rand.Reader
	t.Cleanup(func() { rand.Reader = originalReader })
	rand.Reader = encryptIVReader(func(out []byte) (int, error) {
		require.NoError(t, processor.Init(mock.NewEmptyContext("p", "l", "c")))
		return copy(out, "\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f"), nil
	})
	log := models.NewLogWithOrderedContents(1)
	models.SetOwnedLogBody(log, []byte("hello world"))

	var scratch encryptionScratch
	processor.processLogEvent(log, &scratch)

	// The legacy write has selected the fixed-IV destination after Read.
	require.Equal(t, "d47ce1ef6e473cf906f86866f2fc701f00000000000000000000000000000000", log.Contents.Get(models.BodyKey))
}

func TestProcessorEncryptReusesScratchWithoutMutatingOutput(t *testing.T) {
	processor := newEncrypt(t, models.BodyKey)
	var scratch encryptionScratch
	first, err := processor.encodeValue([]byte("hello world"), &scratch)
	require.NoError(t, err)
	for _, input := range []string{"0123456789abcdef", "", strings.Repeat("large field:", 512), "short"} {
		want, err := processor.encrypt(input)
		require.NoError(t, err)
		got, err := processor.encodeValue(input, &scratch)
		require.NoError(t, err)
		require.Equal(t, hex.EncodeToString(want), got)
	}
	require.Equal(t, "c1727c593f54b2747b5ef73976b6999c", first)
}
