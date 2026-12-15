package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	notification "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/response"
	"gorm.io/gorm"
)

// 默认去重窗口（秒），与历史写死值保持一致。
const defaultAlertDedupWindowSec = 600

// AlertConfigService 任务失败告警配置（单行表）的读写。
type AlertConfigService struct{}

var (
	alertConfigSvc  *AlertConfigService
	alertConfigOnce sync.Once
)

// GetAlertConfigService 单例。
func GetAlertConfigService() *AlertConfigService {
	alertConfigOnce.Do(func() {
		alertConfigSvc = &AlertConfigService{}
	})
	return alertConfigSvc
}

// GetAlertConfig 取单行配置；不存在时创建一条默认配置并返回。
//
// 默认：Enabled=true、DedupWindowSec=600、ChannelNames/ExcludeTypes 为空。
func (s *AlertConfigService) GetAlertConfig() (*model.AlertConfig, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	var cfg model.AlertConfig
	err := global.GVA_DB.Order("id ASC").First(&cfg).Error
	if err == nil {
		// 旧配置只有渠道名 → 惰性回填渠道ID，让新版选择器能回显已选渠道（一次性自愈）。
		if strings.TrimSpace(cfg.ChannelIDs) == "" && strings.TrimSpace(cfg.ChannelNames) != "" {
			if ids := resolveNamesToIDs(splitCSV(cfg.ChannelNames)); len(ids) > 0 {
				cfg.ChannelIDs = joinUint(ids)
				global.GVA_DB.Model(&cfg).Update("channel_ids", cfg.ChannelIDs)
			}
		}
		return &cfg, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询告警配置失败: %w", err)
	}

	cfg = model.AlertConfig{
		Enabled:        true,
		DedupWindowSec: defaultAlertDedupWindowSec,
	}
	if err := global.GVA_DB.Create(&cfg).Error; err != nil {
		return nil, fmt.Errorf("初始化告警配置失败: %w", err)
	}
	return &cfg, nil
}

// UpdateAlertConfig 更新单行配置（先确保行存在再更新）。
func (s *AlertConfigService) UpdateAlertConfig(req request.UpdateAlertConfigRequest) (*model.AlertConfig, error) {
	cfg, err := s.GetAlertConfig()
	if err != nil {
		return nil, err
	}

	dedup := req.DedupWindowSec
	if dedup <= 0 {
		dedup = defaultAlertDedupWindowSec
	}

	updates := map[string]interface{}{
		"enabled":          req.Enabled,
		"dedup_window_sec": dedup,
		"channel_names":    strings.TrimSpace(req.ChannelNames), // 前端已改用 channelIds，此处随之清空旧名单
		"channel_ids":      strings.TrimSpace(req.ChannelIDs),
		"exclude_types":    strings.TrimSpace(req.ExcludeTypes),
	}
	if err := global.GVA_DB.Model(cfg).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新告警配置失败: %w", err)
	}
	return s.GetAlertConfig()
}

// ListNotificationChannels 复用 notification 渠道列表，仅暴露 name/type/enabled 供前端多选。
func (s *AlertConfigService) ListNotificationChannels() ([]response.NotificationChannelItem, error) {
	channels, err := notification.GetNotificationService().ListChannels()
	if err != nil {
		return nil, err
	}
	items := make([]response.NotificationChannelItem, 0, len(channels))
	for _, ch := range channels {
		items = append(items, response.NotificationChannelItem{
			Name:    ch.Name,
			Type:    ch.Type,
			Enabled: ch.Enabled,
		})
	}
	return items, nil
}

// resolvedAlertConfig 给 run_observer 用的解析后配置（已把逗号分隔字段拆好、做好兜底）。
type resolvedAlertConfig struct {
	Enabled        bool
	DedupWindowSec int
	ChannelIDs     []uint          // 定向渠道ID（优先）；空 = 看 ChannelNames
	ChannelNames   []string        // [兼容]旧渠道名兜底；空 = 发所有启用渠道
	ExcludeTypes   map[string]bool // task type 排除集合
}

// loadResolvedAlertConfig 内部读取函数，供 run_observer 用。
//
// 读取失败时保守兜底：Enabled=true、发所有渠道、DedupWindowSec=600，避免漏告警。
func loadResolvedAlertConfig() resolvedAlertConfig {
	fallback := resolvedAlertConfig{
		Enabled:        true,
		DedupWindowSec: defaultAlertDedupWindowSec,
		ChannelNames:   nil,
		ExcludeTypes:   map[string]bool{},
	}

	cfg, err := GetAlertConfigService().GetAlertConfig()
	if err != nil || cfg == nil {
		return fallback
	}

	dedup := cfg.DedupWindowSec
	if dedup <= 0 {
		dedup = defaultAlertDedupWindowSec
	}

	return resolvedAlertConfig{
		Enabled:        cfg.Enabled,
		DedupWindowSec: dedup,
		ChannelIDs:     splitCSVUint(cfg.ChannelIDs),
		ChannelNames:   splitCSV(cfg.ChannelNames),
		ExcludeTypes:   toSet(splitCSV(cfg.ExcludeTypes)),
	}
}

// splitCSVUint 按逗号拆分为渠道ID；跳过空项/非法项。
func splitCSVUint(s string) []uint {
	var out []uint
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if n, err := strconv.ParseUint(p, 10, 64); err == nil && n > 0 {
			out = append(out, uint(n))
		}
	}
	return out
}

// joinUint 渠道ID切片拼成逗号分隔字符串（回填 channel_ids 用）。
func joinUint(ids []uint) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatUint(uint64(id), 10))
	}
	return strings.Join(parts, ",")
}

// resolveNamesToIDs 把旧配置的渠道名精确解析成通知中心的渠道ID（用于一次性回填）。
func resolveNamesToIDs(names []string) []uint {
	if len(names) == 0 {
		return nil
	}
	channels, err := notification.GetNotificationService().ListChannels()
	if err != nil {
		return nil
	}
	want := make(map[string]bool, len(names))
	for _, n := range names {
		want[strings.TrimSpace(n)] = true
	}
	var ids []uint
	for _, ch := range channels {
		if want[ch.Name] {
			ids = append(ids, ch.ID)
		}
	}
	return ids
}

// splitCSV 按逗号拆分，去首尾空白、剔除空项；无有效项返回 nil。
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}
