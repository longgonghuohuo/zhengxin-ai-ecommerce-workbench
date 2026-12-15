package service

import (
	"bytes"
	"image"
	"io"
	"mime"
	"mime/multipart"
	"strings"
	"testing"
)

func TestSquareCanvasCorrectsLegacyPortraitWithoutChangingContent(t *testing.T) {
	p := "【主体与商品】竖直摆放产品，比例不变【构图与镜头】竖版近景正面视角，2:3，1024×1536，顶部20%为标题【文字叠加】实际文字：清洁更轻松"
	got := squareCanvasPrompt(p)
	composition := extractPromptSection(got, "【构图与镜头】")
	if strings.Contains(composition, "竖版") || strings.Contains(composition, "2:3") || strings.Contains(composition, "1024×1536") {
		t.Fatal("conflicting canvas retained")
	}
	for _, keep := range []string{"竖直摆放产品，比例不变", "顶部20%为标题", "实际文字：清洁更轻松", "1:1", "1024x1024"} {
		if !strings.Contains(got, keep) {
			t.Fatalf("missing %s", keep)
		}
	}
	if squareCanvasPrompt(got) != got {
		t.Fatal("not idempotent")
	}
}

func TestSquareCanvasRequestRejectsPortraitSize(t *testing.T) {
	inputs := []imageInput{{Content: tinyPNG(), MIMEType: "image/png", Role: "product"}, {Content: tinyPNG(), MIMEType: "image/png", Role: "reference"}}
	if _, _, err := buildImageEditMultipart("gpt-image-2", inputs, "prompt", "1024x1536"); err == nil {
		t.Fatal("portrait request allowed")
	}
}

func TestSquareCanvasMultipartCarriesConsistentPromptAndSize(t *testing.T) {
	inputs := []imageInput{{Content: tinyPNG(), MIMEType: "image/png", Role: "product"}, {Content: tinyPNG(), MIMEType: "image/png", Role: "reference"}}
	body, contentType, err := buildImageEditMultipart("gpt-image-2", inputs, "【构图与镜头】竖版近景【文字叠加】清洁更轻松", "1024x1024")
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	fields := map[string]string{}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(part)
		if err != nil {
			t.Fatal(err)
		}
		if part.FileName() == "" {
			fields[part.FormName()] = string(data)
		}
	}
	if fields["size"] != "1024x1024" || strings.Contains(extractPromptSection(fields["prompt"], "【构图与镜头】"), "竖版") || !strings.Contains(fields["prompt"], squareCanvasInstructions) {
		t.Fatalf("inconsistent fields: %v", fields)
	}
}

func TestSquareCanvasRejectsProviderAspectBeforeReview(t *testing.T) {
	if err := validateSquareMainImage(encodeLayer(t, image.NewRGBA(image.Rect(0, 0, 1024, 1536))), "image/png"); err == nil {
		t.Fatal("portrait accepted")
	}
	if err := validateSquareMainImage(tinyPNG(), "image/png"); err != nil {
		t.Fatal(err)
	}
}
