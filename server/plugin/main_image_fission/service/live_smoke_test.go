package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Opt-in only: incurs provider charges, uses synthetic images, no database writes.
// Credentials are read from stdin, never written to artifacts or test output.
func TestLiveFissionProviders(t *testing.T) {
	if os.Getenv("MIF_LIVE_SMOKE") != "1" {
		t.Skip("explicit live provider smoke only")
	}
	var cfg struct {
		Analysis  mm.Model `json:"analysis"`
		Image     mm.Model `json:"image"`
		OutputDir string   `json:"outputDir"`
		SkipImage bool     `json:"skipImage"`
		PlansPath string   `json:"plansPath"`
	}
	if err := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&cfg); err != nil {
		t.Fatal("invalid live configuration")
	}
	if err := validateAnalysisModel(cfg.Analysis); err != nil {
		t.Fatal(err)
	}
	global.GVA_LOG = zap.NewNop()
	inputs := make([]imageInput, 0, 4)
	for i, role := range []string{"product", "reference", "spokesperson", "signature"} {
		inputs = append(inputs, imageInput{Content: syntheticFissionImage(t, i), MIMEType: "image/png", Filename: role + ".png", Role: role})
	}
	pack, err := getRulePack("generic")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	start := time.Now()
	var plans []PlanPayload
	layout := decideEndorsementLayout(nil)
	if cfg.PlansPath != "" {
		saved, readErr := os.ReadFile(cfg.PlansPath)
		if readErr != nil {
			t.Fatal(readErr)
		}
		plans, err = parsePlansPayload(string(saved), 3)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		tokens := 5000
		cm, err := agent_builder.BuildChatModel(ctx, cfg.Analysis, agentModel.AgentModelConfig{MaxCompletionTokens: &tokens}, agent_builder.ReasoningModeOff)
		if err != nil {
			t.Fatal(sanitizeVisionModelError(err, cfg.Analysis))
		}
		start = time.Now()
		response, err := cm.Generate(ctx, []*schema.Message{schema.SystemMessage(buildAnalysisSystemPrompt(*pack)), {Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "拆解这张合成测试电商主图，只返回约定 JSON。"},
			{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(inputs[1].Content)}},
		}}})
		if err != nil {
			t.Fatal(sanitizeVisionModelError(err, cfg.Analysis))
		}
		if response == nil {
			t.Fatal("empty analysis response")
		}
		analysis, err := parseAnalysisPayload(response.Content)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("analysis model=%s elapsed=%s", cfg.Analysis.Name, time.Since(start).Round(time.Second))
		layout = decideEndorsementLayout(analysis.Template)
		system, err := buildExpandSystem(*pack, "swap_wording", &layout)
		if err != nil {
			t.Fatal(err)
		}
		user, err := buildPlanUserPrompt(analysis, *pack, "swap_wording", 3, json.RawMessage(`{}`), true)
		if err != nil {
			t.Fatal(err)
		}
		tokens = 8000
		cm, err = agent_builder.BuildChatModel(ctx, cfg.Analysis, agentModel.AgentModelConfig{MaxCompletionTokens: &tokens}, agent_builder.ReasoningModeOff)
		if err != nil {
			t.Fatal(sanitizeVisionModelError(err, cfg.Analysis))
		}
		start = time.Now()
		response, err = cm.Generate(ctx, []*schema.Message{schema.SystemMessage(system), schema.UserMessage(user)})
		if err != nil {
			t.Fatal(sanitizeVisionModelError(err, cfg.Analysis))
		}
		if response == nil {
			t.Fatal("empty plan response")
		}
		plans, err = parsePlansPayload(response.Content, 3)
		if err != nil {
			t.Fatal(err)
		}
	}
	if cfg.OutputDir == "" {
		t.Fatal("output directory required")
	}
	if err := os.MkdirAll(cfg.OutputDir, 0700); err != nil {
		t.Fatal(err)
	}
	rawPlans, err := json.MarshalIndent(plans, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.OutputDir, "raw-plans.json"), rawPlans, 0600); err != nil {
		t.Fatal(err)
	}
	for i := range plans {
		plans[i].ImagePrompt = compileImagePrompt(*pack, plans[i], &layout)
		violations := validatePlan(*pack, plans[i].TextOverlay, plans[i].ImagePrompt)
		if hasBlockingViolation(violations) {
			t.Fatalf("plan %d blocked by validation: %+v", i+1, violations)
		}
	}
	t.Logf("plans model=%s count=%d elapsed=%s", cfg.Analysis.Name, len(plans), time.Since(start).Round(time.Second))
	if cfg.OutputDir == "" {
		t.Fatal("output directory required")
	}
	if err := os.MkdirAll(cfg.OutputDir, 0700); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.MarshalIndent(plans, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.OutputDir, "plans.json"), encoded, 0600); err != nil {
		t.Fatal(err)
	}
	if cfg.SkipImage {
		return
	}
	start = time.Now()
	layers, err := prepareLockedLayers(inputs[2].Content, inputs[2].MIMEType, inputs[3].Content, inputs[3].MIMEType)
	if err != nil {
		t.Fatal(err)
	}
	generated, mime, err := generateImageEdit(ctx, cfg.Image, inputs[:2], referencePreamble(true)+plans[0].ImagePrompt, "1024x1024")
	if err != nil {
		t.Fatal(safeError(err))
	}
	review, err := reviewProductLayout(ctx, cfg.Analysis, generated, mime)
	if err != nil {
		t.Fatal(err)
	}
	placement, err := layers.placeEndorsement(layout, review)
	if err != nil {
		t.Fatal(err)
	}
	generated, err = layers.compose(generated, mime, placement)
	mime = "image/png"
	if err != nil {
		t.Fatal(safeError(err))
	}
	if err := os.WriteFile(filepath.Join(cfg.OutputDir, "generated"+extensionForMIME(mime)), generated, 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range inputs {
		if err := os.WriteFile(filepath.Join(cfg.OutputDir, input.Filename), input.Content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("image model=%s refs=%d bytes=%d mime=%s elapsed=%s", cfg.Image.Name, len(inputs), len(generated), mime, time.Since(start).Round(time.Second))
}

func syntheticFissionImage(t *testing.T, kind int) []byte {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, 512, 512))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{244, 248, 245, 255}), image.Point{}, draw.Src)
	green := image.NewUniform(color.RGBA{65, 130, 95, 255})
	ink := image.NewUniform(color.RGBA{30, 40, 35, 255})
	d := font.Drawer{Dst: canvas, Src: ink, Face: basicfont.Face7x13}
	switch kind {
	case 0, 1:
		draw.Draw(canvas, image.Rect(175, 115, 345, 430), green, image.Point{}, draw.Src)
		draw.Draw(canvas, image.Rect(195, 75, 325, 115), ink, image.Point{}, draw.Src)
		d.Dot = fixed.P(222, 230)
		d.DrawString("DEMO SOAP")
		if kind == 1 {
			d.Dot = fixed.P(140, 40)
			d.DrawString("FRESH HANDS EVERY DAY")
			d.Dot = fixed.P(140, 480)
			d.DrawString("GENTLE DAILY CLEAN")
			draw.Draw(canvas, image.Rect(35, 220, 100, 355), ink, image.Point{}, draw.Src)
		}
	case 2:
		draw.Draw(canvas, image.Rect(215, 85, 295, 175), green, image.Point{}, draw.Src)
		draw.Draw(canvas, image.Rect(175, 180, 335, 370), green, image.Point{}, draw.Src)
		d.Dot = fixed.P(180, 420)
		d.DrawString("SYNTHETIC MASCOT")
	case 3:
		d.Dot = fixed.P(110, 255)
		d.DrawString("DEMO - TEST SIGNATURE")
	}
	var b bytes.Buffer
	if err := png.Encode(&b, canvas); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
