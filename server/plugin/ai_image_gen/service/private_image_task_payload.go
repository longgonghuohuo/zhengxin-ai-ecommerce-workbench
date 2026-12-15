package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
)

const privateAiImageQueuePayloadVersion = 1

type privateAiImageQueuePayload struct {
	Version    int    `json:"v"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

type aiImageGeneratePayload struct {
	AiImageID uint                          `json:"aiImageId"`
	Req       *request.CreateAiImageRequest `json:"req,omitempty"`
	Private   *privateAiImageQueuePayload   `json:"private,omitempty"`
}

func privateAiImageQueueKey() ([32]byte, error) {
	secret := global.GVA_CONFIG.JWT.SigningKey
	if strings.TrimSpace(secret) == "" {
		return [32]byte{}, errors.New("private image queue encryption key is unavailable")
	}
	return sha256.Sum256([]byte("nuwa:ai-image-private-queue:v1\x00" + secret)), nil
}

func privateAiImageQueueAAD(aiImageID uint) []byte {
	return []byte(TypeAiImageGenerate + ":v1:" + strconv.FormatUint(uint64(aiImageID), 10))
}

func newPrivateAiImageGCM() (cipher.AEAD, error) {
	key, err := privateAiImageQueueKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("create private image queue cipher: %w", err)
	}
	return cipher.NewGCM(block)
}

func marshalAiImageGeneratePayload(aiImageID uint, req request.CreateAiImageRequest) ([]byte, error) {
	if !isPrivateImageRequest(&req) {
		publicReq := req
		publicReq.PrivateContent = false
		return json.Marshal(aiImageGeneratePayload{AiImageID: aiImageID, Req: &publicReq})
	}

	plaintext, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal private image request: %w", err)
	}
	gcm, err := newPrivateAiImageGCM()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("create private image queue nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, plaintext, privateAiImageQueueAAD(aiImageID))
	return json.Marshal(aiImageGeneratePayload{
		AiImageID: aiImageID,
		Private: &privateAiImageQueuePayload{
			Version:    privateAiImageQueuePayloadVersion,
			Nonce:      base64.RawURLEncoding.EncodeToString(nonce),
			Ciphertext: base64.RawURLEncoding.EncodeToString(ciphertext),
		},
	})
}

func unmarshalAiImageGeneratePayload(payload []byte) (uint, request.CreateAiImageRequest, error) {
	var envelope aiImageGeneratePayload
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return 0, request.CreateAiImageRequest{}, fmt.Errorf("parse image queue envelope: %w", err)
	}
	if envelope.AiImageID == 0 {
		return 0, request.CreateAiImageRequest{}, errors.New("image queue envelope has no task id")
	}
	if envelope.Private == nil {
		if envelope.Req == nil {
			return 0, request.CreateAiImageRequest{}, errors.New("image queue envelope has no request")
		}
		decoded := *envelope.Req
		decoded.PrivateContent = false
		return envelope.AiImageID, decoded, nil
	}
	if envelope.Req != nil {
		return 0, request.CreateAiImageRequest{}, errors.New("ambiguous image queue envelope")
	}
	if envelope.Private.Version != privateAiImageQueuePayloadVersion {
		return 0, request.CreateAiImageRequest{}, errors.New("unsupported private image queue payload version")
	}

	nonce, err := base64.RawURLEncoding.DecodeString(envelope.Private.Nonce)
	if err != nil {
		return 0, request.CreateAiImageRequest{}, errors.New("invalid private image queue nonce")
	}
	ciphertext, err := base64.RawURLEncoding.DecodeString(envelope.Private.Ciphertext)
	if err != nil {
		return 0, request.CreateAiImageRequest{}, errors.New("invalid private image queue ciphertext")
	}
	gcm, err := newPrivateAiImageGCM()
	if err != nil {
		return 0, request.CreateAiImageRequest{}, err
	}
	if len(nonce) != gcm.NonceSize() {
		return 0, request.CreateAiImageRequest{}, errors.New("invalid private image queue nonce size")
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, privateAiImageQueueAAD(envelope.AiImageID))
	if err != nil {
		return 0, request.CreateAiImageRequest{}, errors.New("private image queue payload authentication failed")
	}
	var decoded request.CreateAiImageRequest
	if err := json.Unmarshal(plaintext, &decoded); err != nil {
		return 0, request.CreateAiImageRequest{}, errors.New("private image queue payload is invalid")
	}
	decoded.PrivateContent = true
	return envelope.AiImageID, decoded, nil
}
