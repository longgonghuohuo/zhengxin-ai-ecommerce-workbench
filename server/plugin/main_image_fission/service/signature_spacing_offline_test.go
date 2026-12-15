package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Optional visual regression with private originals kept outside Git; no API calls.
func TestSignatureSpacingOffline(t *testing.T) {
	dir := os.Getenv("MIF_SPACING_FIXTURE_DIR")
	if dir == "" {
		t.Skip("local fixtures only")
	}
	out := os.Getenv("MIF_SPACING_OUTPUT_DIR")
	if out == "" {
		t.Fatal("output directory required")
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	layers, err := prepareLockedLayers(read("portrait.png"), "image/png", read("signature.png"), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	var review layoutReview
	if err := json.Unmarshal(read("layout-review.json"), &review); err != nil {
		t.Fatal(err)
	}
	yes := true
	for _, side := range []string{"right", "left"} {
		x := 315
		if side == "left" {
			x = 15
		}
		template := &referenceLayout{Confidence: .99, HasPortrait: &yes, HasIdentity: &yes,
			Portrait: &layoutElement{Kind: "person", X: 80, Y: 400, W: 310, H: 490},
			Identity: &layoutElement{Kind: "signature", X: x, Y: 390, W: 115, H: 235}}
		result, err := composeReviewedLayout(read("generated-base.png"), "image/png", decideEndorsementLayout(template), review, template, layers, nil)
		if err != nil {
			t.Fatal(err)
		}
		content, err := normalizeMainImageOutput(result.Content, result.MIMEType)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "signature-"+side+".png"), content, 0600); err != nil {
			t.Fatal(err)
		}
		metadata, _ := json.MarshalIndent(result.Metadata, "", "  ")
		if err := os.WriteFile(filepath.Join(out, "signature-"+side+".json"), metadata, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
