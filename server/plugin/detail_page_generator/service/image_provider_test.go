package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"testing"
)

func TestBuildImageEditMultipartSupportsSingleProductWithoutReference(t *testing.T) {
	if _, _, err := buildImageEditMultipart("gpt-image-1", []imageInput{{Content: []byte("product"), MIMEType: "image/png", Filename: "product.png"}}, "生成服饰套图"); err != nil {
		t.Fatalf("single product image without reference rejected: %v", err)
	}
}

func TestBuildImageEditMultipartIncludesAllImages(t *testing.T) {
	inputs := []imageInput{
		{Content: []byte("product"), MIMEType: "image/png", Filename: "product.png"},
		{Content: []byte("reference"), MIMEType: "image/jpeg", Filename: "reference.jpg"},
	}
	body, contentType, err := buildImageEditMultipart("gpt-image-1", inputs, "生成详情页")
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
	if fields["model"] != "gpt-image-1" ||
		!strings.Contains(fields["prompt"], "生成详情页") ||
		!strings.Contains(fields["prompt"], "不得新增") ||
		!strings.Contains(fields["prompt"], "AI生成") {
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
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52}
	payload := []byte(fmt.Sprintf(`{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(png)))
	content, mimeType, err := decodeImageEditResponse(200, payload)
	if err != nil {
		t.Fatalf("decodeImageEditResponse() returned %v", err)
	}
	if !bytes.Equal(content, png) || mimeType != "image/png" {
		t.Fatalf("decoded content=%v mime=%q", content, mimeType)
	}
}
