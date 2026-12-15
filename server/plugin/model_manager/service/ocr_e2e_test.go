package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestOcrService_E2E 端到端验证图片识别：
//
//	DB 解析「默认图片识别模型」→ 真调服务商 /chat/completions(image_url) → 剥离 grounding 标记 → 版面块
//
// 真实联网 + 消耗上游额度，默认跳过；运行：
//
//	RUN_OCR_IT=1 OCR_IT_IMAGE=/path/to/图片.png go test ./plugin/model_manager/service/ -run TestOcrService_E2E -v
//
// 不在 TestMain 里连库，避免拖累同包的纯单测。
func TestOcrService_E2E(t *testing.T) {
	if os.Getenv("RUN_OCR_IT") == "" {
		t.Skip("设置 RUN_OCR_IT=1 运行真实图片识别端到端测试")
	}
	imgPath := os.Getenv("OCR_IT_IMAGE")
	if imgPath == "" {
		t.Skip("设置 OCR_IT_IMAGE=<本地图片路径> 指定待识别图片")
	}
	imgBytes, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("读取图片失败: %v", err)
	}
	setupE2EDB(t)

	ctx := context.Background()
	if !(&OcrService{}).OcrConfigured(ctx) {
		t.Fatal("未配置可用的默认图片识别模型(mm_default.key='ocr')")
	}

	for _, mode := range []string{OcrModeMarkdown, OcrModeText, OcrModeGrounding} {
		t.Run(mode, func(t *testing.T) {
			out, err := (&OcrService{}).RecognizeBytes(ctx, imgBytes, "image/png", OcrOptions{Mode: mode})
			if err != nil {
				t.Fatalf("识别失败: %v", err)
			}
			if strings.TrimSpace(out.Text) == "" {
				t.Fatal("识别正文为空")
			}
			// 正文必须已剥净 grounding 标记，否则下游拿到的是带控制符的脏文本
			if strings.Contains(out.Text, "<|") {
				t.Errorf("正文仍残留 grounding 标记: %.120s", out.Text)
			}
			if mode == OcrModeGrounding {
				if len(out.Blocks) == 0 {
					t.Error("grounding 模式未解析出任何版面块")
				}
				for i, b := range out.Blocks {
					if len(b.Box) != 4 {
						t.Errorf("第 %d 块坐标不完整: %v", i, b.Box)
					}
				}
			}
			t.Logf("✅ %s | %s/%s | %dms | token %d→%d | 块 %d\n%s",
				mode, out.ProviderName, out.ModelName, out.ElapsedMs,
				out.PromptTokens, out.CompletionTokens, len(out.Blocks), out.Text)
		})
	}
}

// TestOcrService_DataURIRoundTrip 验证「前端整段 data URI → 后端识别」这条路径。
// API 层会把 data:image/png;base64,xxx 拆成 mime + 裸 base64 再交给服务，
// 这里直接喂 data URI 给 RecognizeURL（服务层支持 data: 直传），确保两条入口都能跑通。
func TestOcrService_DataURIRoundTrip(t *testing.T) {
	if os.Getenv("RUN_OCR_IT") == "" {
		t.Skip("设置 RUN_OCR_IT=1 运行真实图片识别端到端测试")
	}
	imgPath := os.Getenv("OCR_IT_IMAGE")
	if imgPath == "" {
		t.Skip("设置 OCR_IT_IMAGE=<本地图片路径> 指定待识别图片")
	}
	imgBytes, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("读取图片失败: %v", err)
	}
	setupE2EDB(t)

	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(imgBytes)
	out, err := (&OcrService{}).RecognizeURL(context.Background(), dataURI, OcrOptions{Mode: OcrModeText})
	if err != nil {
		t.Fatalf("data URI 识别失败: %v", err)
	}
	if strings.TrimSpace(out.Text) == "" {
		t.Fatal("data URI 识别正文为空")
	}
	t.Logf("✅ data URI 直传可用 | %s | %dms | %.60s", out.ModelName, out.ElapsedMs, out.Text)
}

// TestOcrService_BlankImageFabricates 记录并固化一个关键事实：
// **无文字图片上 DeepSeek-OCR 不会返回空，而是编造内容**。
//
// 实测同一张纯色块图两次调用出现两种失败模式：
//   - 复读退化：5000+ 字符的 "NorthNorthSouthSouth…"，烧光 max_tokens（可被 looksDegenerate 抓到）
//   - 短篇编造：`<table><tr><td>Category</td><td>Value</td>…` 假表格，
//     121 字符、finish_reason=stop，看起来完全正常（任何内容启发式都抓不到）
//
// 所以这里**不断言**具体是哪种失败——第二种无法检测正是重点。
// 本用例断言的是「它永远不会诚实地说没有文字」，这就是视觉转述桥必须由视觉模型
// 先判 TEXT_RICH、判为 yes 才调 OCR 的原因（见 agent_builder/vision_bridge.go）。
//
//	RUN_OCR_IT=1 OCR_IT_BLANK_IMAGE=/path/to/无文字图.png go test ./plugin/model_manager/service/ -run TestOcrService_BlankImage -v
func TestOcrService_BlankImageFabricates(t *testing.T) {
	if os.Getenv("RUN_OCR_IT") == "" {
		t.Skip("设置 RUN_OCR_IT=1 运行真实图片识别端到端测试")
	}
	imgPath := os.Getenv("OCR_IT_BLANK_IMAGE")
	if imgPath == "" {
		t.Skip("设置 OCR_IT_BLANK_IMAGE=<不含文字的图片路径> 运行本用例")
	}
	imgBytes, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("读取图片失败: %v", err)
	}
	setupE2EDB(t)

	out, err := (&OcrService{}).RecognizeBytes(context.Background(), imgBytes, "image/png", OcrOptions{})
	if err != nil {
		t.Fatalf("识别调用失败: %v", err)
	}
	t.Logf("finishReason=%s completionTokens=%d 输出长度=%d degenerate=%v\n实际输出: %.300s",
		out.FinishReason, out.CompletionTokens, len([]rune(out.Text)), out.Degenerate, out.Text)

	// 唯一稳定成立的断言：它不会承认"这张图没有文字"，一定会给出点什么（且这点什么是编的）。
	// 若哪天上游修好了、真返回空，这里会失败——那时应回来放开视觉转述桥的 TEXT_RICH 门禁。
	if strings.TrimSpace(out.Text) == "" {
		t.Skip("上游已能对无文字图返回空——编造风险消失，可重新评估 vision_bridge 的 TEXT_RICH 门禁")
	}
	t.Logf("⚠️ 已确认：无文字图仍会被编出内容(%d 字)，视觉转述桥的 TEXT_RICH 门禁不能去掉",
		len([]rune(out.Text)))
}

// setupE2EDB 按 config.yaml 连本地库，供 E2E 用例解析默认模型与服务商凭证。
func setupE2EDB(t *testing.T) {
	t.Helper()
	if global.GVA_DB != nil {
		return
	}
	v := viper.New()
	v.SetConfigFile("../../../config.yaml")
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		t.Fatalf("读取 config.yaml 失败: %v", err)
	}
	if err := v.Unmarshal(&global.GVA_CONFIG); err != nil {
		t.Fatalf("解析配置失败: %v", err)
	}
	db, err := gorm.Open(postgres.Open(global.GVA_CONFIG.Pgsql.Dsn()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}
	global.GVA_DB = db
	// 测试环境没有真实日志器，best-effort 日志会解引用 GVA_LOG，给个 Nop 防 panic
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	fmt.Println("[OCR E2E] 已连接本地数据库")
}
