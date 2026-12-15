package service

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

// Opt-in acceptance harness. Input files stay outside Git, credentials come
// through stdin only, and no tasks, assets, or billing rows are written.
func TestLiveLockedComposition(t *testing.T) {
	if os.Getenv("MIF_LOCKED_ACCEPTANCE") != "1" {
		t.Skip("explicit local or live acceptance only")
	}
	global.GVA_LOG = zap.NewNop()
	var cfg struct {
		Image     mm.Model `json:"image"`
		Vision    mm.Model `json:"vision"`
		Directory string   `json:"directory"`
		Prompt    string   `json:"prompt"`
		Live      bool     `json:"live"`
	}
	if err := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&cfg); err != nil {
		t.Fatal("invalid acceptance configuration")
	}
	read := func(name string) []byte {
		value, err := os.ReadFile(filepath.Join(cfg.Directory, name))
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	layers, err := prepareLockedLayers(read("portrait.png"), "image/png", read("signature.png"), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	var base []byte
	mime := "image/png"
	if cfg.Live {
		base, mime = read("reference.jpg"), "image/jpeg"
	} else {
		base = read("generated-base.png")
	}
	if cfg.Live {
		ctx, cancel := context.WithTimeout(context.Background(), 9*time.Minute)
		defer cancel()
		inputs := []imageInput{{Content: read("product.png"), MIMEType: "image/png", Role: "product", Filename: "product.png"}, {Content: base, MIMEType: mime, Role: "reference", Filename: "reference.jpg"}}
		base, mime, err = generateImageEdit(ctx, cfg.Image, inputs, referencePreamble(true)+cfg.Prompt, "1024x1024")
		if err != nil {
			t.Fatal(safeError(err))
		}
		if err := os.WriteFile(filepath.Join(cfg.Directory, "generated-base"+extensionForMIME(mime)), base, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var review layoutReview
	if cfg.Live {
		review, err = reviewProductLayout(context.Background(), cfg.Vision, base, mime)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		if err := json.Unmarshal(read("layout-review.json"), &review); err != nil {
			t.Fatal(err)
		}
	}
	rawReview, err := json.MarshalIndent(review, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Directory, "layout-review.json"), rawReview, 0600); err != nil {
		t.Fatal(err)
	}
	placement, err := layers.placeEndorsement(decideEndorsementLayout(nil), review)
	if err != nil {
		t.Fatal(err)
	}
	result, err := layers.compose(base, mime, placement)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Directory, "locked-composed.png"), result, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("composition=%s live=%t final=1536x1536", assetLockVersion, cfg.Live)
}
