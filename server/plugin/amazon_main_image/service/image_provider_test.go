package service

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"testing"
)

func TestBuildImageEditMultipartIncludesAllImagesAndFixedSize(t *testing.T) {
	inputs := []imageInput{
		{Content: tinyPNG(t), MIMEType: "image/png", Filename: "product.png"},
		{Content: tinyPNG(t), MIMEType: "image/png", Filename: "reference.png"},
	}
	body, contentType, err := buildImageEditMultipart("gpt-image-2", inputs, "生成主图")
	if err != nil {
		t.Fatalf("buildImageEditMultipart() returned %v", err)
	}
	boundary := strings.TrimPrefix(contentType, "multipart/form-data; boundary=")
	reader := multipart.NewReader(bytes.NewReader(body), boundary)

	imageCount := 0
	fields := map[string]string{}
	for {
		part, partErr := reader.NextPart()
		if partErr == io.EOF {
			break
		}
		if partErr != nil {
			t.Fatalf("read multipart part: %v", partErr)
		}
		content, readErr := io.ReadAll(part)
		if readErr != nil {
			t.Fatalf("read part content: %v", readErr)
		}
		if part.FormName() == "image[]" {
			imageCount++
			continue
		}
		fields[part.FormName()] = string(content)
	}

	if imageCount != 2 {
		t.Fatalf("image part count = %d, want 2", imageCount)
	}
	if fields["model"] != "gpt-image-2" || !strings.Contains(fields["prompt"], "生成主图") || !strings.Contains(fields["prompt"], "不得新增") || fields["size"] != "1024x1024" {
		t.Fatalf("multipart fields = %#v", fields)
	}
}

func TestDecodeImageEditResponseRejectsURLOnlyPayload(t *testing.T) {
	_, _, err := decodeImageEditResponse(200, []byte(`{"data":[{"url":"https://example.com/result.png"}]}`))
	if err == nil {
		t.Fatal("decodeImageEditResponse() expected an error for URL-only payload")
	}
}

func TestDecodeImageEditResponseDecodesBase64PNG(t *testing.T) {
	png := tinyPNG(t)
	payload := []byte(fmt.Sprintf(`{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(png)))
	content, mimeType, err := decodeImageEditResponse(200, payload)
	if err != nil {
		t.Fatalf("decodeImageEditResponse() returned %v", err)
	}
	if !bytes.Equal(content, png) || mimeType != "image/png" {
		t.Fatalf("decoded content=%v mime=%q", content, mimeType)
	}
}

func TestRedactModelErrorRemovesExactProviderSecrets(t *testing.T) {
	const apiKey = "opaque-provider-secret-123456"
	err := redactModelError(errors.New("provider echoed "+apiKey), apiKey)
	if err == nil || strings.Contains(err.Error(), apiKey) || !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("redactModelError() = %v", err)
	}
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	content, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	return content
}
