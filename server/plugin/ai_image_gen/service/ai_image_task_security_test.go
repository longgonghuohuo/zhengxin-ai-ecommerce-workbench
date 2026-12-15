package service

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
)

func TestPrivateAiImageQueuePayloadIsEncryptedAndRoundTrips(t *testing.T) {
	previousKey := global.GVA_CONFIG.JWT.SigningKey
	global.GVA_CONFIG.JWT.SigningKey = "unit-test-private-queue-key"
	t.Cleanup(func() { global.GVA_CONFIG.JWT.SigningKey = previousKey })

	req := request.CreateAiImageRequest{
		Model:          "private-model",
		Action:         "edit",
		Prompt:         "unreleased customer launch plan",
		ImageUrls:      []string{"https://private.invalid/customer-image.png"},
		AspectRatio:    "1:1",
		MaskBase64:     "private-mask-material",
		BizRef:         "privatetask:request:1",
		PrivateContent: true,
	}

	payload, err := marshalAiImageGeneratePayload(42, req)
	if err != nil {
		t.Fatalf("marshal private payload: %v", err)
	}
	for _, secret := range [][]byte{
		[]byte(req.Prompt),
		[]byte(req.ImageUrls[0]),
		[]byte(req.MaskBase64),
	} {
		if bytes.Contains(payload, secret) {
			t.Fatalf("persistent queue payload leaked private bytes %q", secret)
		}
	}

	id, decoded, err := unmarshalAiImageGeneratePayload(payload)
	if err != nil {
		t.Fatalf("unmarshal private payload: %v", err)
	}
	if id != 42 || decoded.Prompt != req.Prompt || decoded.ImageUrls[0] != req.ImageUrls[0] || decoded.MaskBase64 != req.MaskBase64 {
		t.Fatalf("private payload round trip mismatch: id=%d req=%+v", id, decoded)
	}
	if !decoded.PrivateContent {
		t.Fatal("decrypted queue request lost trusted private capability")
	}

	var tampered map[string]any
	if err := json.Unmarshal(payload, &tampered); err != nil {
		t.Fatalf("decode envelope for tamper test: %v", err)
	}
	tampered["aiImageId"] = float64(43)
	tamperedPayload, err := json.Marshal(tampered)
	if err != nil {
		t.Fatalf("encode tampered envelope: %v", err)
	}
	if _, _, err := unmarshalAiImageGeneratePayload(tamperedPayload); err == nil {
		t.Fatal("private payload task-id tampering bypassed authentication")
	}
}

func TestPrivateAiImageQueuePayloadFailsClosedWithoutEncryptionKey(t *testing.T) {
	previousKey := global.GVA_CONFIG.JWT.SigningKey
	global.GVA_CONFIG.JWT.SigningKey = ""
	t.Cleanup(func() { global.GVA_CONFIG.JWT.SigningKey = previousKey })

	_, err := marshalAiImageGeneratePayload(7, request.CreateAiImageRequest{
		Prompt:         "must never fall back to plaintext",
		PrivateContent: true,
	})
	if err == nil {
		t.Fatal("private payload marshaling succeeded without encryption key")
	}
}

func TestPublicAiImageQueuePayloadRemainsBackwardCompatible(t *testing.T) {
	req := request.CreateAiImageRequest{Prompt: "ordinary prompt"}
	payload, err := marshalAiImageGeneratePayload(9, req)
	if err != nil {
		t.Fatalf("marshal public payload: %v", err)
	}
	if !bytes.Contains(payload, []byte(req.Prompt)) {
		t.Fatal("public queue payload unexpectedly changed to opaque form")
	}
	id, decoded, err := unmarshalAiImageGeneratePayload(payload)
	if err != nil {
		t.Fatalf("unmarshal public payload: %v", err)
	}
	if id != 9 || decoded.Prompt != req.Prompt || decoded.PrivateContent {
		t.Fatalf("public payload mismatch: id=%d req=%+v", id, decoded)
	}
}
