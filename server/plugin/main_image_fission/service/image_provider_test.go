package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestImageClientWaitsForSlowGenerationHeaders(t *testing.T) {
	if testing.Short() {
		t.Skip("16-second regression for production's 15-second header cutoff")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("当前沙箱禁止本地端口监听: %v", err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(16 * time.Second):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	server.Listener = listener
	server.Start()
	defer server.Close()
	client := newImageEditClient(20 * time.Second)
	defer client.CloseIdleConnections()
	transport := client.Transport.(*http.Transport)
	// Test-only loopback dial; production retains the restricted-address guard.
	transport.DialContext = (&net.Dialer{}).DialContext
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("generation must survive >15 seconds without headers: %v", err)
	}
	defer response.Body.Close()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", response.StatusCode)
	}
}

func TestValidateImageEditModelRejectsPrivateProviderAddress(t *testing.T) {
	value := mmModel.Model{
		Name:      "gpt-image-2.5-sunburst",
		ModelType: mmModel.DefaultKeyImage,
		Provider: mmModel.ModelProvider{
			Type:    "custom",
			BaseUrl: "http://127.0.0.1:8080/v1",
			ApiKey:  "test-secret-key",
		},
	}
	if err := validateImageEditModel(value); err == nil {
		t.Fatal("expected private provider address rejection")
	}
}

func pngHeaderOnly(width, height uint32) []byte {
	var output bytes.Buffer
	output.Write([]byte("\x89PNG\r\n\x1a\n"))
	data := make([]byte, 13)
	binary.BigEndian.PutUint32(data[0:4], width)
	binary.BigEndian.PutUint32(data[4:8], height)
	data[8], data[9], data[10], data[11], data[12] = 8, 6, 0, 0, 0
	binary.Write(&output, binary.BigEndian, uint32(len(data)))
	output.WriteString("IHDR")
	output.Write(data)
	checksum := crc32.ChecksumIEEE(append([]byte("IHDR"), data...))
	binary.Write(&output, binary.BigEndian, checksum)
	return output.Bytes()
}

func TestValidateImageBytesRejectsDeclaredMIMEMismatchAndCorruptPayload(t *testing.T) {
	if err := validateImageBytes(tinyPNG(), "image/jpeg"); err == nil {
		t.Fatal("expected declared MIME mismatch rejection")
	}
	if err := validateImageBytes(append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...), "image/png"); err == nil {
		t.Fatal("expected corrupt PNG rejection")
	}
}

func TestValidateImageBytesRejectsPixelBomb(t *testing.T) {
	if err := validateImageBytes(pngHeaderOnly(6000, 5000), "image/png"); err == nil {
		t.Fatal("expected 30MP image rejection")
	}
}

func TestDecodeImageEditResponseRejectsPixelBomb(t *testing.T) {
	payload := []byte(fmt.Sprintf(`{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(pngHeaderOnly(6000, 5000))))
	if _, _, err := decodeImageEditResponse(200, payload); err == nil {
		t.Fatal("expected generated pixel bomb rejection")
	}
}

func TestDecodeImageEditResponseRejectsRemoteURL(t *testing.T) {
	if _, _, err := decodeImageEditResponse(200, []byte(`{"data":[{"url":"https://example.com/result.png"}]}`)); err == nil {
		t.Fatal("expected remote URL rejection")
	}
}

func TestDecodeImageEditResponseAcceptsBase64PNG(t *testing.T) {
	pngData, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte(fmt.Sprintf(`{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(pngData)))
	result, mimeType, err := decodeImageEditResponse(200, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 || mimeType != "image/png" {
		t.Fatalf("unexpected image: size=%d mime=%s", len(result), mimeType)
	}
}
