package service

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestMainImageOutputPreservesWholeSquareAt1024(t *testing.T) {
	// Covers provider-native squares and the internal original-layer canvas.
	for _, size := range []int{800, 1024, 1254, 1536} {
		src := image.NewNRGBA(image.Rect(0, 0, size, size))
		colors := []color.NRGBA{{200, 20, 10, 255}, {20, 180, 10, 255}, {20, 10, 200, 255}, {180, 180, 20, 255}}
		for i, c := range colors {
			x, y := i%2*size/2, i/2*size/2
			draw.Draw(src, image.Rect(x, y, x+size/2, y+size/2), image.NewUniform(c), image.Point{}, draw.Src)
		}
		out, err := normalizeMainImageOutput(encodeLayer(t, src), "image/png")
		if err != nil {
			t.Fatal(err)
		}
		got, err := png.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		if got.Bounds() != image.Rect(0, 0, 1024, 1024) {
			t.Fatalf("input %d: bounds %v", size, got.Bounds())
		}
		for i, c := range colors {
			// Both outer edge and interior retain their original quadrant.
			for _, offset := range []int{1, 100} {
				x, y := offset, offset
				if i%2 == 1 {
					x = 1023 - offset
				}
				if i/2 == 1 {
					y = 1023 - offset
				}
				if color.NRGBAModel.Convert(got.At(x, y)) != c {
					t.Fatalf("input %d: edge/layout changed at %d,%d", size, x, y)
				}
			}
		}
	}
}

func TestMainImageOutputAcceptsJPEGAndRejectsNonSquare(t *testing.T) {
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, image.NewRGBA(image.Rect(0, 0, 1024, 1024)), nil); err != nil {
		t.Fatal(err)
	}
	out, err := normalizeMainImageOutput(raw.Bytes(), "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width != 1024 || cfg.Height != 1024 {
		t.Fatalf("invalid output: %+v %v", cfg, err)
	}
	for _, dims := range []image.Point{{1024, 1536}, {1536, 1024}, {1024, 1025}} {
		if _, err := normalizeMainImageOutput(encodeLayer(t, image.NewRGBA(image.Rect(0, 0, dims.X, dims.Y))), "image/png"); err == nil {
			t.Fatalf("non-square image accepted: %v", dims)
		}
	}
	if _, err := normalizeMainImageOutput([]byte("not an image"), "image/png"); err == nil {
		t.Fatal("invalid image accepted")
	}
}

func TestGeneratedAssetRejectsInvalidOutputBeforeStorage(t *testing.T) {
	// No DB/storage initialization: invalid output must fail before any side effect.
	if _, err := registerGeneratedAsset(encodeLayer(t, image.NewRGBA(image.Rect(0, 0, 800, 1200))), "image/png", 1, 1, 1, 1, 1); err == nil {
		t.Fatal("non-square output reached storage")
	}
}
