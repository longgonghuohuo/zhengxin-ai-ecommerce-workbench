package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime"
	"mime/multipart"
	"strings"
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	canvas.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, canvas); err != nil {
		t.Fatalf("编码测试 PNG 失败: %v", err)
	}
	return buffer.Bytes()
}

func imageModel() mmModel.Model {
	m := mmModel.Model{Name: "gpt-image-2.5-sunburst", ModelType: mmModel.DefaultKeyImage}
	m.Provider.Type = mmModel.ProviderTypeMuskLoveAI.String()
	m.Provider.BaseUrl = "https://example.invalid/v1"
	m.Provider.ApiKey = "sk-test"
	return m
}

func TestValidateImageEditModelRejectsIncomplete(t *testing.T) {
	cases := map[string]func(m *mmModel.Model){
		"名称为空":      func(m *mmModel.Model) { m.Name = "  " },
		"类型不是image": func(m *mmModel.Model) { m.ModelType = "llm" },
		"供应商不支持":    func(m *mmModel.Model) { m.Provider.Type = "ollama" },
		"缺BaseURL":  func(m *mmModel.Model) { m.Provider.BaseUrl = "" },
		"缺ApiKey":   func(m *mmModel.Model) { m.Provider.ApiKey = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := imageModel()
			mutate(&m)
			if err := ValidateImageEditModel(m); err == nil {
				t.Fatalf("期望校验失败，但通过了")
			}
		})
	}
	if err := ValidateImageEditModel(imageModel()); err != nil {
		t.Fatalf("完整模型不应校验失败: %v", err)
	}
}

func TestValidateImageEditModelAcceptsOpenLuxGPTImage25(t *testing.T) {
	m := imageModel()
	m.Name = "gpt-image-2.5-sunburst"
	m.Provider.Type = "google"
	if err := ValidateImageEditModel(m); err != nil {
		t.Fatalf("OpenLux GPT Image 2.5 should be accepted: %v", err)
	}

	m.Name = "gemini-3-pro-image-preview"
	if err := ValidateImageEditModel(m); err == nil {
		t.Fatal("native Google image model should not be accepted as GPT Image 2.5")
	}
}

// 单张输入必须被接受——服装提取只有一张源图。
// 这是本底座与 main_image_replicator 私有实现的关键差异，回归时不能被改回 >=2。
func TestBuildImageEditMultipartAcceptsSingleInput(t *testing.T) {
	inputs := []ImageInput{{Content: pngBytes(t, 8, 8), MIMEType: "image/png", Filename: "source.png"}}
	body, contentType, err := BuildImageEditMultipart("gpt-image-2.5-sunburst", inputs, "提取平铺图", 1024, 1024)
	if err != nil {
		t.Fatalf("单张输入不应报错: %v", err)
	}
	files, fields := parseMultipart(t, body, contentType)
	if len(files) != 1 {
		t.Fatalf("期望 1 个图片字段，实际 %d", len(files))
	}
	if fields["model"] != "gpt-image-2.5-sunburst" || fields["n"] != "1" || fields["size"] != "1024x1024" {
		t.Fatalf("生图参数不正确: %#v", fields)
	}
}

func TestBuildImageEditMultipartKeepsInputOrder(t *testing.T) {
	inputs := []ImageInput{
		{Content: pngBytes(t, 8, 8), MIMEType: "image/png", Filename: "model.png"},
		{Content: pngBytes(t, 8, 8), MIMEType: "image/png", Filename: "garment.png"},
	}
	body, contentType, err := BuildImageEditMultipart("gpt-image-2.5-sunburst", inputs, "换装", 1024, 1024)
	if err != nil {
		t.Fatalf("构造失败: %v", err)
	}
	files, _ := parseMultipart(t, body, contentType)
	if len(files) != 2 || files[0] != "model.png" || files[1] != "garment.png" {
		t.Fatalf("输入顺序被打乱，提示词里的图1/图2会错位: %#v", files)
	}
}

// 文件名只取 basename，防止 ../ 之类的路径片段进入请求。
func TestBuildImageEditMultipartSanitizesFilename(t *testing.T) {
	inputs := []ImageInput{{Content: pngBytes(t, 8, 8), MIMEType: "image/png", Filename: "../../etc/passwd.png"}}
	body, contentType, err := BuildImageEditMultipart("gpt-image-2", inputs, "提取", 1024, 1024)
	if err != nil {
		t.Fatalf("构造失败: %v", err)
	}
	files, _ := parseMultipart(t, body, contentType)
	if files[0] != "passwd.png" {
		t.Fatalf("文件名未被规整为 basename: %s", files[0])
	}
}

func TestBuildImageEditMultipartRejectsBadInput(t *testing.T) {
	good := pngBytes(t, 8, 8)
	cases := []struct {
		name   string
		inputs []ImageInput
		prompt string
		w, h   int
	}{
		{"零张输入", nil, "p", 1024, 1024},
		{"超过上限", make([]ImageInput, MaxImageInputs+1), "p", 1024, 1024},
		{"提示词为空", []ImageInput{{Content: good, MIMEType: "image/png"}}, "   ", 1024, 1024},
		{"内容为空", []ImageInput{{Content: nil, MIMEType: "image/png"}}, "p", 1024, 1024},
		{"类型不支持", []ImageInput{{Content: good, MIMEType: "image/gif"}}, "p", 1024, 1024},
		{"尺寸非16倍数", []ImageInput{{Content: good, MIMEType: "image/png"}}, "p", 1000, 1000},
		{"比例超范围", []ImageInput{{Content: good, MIMEType: "image/png"}}, "p", 3840, 128},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := BuildImageEditMultipart("gpt-image-2", tc.inputs, tc.prompt, tc.w, tc.h); err == nil {
				t.Fatalf("期望报错，但构造成功了")
			}
		})
	}
}

// 模型只返回 url 而没有 b64_json 时必须失败，不能退化成由服务端去下载那个地址。
func TestDecodeImageEditResponseRejectsRemoteURLOnly(t *testing.T) {
	payload := []byte(`{"data":[{"url":"https://attacker.invalid/x.png"}]}`)
	if _, _, err := decodeImageEditResponse(200, payload); err == nil {
		t.Fatalf("仅返回 url 时必须报错")
	} else if !strings.Contains(err.Error(), "b64_json") {
		t.Fatalf("错误信息应指出缺少 b64_json: %v", err)
	}
}

func TestDecodeImageEditResponseSurfacesUpstreamError(t *testing.T) {
	if _, _, err := decodeImageEditResponse(429, []byte("rate limited")); err == nil {
		t.Fatalf("非 2xx 必须报错")
	} else if !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("错误必须带上游状态码与原文，便于定位: %v", err)
	}
}

func TestDecodeImageDimensions(t *testing.T) {
	width, height, err := DecodeImageDimensions(pngBytes(t, 24, 16))
	if err != nil {
		t.Fatalf("解析尺寸失败: %v", err)
	}
	if width != 24 || height != 16 {
		t.Fatalf("尺寸解析错误: %dx%d", width, height)
	}
	if _, _, err := DecodeImageDimensions([]byte("not an image")); err == nil {
		t.Fatalf("非图片内容必须报错")
	}
}

func TestTrimText(t *testing.T) {
	if got := TrimText("  中文很长的内容  ", 3); got != "中文很" {
		t.Fatalf("应按 rune 截断: %q", got)
	}
	if got := TrimText(" abc ", 10); got != "abc" {
		t.Fatalf("应去掉首尾空白: %q", got)
	}
}

func parseMultipart(t *testing.T, body []byte, contentType string) ([]string, map[string]string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatalf("解析 Content-Type 失败: %v", err)
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	form, err := reader.ReadForm(int64(MaxImageBytes))
	if err != nil {
		t.Fatalf("解析 multipart 失败: %v", err)
	}
	files := make([]string, 0)
	for _, header := range form.File["image[]"] {
		files = append(files, header.Filename)
	}
	fields := make(map[string]string, len(form.Value))
	for key, values := range form.Value {
		if len(values) > 0 {
			fields[key] = values[0]
		}
	}
	return files, fields
}
