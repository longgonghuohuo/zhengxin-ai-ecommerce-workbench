package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service/channel"
	"go.uber.org/zap"
)

// logContentMaxLen 通知记录正文最大长度，防止超长撑爆字段。
const logContentMaxLen = 2000

// NotificationService 通知中心服务：渠道 CRUD + 多渠道扇出推送 + Redis 去重 + SSRF 防护。
type NotificationService struct{}

// notificationService 是包级单例，供 task_monitor 等外部包通过 GetNotificationService 调用。
var notificationService = &NotificationService{}

// GetNotificationService 返回通知服务单例（供本插件及外部插件单向引用）。
func GetNotificationService() *NotificationService { return notificationService }

// SendInput Send 的入参。
type SendInput struct {
	Title          string // 标题（必填）
	Content        string // 正文
	Level          string // info / warning / error，空则按 info
	DedupKey       string // 去重键（非空才去重）
	DedupWindowSec int    // 去重窗口秒数（<=0 时默认 300）

	// 定向（都为空 = 发给所有 Enabled 渠道）。其他插件可只发某类/某些渠道，避免互相打扰。
	ChannelTypes []string // 仅发这些类型的渠道（feishu/wecom/email）
	ChannelNames []string // 仅发这些名称的渠道（精确匹配）
	ChannelIDs   []uint   // 仅发这些渠道ID（精确定向，优先用于"只推一个指定渠道"的场景）

	// AsCard 富卡片渲染：正文是 markdown 时置 true，支持的渠道(飞书)发交互式卡片。
	AsCard bool
}

// dedupKeyPrefix Redis 去重键前缀。
const dedupKeyPrefix = "notification:dedup:"

// Send 把一条通知扇出到所有 Enabled 渠道。
//
//   - DedupKey 非空时先做 Redis 去重：窗口内已发过则跳过（返回 sent=0, nil）。
//   - 取所有 Enabled 渠道，逐个按 Type 格式化并 POST webhook，每个 URL 发送前做 SSRF 校验。
//   - best-effort：单渠道失败不影响其它渠道，仅记日志；返回成功发送的渠道数。
func (s *NotificationService) Send(in SendInput) (sentCount int, err error) {
	if in.Title == "" {
		return 0, fmt.Errorf("通知标题不能为空")
	}
	level := in.Level
	if level == "" {
		level = model.LevelInfo
	}

	// Redis 去重：SetNX 成功（首次）才继续发送；已存在则跳过，避免告警风暴。
	if in.DedupKey != "" && global.GVA_REDIS != nil {
		window := in.DedupWindowSec
		if window <= 0 {
			window = 300
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		ok, derr := global.GVA_REDIS.SetNX(ctx, dedupKeyPrefix+in.DedupKey, "1", time.Duration(window)*time.Second).Result()
		if derr == nil && !ok {
			// 窗口内已发送过：记一条 skipped 留痕。
			s.writeLog(in, level, nil, 0, 0, model.LogStatusSkipped, "窗口内已发送过，去重跳过")
			return 0, nil
		}
	}

	if global.GVA_DB == nil {
		return 0, fmt.Errorf("数据库未初始化")
	}
	var channels []model.NotificationChannel
	q := global.GVA_DB.Where("enabled = ?", true)
	if len(in.ChannelTypes) > 0 {
		q = q.Where("type IN ?", in.ChannelTypes)
	}
	if len(in.ChannelNames) > 0 {
		q = q.Where("name IN ?", in.ChannelNames)
	}
	if len(in.ChannelIDs) > 0 {
		q = q.Where("id IN ?", in.ChannelIDs)
	}
	if err = q.Find(&channels).Error; err != nil {
		return 0, fmt.Errorf("查询通知渠道失败: %w", err)
	}

	if len(channels) == 0 {
		// 无匹配的启用渠道：记 skipped 留痕。
		s.writeLog(in, level, nil, 0, 0, model.LogStatusSkipped, "无匹配的启用渠道")
		return 0, nil
	}

	msg := channel.Message{Title: in.Title, Content: in.Content, Level: level, AsCard: in.AsCard}
	var (
		tried     []string
		failCount int
		details   []string
	)
	for i := range channels {
		ch := channels[i]
		tried = append(tried, ch.Name)
		if e := s.sendToChannel(ch, msg); e != nil {
			global.GVA_LOG.Warn("[notification] 渠道发送失败",
				zap.Uint("channelId", ch.ID), zap.String("type", ch.Type), zap.Error(e))
			failCount++
			details = append(details, fmt.Sprintf("%s: %s", ch.Name, e.Error()))
			continue
		}
		sentCount++
	}

	status := model.LogStatusFailed
	switch {
	case failCount == 0:
		status = model.LogStatusSent
	case sentCount > 0:
		status = model.LogStatusPartial
	}
	s.writeLog(in, level, tried, sentCount, failCount, status, strings.Join(details, "; "))
	return sentCount, nil
}

// sendToChannel 适配 + 发送单个渠道。
//
//   - webhook 类（feishu/wecom）：先做 SSRF 校验，再 POST。
//   - email 类：走 SMTP（email 插件），不做 SSRF，收件人取 ch.Recipients。
func (s *NotificationService) sendToChannel(ch model.NotificationChannel, msg channel.Message) error {
	adapter := channel.New(ch.Type)
	if adapter == nil {
		return fmt.Errorf("未知渠道类型: %s", ch.Type)
	}
	if ch.Type == model.ChannelTypeEmail {
		// email 渠道：Adapter.Send 的第一个形参承载收件人。
		return adapter.Send(ch.Recipients, "", msg)
	}
	// webhook 渠道：发送前做 SSRF 校验。
	if err := channel.ValidateOutboundURL(ch.WebhookURL); err != nil {
		return err
	}
	return adapter.Send(ch.WebhookURL, ch.Secret, msg)
}

// writeLog best-effort 落一条通知记录；失败仅记日志，不影响主流程。
func (s *NotificationService) writeLog(in SendInput, level string, tried []string, success, fail int, status, detail string) {
	if global.GVA_DB == nil {
		return
	}
	log := model.NotificationLog{
		Title:         in.Title,
		Content:       truncate(in.Content, logContentMaxLen),
		Level:         level,
		DedupKey:      in.DedupKey,
		ChannelsTried: strings.Join(tried, ","),
		SuccessCount:  success,
		FailCount:     fail,
		Status:        status,
		Detail:        truncate(detail, logContentMaxLen),
		CreatedAt:     time.Now(),
	}
	if err := global.GVA_DB.Create(&log).Error; err != nil {
		global.GVA_LOG.Warn("[notification] 写通知记录失败", zap.Error(err))
	}
}

// isSupportedType 校验渠道类型是否受支持。
func isSupportedType(t string) bool {
	switch t {
	case model.ChannelTypeFeishu, model.ChannelTypeWecom, model.ChannelTypeDingtalk, model.ChannelTypeEmail:
		return true
	default:
		return false
	}
}

// truncate 按 rune 截断，避免日志字段超长。
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// TestSend 给单个渠道发一条测试消息。
func (s *NotificationService) TestSend(channelID uint) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	var ch model.NotificationChannel
	if err := global.GVA_DB.First(&ch, channelID).Error; err != nil {
		return fmt.Errorf("渠道不存在: %w", err)
	}
	msg := channel.Message{
		Title:   "通知中心",
		Content: "测试消息 ✅",
		Level:   model.LevelInfo,
	}
	sendErr := s.sendToChannel(ch, msg)

	// 测试发送也留痕。
	in := SendInput{Title: msg.Title, Content: msg.Content, Level: msg.Level}
	if sendErr != nil {
		s.writeLog(in, msg.Level, []string{ch.Name}, 0, 1, model.LogStatusFailed,
			fmt.Sprintf("%s: %s", ch.Name, sendErr.Error()))
		return sendErr
	}
	s.writeLog(in, msg.Level, []string{ch.Name}, 1, 0, model.LogStatusSent, "")
	return nil
}

// ListLogs 分页查询通知记录（created_at 倒序）。
func (s *NotificationService) ListLogs(page, pageSize int) (list []model.NotificationLog, total int64, err error) {
	if global.GVA_DB == nil {
		return nil, 0, fmt.Errorf("数据库未初始化")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	db := global.GVA_DB.Model(&model.NotificationLog{})
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询通知记录总数失败: %w", err)
	}
	offset := (page - 1) * pageSize
	if err = db.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询通知记录失败: %w", err)
	}
	return list, total, nil
}

// ListChannels 返回全部渠道（按 id 倒序）。
func (s *NotificationService) ListChannels() ([]model.NotificationChannel, error) {
	var list []model.NotificationChannel
	if err := global.GVA_DB.Order("id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询渠道列表失败: %w", err)
	}
	return list, nil
}

// CreateChannel 创建渠道。
func (s *NotificationService) CreateChannel(req request.CreateChannelRequest) (*model.NotificationChannel, error) {
	if !isSupportedType(req.Type) {
		return nil, fmt.Errorf("不支持的渠道类型: %s", req.Type)
	}
	if req.Type == model.ChannelTypeEmail {
		if strings.TrimSpace(req.Recipients) == "" {
			return nil, fmt.Errorf("邮箱渠道收件人不能为空")
		}
	} else if strings.TrimSpace(req.WebhookURL) == "" {
		return nil, fmt.Errorf("webhook 渠道地址不能为空")
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	ch := &model.NotificationChannel{
		Name:       req.Name,
		Type:       req.Type,
		WebhookURL: req.WebhookURL,
		Recipients: req.Recipients,
		Secret:     req.Secret,
		Enabled:    enabled,
		Remark:     req.Remark,
	}
	if err := global.GVA_DB.Create(ch).Error; err != nil {
		return nil, fmt.Errorf("创建渠道失败: %w", err)
	}
	return ch, nil
}

// UpdateChannel 更新渠道（仅更新传入的非零字段；enabled 用指针区分未传与 false）。
func (s *NotificationService) UpdateChannel(req request.UpdateChannelRequest) (*model.NotificationChannel, error) {
	var ch model.NotificationChannel
	if err := global.GVA_DB.First(&ch, req.ID).Error; err != nil {
		return nil, fmt.Errorf("渠道不存在: %w", err)
	}
	updates := map[string]any{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Type != "" {
		if !isSupportedType(req.Type) {
			return nil, fmt.Errorf("不支持的渠道类型: %s", req.Type)
		}
		updates["type"] = req.Type
	}
	if req.WebhookURL != "" {
		updates["webhook_url"] = req.WebhookURL
	}
	if req.Recipients != "" {
		updates["recipients"] = req.Recipients
	}
	// Secret 允许置空，但请求不传时不动；传空串视为清空：这里只在非空时更新以避免误清。
	if req.Secret != "" {
		updates["secret"] = req.Secret
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	updates["remark"] = req.Remark
	if err := global.GVA_DB.Model(&ch).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新渠道失败: %w", err)
	}
	if err := global.GVA_DB.First(&ch, req.ID).Error; err != nil {
		return nil, err
	}
	return &ch, nil
}

// DeleteChannel 软删除渠道。
func (s *NotificationService) DeleteChannel(id uint) error {
	if err := global.GVA_DB.Delete(&model.NotificationChannel{}, id).Error; err != nil {
		return fmt.Errorf("删除渠道失败: %w", err)
	}
	return nil
}

// ToggleChannel 启停渠道。
func (s *NotificationService) ToggleChannel(id uint, enabled bool) (*model.NotificationChannel, error) {
	var ch model.NotificationChannel
	if err := global.GVA_DB.First(&ch, id).Error; err != nil {
		return nil, fmt.Errorf("渠道不存在: %w", err)
	}
	if err := global.GVA_DB.Model(&ch).Update("enabled", enabled).Error; err != nil {
		return nil, fmt.Errorf("启停渠道失败: %w", err)
	}
	ch.Enabled = enabled
	return &ch, nil
}
