package service

import (
	"context"
	"encoding/base64"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"strconv"
	"testing"
	"time"
)

// Explicit, paid diagnostic only. Uses a synthetic reference with the production
// prompt/limits/parser, reads model configuration, and never reads user assets or updates tasks.
func TestLiveReferenceAnalysis(t *testing.T) {
	if os.Getenv("MIF_REFERENCE_ACCEPTANCE") != "1" {
		t.Skip("opt-in live reference analysis")
	}
	v := viper.New()
	v.SetConfigFile(os.Getenv("MIF_CONFIG"))
	if err := v.ReadInConfig(); err != nil {
		t.Fatal("read acceptance config failed")
	}
	if err := v.Unmarshal(&global.GVA_CONFIG); err != nil {
		t.Fatal("decode acceptance config failed")
	}
	global.GVA_LOG = zap.NewNop()
	db, err := gorm.Open(postgres.Open(global.GVA_CONFIG.Pgsql.Dsn()+" default_transaction_read_only=on"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("connect read-only acceptance database failed")
	}
	global.GVA_DB = db
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	mid, err := strconv.ParseUint(os.Getenv("MIF_MODEL"), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	vision, err := resolveAnalysisModel(context.Background(), uint(mid))
	if err != nil {
		t.Fatal(err)
	}
	// Probe the candidate on an existing provider before registering production defaults.
	if os.Getenv("MIF_GPT6_CANDIDATE") == "1" {
		vision.Name = "gpt-6-astra"
		yes := true
		vision.Reasoning = &yes
	}
	content := syntheticFissionImage(t, 1)
	pack, err := getRulePack("buv-xiaolvni")
	if err != nil {
		t.Fatal(err)
	}
	tokens := 5000
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cm, err := agent_builder.BuildChatModel(ctx, vision, agentModel.AgentModelConfig{MaxCompletionTokens: &tokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		t.Fatal(sanitizeVisionModelError(err, vision))
	}
	start := time.Now()
	response, err := cm.Generate(ctx, []*schema.Message{schema.SystemMessage(buildAnalysisSystemPrompt(*pack) + referenceLayoutInstructions), {Role: schema.User, MultiContent: []schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: "拆解这张电商主图，只返回约定 JSON。"}, {Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(content)}}}}})
	if err != nil {
		t.Fatal(sanitizeVisionModelError(err, vision))
	}
	if response == nil {
		t.Fatal("empty response")
	}
	if output := os.Getenv("MIF_SYNTHETIC_RESPONSE"); output != "" {
		if err := os.WriteFile(output, []byte(response.Content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	analysis, err := parseAnalysisPayload(response.Content)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReferenceLayout(analysis.Template); err != nil {
		t.Fatal(err)
	}
	t.Logf("model=%s reference=synthetic schema=valid template=valid elapsed=%s", vision.Name, time.Since(start).Round(time.Second))
}
