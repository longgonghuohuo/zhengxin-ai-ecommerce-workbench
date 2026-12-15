package service

import (
	_ "embed"
	"encoding/json"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"go.uber.org/zap"
)

//go:embed prompt_dict_seed.json
var promptDictSeedJSON []byte

type seedWord struct {
	Text    string `json:"text"`
	LangZh  string `json:"langZh"`
	SubType string `json:"subType"`
	Dir     string `json:"dir"`
	Desc    string `json:"desc"`
}

// SeedPromptDictIfEmpty 若词典为空，导入内置词库（移植自 OpenPromptStudio 的词典数据）。
// 幂等：仅在表中没有任何词条时执行一次。
func (s *PromptDictWordService) SeedPromptDictIfEmpty() {
	count, err := s.Count()
	if err != nil {
		global.GVA_LOG.Warn("提示词词典计数失败，跳过初始化", zap.Error(err))
		return
	}
	if count > 0 {
		return
	}

	var seeds []seedWord
	if err := json.Unmarshal(promptDictSeedJSON, &seeds); err != nil {
		global.GVA_LOG.Error("解析内置提示词词库失败", zap.Error(err))
		return
	}

	words := make([]model.PromptDictWord, 0, len(seeds))
	for _, sw := range seeds {
		if sw.Text == "" {
			continue
		}
		words = append(words, model.PromptDictWord{
			Text:    sw.Text,
			LangZh:  sw.LangZh,
			SubType: normalizeSubType(sw.SubType),
			Dir:     sw.Dir,
			Desc:    sw.Desc,
			Enabled: true,
		})
	}
	if len(words) == 0 {
		return
	}

	// 分批插入，避免单条 SQL 过大
	const batch = 200
	for i := 0; i < len(words); i += batch {
		end := i + batch
		if end > len(words) {
			end = len(words)
		}
		if err := global.GVA_DB.Create(words[i:end]).Error; err != nil {
			global.GVA_LOG.Error("初始化提示词词库失败", zap.Error(err))
			return
		}
	}
	global.GVA_LOG.Info("提示词词库初始化完成", zap.Int("count", len(words)))
}
