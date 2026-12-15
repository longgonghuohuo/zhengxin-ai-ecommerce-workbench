package request

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateIntakeMultipartBinding(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range map[string]string{"kind": "excel", "productId": "42", "rawText": "历史实验数据"} {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := writer.CreateFormFile("file", "sample.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("binding-only fixture")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/promoImageExperiment/createIntake", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = req
	var input CreateIntakeRequest
	if err := ctx.ShouldBind(&input); err != nil {
		t.Fatalf("multipart binding failed: %v", err)
	}
	if input.Kind != "excel" || input.ProductID == nil || *input.ProductID != 42 || input.RawText != "历史实验数据" {
		t.Fatalf("unexpected binding: %+v", input)
	}
	uploaded, err := ctx.FormFile("file")
	if err != nil {
		t.Fatal(err)
	}
	if uploaded.Filename != "sample.xlsx" {
		t.Fatalf("filename = %q", uploaded.Filename)
	}
}

func TestCreateIntakeMultipartValidation(t *testing.T) {
	cases := []struct {
		name      string
		fields    map[string]string
		wantError bool
	}{
		{"text_without_product", map[string]string{"kind": "text", "rawText": "历史说明"}, false},
		{"excel_without_product", map[string]string{"kind": "excel"}, false},
		{"missing_kind", map[string]string{"rawText": "说明"}, true},
		{"invalid_kind", map[string]string{"kind": "unsupported"}, true},
		{"zero_product", map[string]string{"kind": "excel", "productId": "0"}, true},
		{"invalid_product", map[string]string{"kind": "excel", "productId": "not-a-number"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			for key, value := range tc.fields {
				if err := writer.WriteField(key, value); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/promoImageExperiment/createIntake", &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = req
			var input CreateIntakeRequest
			err := ctx.ShouldBind(&input)
			if (err != nil) != tc.wantError {
				t.Fatalf("binding error = %v, want error %v", err, tc.wantError)
			}
			if !tc.wantError && (input.Kind != tc.fields["kind"] || input.RawText != tc.fields["rawText"] || input.ProductID != nil) {
				t.Fatalf("unexpected binding: %+v", input)
			}
		})
	}
}

func TestCreateIntakeJSONBinding(t *testing.T) {
	req := httptest.NewRequest("POST", "/promoImageExperiment/createIntake", bytes.NewBufferString(`{"kind":"text","productId":42,"rawText":"历史说明"}`))
	req.Header.Set("Content-Type", "application/json")
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = req
	var input CreateIntakeRequest
	if err := ctx.ShouldBind(&input); err != nil {
		t.Fatal(err)
	}
	if input.Kind != "text" || input.ProductID == nil || *input.ProductID != 42 || input.RawText != "历史说明" {
		t.Fatalf("unexpected JSON binding: %+v", input)
	}
}
