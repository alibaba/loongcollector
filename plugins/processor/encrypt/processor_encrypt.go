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
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5" //nolint:gosec
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"unsafe"

	"github.com/alibaba/ilogtail/pkg/logger"
	"github.com/alibaba/ilogtail/pkg/models"
	"github.com/alibaba/ilogtail/pkg/pipeline"
	"github.com/alibaba/ilogtail/pkg/selfmonitor"
)

const (
	pluginType       = "processor_encrypt"
	defaultAlarmType = selfmonitor.ProcessorEncryptAlarm
	encryptErrorText = "ENCRYPT_ERROR"
)

type EncryptionInfo struct {
	// Load parameters from file, it will override the value specified through independent parameters.
	KeyFilePath string

	// Key to encrypt data, if it starts with file://, read key from the specified file.
	Key string
	// Random IV for each log if it is empty, and it will be prepended to ciphertext, all 0 by default.
	IV string
}

func newEncryptionInfo() *EncryptionInfo {
	return &EncryptionInfo{
		IV: strings.Repeat("0", 16*2),
	}
}

type resettableCBC interface {
	cipher.BlockMode
	SetIV([]byte)
}

type encryptionScratch struct {
	ciphertext []byte
	block      cipher.Block
	mode       resettableCBC
}

type ProcessorEncrypt struct {
	SourceKeys             []string
	EncryptionParameters   *EncryptionInfo
	KeepSourceValueIfError bool

	context    pipeline.Context
	sourceKeys []string
	cipher     cipher.Block
	blockSize  int
	key        []byte
	iv         []byte
}

func (p *ProcessorEncrypt) Init(context pipeline.Context) error {
	p.context = context
	if len(p.SourceKeys) == 0 {
		return fmt.Errorf("plugin %v must specify SourceKey", pluginType)
	}
	p.sourceKeys = make([]string, 0, len(p.SourceKeys))
	seen := make(map[string]struct{}, len(p.SourceKeys))
	for _, key := range p.SourceKeys {
		if _, found := seen[key]; !found {
			seen[key] = struct{}{}
			p.sourceKeys = append(p.sourceKeys, key)
		}
	}
	if err := p.parseKey(); err != nil {
		return err
	}
	if err := p.parseIV(); err != nil {
		return err
	}
	return nil
}

func (*ProcessorEncrypt) Description() string {
	return fmt.Sprintf("processor %v is used to encrypt data with AES CBC", pluginType)
}

// Process encrypts configured fields of each log. Other events pass through.
func (p *ProcessorEncrypt) Process(in *models.PipelineGroupEvents, context pipeline.PipelineContext) {
	if p.key == nil {
		pipeline.CollectGroupEvents(context, in)
		return
	}
	var scratch encryptionScratch
	pipeline.ProcessLogEventsOnly(in, context, func(log *models.Log) {
		p.processLogEvent(log, &scratch)
	})
}

func (p *ProcessorEncrypt) processLogEvent(log *models.Log, scratch *encryptionScratch) {
	contents := log.GetIndices()
	for _, key := range p.sourceKeys {
		if !contents.Contains(key) {
			continue
		}
		encoded, err := p.encodeValue(contents.Get(key), scratch)
		if err == nil {
			contents.Add(key, encoded)
		} else {
			logger.Warningf(p.context.GetRuntimeContext(), defaultAlarmType, "encrypt field %v error: %v", key, err)
			if !p.KeepSourceValueIfError {
				contents.Add(key, encryptErrorText)
			}
		}
	}
}

func (p *ProcessorEncrypt) encodeValue(value any, scratch *encryptionScratch) (string, error) {
	if p.blockSize == aes.BlockSize && len(p.iv) == aes.BlockSize {
		switch plaintext := value.(type) {
		case []byte:
			return p.encodeFixedIV(plaintext, "", scratch), nil
		case string:
			return p.encodeFixedIV(nil, plaintext, scratch), nil
		}
	}
	ciphertext, err := p.encrypt(pipeline.GetStringValue(value))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(ciphertext), nil
}

func (p *ProcessorEncrypt) encodeFixedIV(body []byte, text string, scratch *encryptionScratch) string {
	plaintextSize := len(body) + len(text)
	paddingSize := aes.BlockSize - plaintextSize%aes.BlockSize
	ciphertextSize := plaintextSize + paddingSize
	// The ciphertext only lives until hex encoding. Reuse its storage within
	// this group and keep unusually large fields out of the reusable buffer.
	const maxReusableCiphertextSize = 4 << 10
	var ciphertext []byte
	if ciphertextSize <= maxReusableCiphertextSize {
		if cap(scratch.ciphertext) < ciphertextSize {
			scratch.ciphertext = make([]byte, ciphertextSize)
		}
		ciphertext = scratch.ciphertext[:ciphertextSize]
	} else {
		ciphertext = make([]byte, ciphertextSize)
	}
	copy(ciphertext, body)
	copy(ciphertext[len(body):], text)
	for i := plaintextSize; i < len(ciphertext); i++ {
		ciphertext[i] = byte(paddingSize)
	}

	var mode cipher.BlockMode
	if scratch.mode != nil && scratch.block == p.cipher {
		// CBC advances its IV. Reset it for every independent field.
		scratch.mode.SetIV(p.iv)
		mode = scratch.mode
	} else {
		mode = cipher.NewCBCEncrypter(p.cipher, p.iv)
		// The AES implementation can reset in place. Keep using
		// a new mode per field on backends without this method.
		scratch.mode, _ = mode.(resettableCBC)
		scratch.block = p.cipher
	}
	mode.CryptBlocks(ciphertext, ciphertext)
	encoded := make([]byte, hex.EncodedLen(len(ciphertext)))
	hex.Encode(encoded, ciphertext)
	// This private buffer is immutable after it becomes the output string.
	return unsafe.String(unsafe.SliceData(encoded), len(encoded))
}

func (p *ProcessorEncrypt) encrypt(plaintext string) ([]byte, error) {
	paddingData := p.paddingWithPKCS7(plaintext)
	var ciphertext []byte
	iv := p.iv
	if iv != nil {
		ciphertext = make([]byte, len(paddingData))
	} else {
		ciphertext = make([]byte, p.blockSize+len(paddingData))
		iv = ciphertext[:p.blockSize]
		if _, err := io.ReadFull(rand.Reader, iv); err != nil {
			return nil, fmt.Errorf("construct IV error: %v", iv)
		}
	}

	mode := cipher.NewCBCEncrypter(p.cipher, iv)
	if p.iv != nil {
		mode.CryptBlocks(ciphertext, paddingData)
	} else {
		mode.CryptBlocks(ciphertext[p.blockSize:], paddingData)
	}
	return ciphertext, nil
}

func (p *ProcessorEncrypt) paddingWithPKCS7(data string) []byte {
	paddingSize := p.blockSize - len(data)%p.blockSize
	dataBytes := make([]byte, len(data)+paddingSize)
	copy(dataBytes, data)
	copy(dataBytes[len(data):], bytes.Repeat([]byte{byte(paddingSize)}, paddingSize))
	return dataBytes
}

func (p *ProcessorEncrypt) parseKey() error {
	if len(p.EncryptionParameters.Key) == 0 && len(p.EncryptionParameters.KeyFilePath) == 0 {
		return fmt.Errorf("plugin %v must specify Key or KeyFilePath", pluginType)
	}
	var err error
	if len(p.EncryptionParameters.KeyFilePath) > 0 {
		// Key is stored in local file in JSON format, load from file.
		var fileBytes []byte
		if fileBytes, err = os.ReadFile(p.EncryptionParameters.KeyFilePath); err == nil {
			err = json.Unmarshal(fileBytes, p.EncryptionParameters)
		}
		if err != nil {
			return fmt.Errorf("plugin %v loads key file %v error: %v",
				pluginType, p.EncryptionParameters.KeyFilePath, err)
		}

		logger.Infof(p.context.GetRuntimeContext(), "read key from file %v, hash: %v", p.EncryptionParameters.KeyFilePath,
			hex.EncodeToString(md5.New().Sum([]byte(p.EncryptionParameters.Key)))) //nolint:gosec
	}

	// Decode from hex to bytes.
	if p.key, err = hex.DecodeString(p.EncryptionParameters.Key); err != nil {
		return fmt.Errorf("plugin %v decodes key from hex error: %v, try hex", pluginType, err)
	}
	if p.cipher, err = aes.NewCipher(p.key); err != nil {
		return fmt.Errorf("plugin %s create cipher with key error: %v", pluginType, err)
	}
	p.blockSize = p.cipher.BlockSize()
	return nil
}

func (p *ProcessorEncrypt) parseIV() error {
	if len(p.EncryptionParameters.IV) == 0 {
		return fmt.Errorf("plugin %s must specify IV", pluginType)
		// [DISABLED] Random IV
		// logger.Infof("IV is not specified, use random IV and prepend it to ciphertext")
		// return nil
	}

	var err error
	if p.iv, err = hex.DecodeString(p.EncryptionParameters.IV); err != nil {
		return fmt.Errorf("plugin %v decodes IV %v error: %v", pluginType, p.EncryptionParameters.IV, err)
	}
	if len(p.iv) != p.blockSize {
		return fmt.Errorf("plugin %v finds size mismatch between IV(%v) and BlockSize(%v), must be same",
			pluginType, len(p.iv), p.blockSize)
	}
	return nil
}

func newProcessorEncrypt() *ProcessorEncrypt {
	return &ProcessorEncrypt{
		EncryptionParameters:   newEncryptionInfo(),
		KeepSourceValueIfError: false,
	}
}

func init() {
	pipeline.Processors[pluginType] = func() pipeline.Processor {
		return newProcessorEncrypt()
	}
}
