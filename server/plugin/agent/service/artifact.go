package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	"gorm.io/gorm"
)

// buildArtifactTool 构造一个绑定到指定会话的 artifact 工具(create/update/rewrite)。
// 用闭包把 sessionID 注入 ApplyArtifactFromJSON，避免改动 tools.GetAgentTools 的签名
// (那会波及 music_manager 等跨插件调用方)。
func buildArtifactTool(sessionID string) tool.BaseTool {
	return tools.CreateArtifactTool(func(ctx context.Context, paramsJSON string) (string, error) {
		// createdBy 暂传 nil(审计字段，可空)；后续可从请求上下文带入登录用户ID。
		return Service.Artifact.ApplyArtifactFromJSON(ctx, sessionID, nil, paramsJSON)
	})
}

// artifactService Claude 式 artifacts 的服务层：在 append-only 版本栈(agent_artifacts)上
// 应用 create/update/rewrite，并供前端按会话/标识读取版本。
type artifactService struct{}

// Artifact 包级单例（与 AgentSession/AgentMessage 同风格，供 api 层直接调用）。
var Artifact = new(artifactService)

// ArtifactCommand 一次 artifact 工具调用的入参(已从 JSON 解析)。
type ArtifactCommand struct {
	Command  string `json:"command"`  // create | update | rewrite
	ID       string `json:"id"`       // artifact 业务标识(update/rewrite 必填；create 留空则后端生成)
	Type     string `json:"type"`     // text/html | application/vnd.react | application/vnd.mermaid | image/svg+xml | text/markdown | application/vnd.code
	Title    string `json:"title"`    // 标题
	Content  string `json:"content"`  // 完整内容(create/rewrite)
	OldStr   string `json:"old_str"`  // update：被替换片段(必须唯一且逐字精确)
	NewStr   string `json:"new_str"`  // update：替换后片段
	Language string `json:"language"` // 代码语言(type=application/vnd.code)
}

// artifactToolResult 工具返回给模型、同时供 SSE 桥解析的结果 JSON。
//
// 注意：ok=true 时含完整 Content —— 前端据此即时渲染面板。这意味着该内容会随工具结果回灌进
// 模型上下文(token 成本)。后续可优化为「只回 minimal 给模型 + 桥按 artifactId 向库取内容」。
type artifactToolResult struct {
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
	ArtifactID string `json:"artifactId,omitempty"`
	Version    int    `json:"version,omitempty"`
	Type       string `json:"type,omitempty"`
	Title      string `json:"title,omitempty"`
	Language   string `json:"language,omitempty"`
	Command    string `json:"command,omitempty"`
	Content    string `json:"content,omitempty"`
	// Next 给模型的下一步引导(工具结果注入)：工具结果是模型下一步决策的直接输入，
	// 比 system prompt 末尾的纪律约束力更强；前端/桥不消费该字段。
	Next string `json:"next,omitempty"`
}

// ApplyArtifactFromJSON 解析工具入参 JSON → 应用命令 → 落新版本 → 返回结果 JSON 字符串。
//
// 设计为「失败也返回 nil error + ok:false 的 JSON」，让模型读到错误说明并自纠(如 old_str 未命中
// 时改用更长上下文或 rewrite)，而不是把它当成 ADK 的硬错误中断整轮。
func (s *artifactService) ApplyArtifactFromJSON(ctx context.Context, sessionID string, createdBy *uint, paramsJSON string) (string, error) {
	var in ArtifactCommand
	if err := json.Unmarshal([]byte(paramsJSON), &in); err != nil {
		return marshalArtifactResult(artifactToolResult{OK: false, Error: fmt.Sprintf("artifact 参数不是合法JSON: %v", err)}), nil
	}

	row, err := s.ApplyArtifact(ctx, sessionID, createdBy, in)
	if err != nil {
		return marshalArtifactResult(artifactToolResult{OK: false, Error: err.Error()}), nil
	}

	return marshalArtifactResult(artifactToolResult{
		OK:         true,
		ArtifactID: row.ArtifactID.String(),
		Version:    row.Version,
		Type:       row.Type,
		Title:      row.Title,
		Language:   row.Language,
		Command:    row.Command,
		Content:    row.Content,
		// 钉住「行动→汇报→行动」的交错节奏(思考型模型爱闷头做完不吭声)
		Next: "已创建成功。请先用一两句话向用户汇报本步完成了什么；若还有后续交付物，汇报后立即继续下一个(内容直接写入工具参数，不要在思考里起草)；全部完成则简短收尾。",
	}), nil
}

func marshalArtifactResult(r artifactToolResult) string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"ok":false,"error":"序列化 artifact 结果失败"}`
	}
	return string(b)
}

// ApplyArtifact 应用一次命令并 append 一个新版本，返回新版本行。
func (s *artifactService) ApplyArtifact(ctx context.Context, sessionID string, createdBy *uint, in ArtifactCommand) (*model.AgentArtifact, error) {
	sessUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	command := strings.ToLower(strings.TrimSpace(in.Command))
	if command == "" {
		command = "create"
	}

	var result *model.AgentArtifact
	txErr := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		switch command {
		case "create":
			artifactID := uuid.New()
			if trimmed := strings.TrimSpace(in.ID); trimmed != "" {
				if parsed, perr := uuid.Parse(trimmed); perr == nil {
					artifactID = parsed
				}
			}
			row := &model.AgentArtifact{
				ID:         uuid.New(),
				ArtifactID: artifactID,
				Version:    1,
				SessionID:  &sessUUID,
				Type:       strings.TrimSpace(in.Type),
				Language:   strings.TrimSpace(in.Language),
				Title:      strings.TrimSpace(in.Title),
				Content:    in.Content,
				Command:    "create",
				CreatedBy:  createdBy,
			}
			if err := tx.Create(row).Error; err != nil {
				return err
			}
			result = row
			return nil

		case "update", "rewrite":
			artifactID, perr := uuid.Parse(strings.TrimSpace(in.ID))
			if perr != nil {
				return fmt.Errorf("update/rewrite 需要合法的 artifact id(沿用上次 create 返回的 artifactId): %v", perr)
			}
			var cur model.AgentArtifact
			// 按会话隔离取当前版本：artifactID 来自模型入参(用户可诱导)，不限会话会让任意会话
			// 把新版本嫁接到他人 artifact 上(公开分享页无差别展示最大版本 → 内容被篡改)。
			if err := tx.Where("artifact_id = ? AND session_id = ?", artifactID, sessUUID).Order("version DESC").First(&cur).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("本会话中未找到 artifact %s，请先用 command=create 创建", artifactID)
				}
				return err
			}

			newContent := cur.Content
			if command == "update" {
				if in.OldStr == "" {
					return errors.New("update 需要提供 old_str(当前内容中要被替换的片段)")
				}
				// 失败时附上当前内容：跨轮历史不含工具结果，模型可能对着旧记忆盲改——
				// 给回当前内容让它逐字复制片段后就地重试 update，而不是被迫盲写整篇 rewrite
				// (超长输出易被截断，形成失败循环)。
				cnt := strings.Count(cur.Content, in.OldStr)
				if cnt == 0 {
					return fmt.Errorf("old_str 在当前内容中未找到。当前内容如下，请从中【逐字复制】要替换的片段后重试 update(仍不行再 rewrite)：\n<current_content%s>\n%s\n</current_content>",
						truncFlag(cur.Content, artifactCtxPerItemRunes), snippetWithMark(cur.Content, artifactCtxPerItemRunes))
				}
				if cnt > 1 {
					return fmt.Errorf("old_str 在当前内容中出现 %d 次(必须唯一)。当前内容如下，请提供更长更具体的上下文后重试 update：\n<current_content%s>\n%s\n</current_content>",
						cnt, truncFlag(cur.Content, artifactCtxPerItemRunes), snippetWithMark(cur.Content, artifactCtxPerItemRunes))
				}
				newContent = strings.Replace(cur.Content, in.OldStr, in.NewStr, 1)
			} else {
				newContent = in.Content
			}

			row := &model.AgentArtifact{
				ID:         uuid.New(),
				ArtifactID: artifactID,
				Version:    cur.Version + 1,
				SessionID:  &sessUUID,
				Type:       firstNonEmpty(strings.TrimSpace(in.Type), cur.Type),
				Language:   firstNonEmpty(strings.TrimSpace(in.Language), cur.Language),
				Title:      firstNonEmpty(strings.TrimSpace(in.Title), cur.Title),
				Content:    newContent,
				Command:    command,
				CreatedBy:  createdBy,
			}
			if err := tx.Create(row).Error; err != nil {
				return err
			}
			result = row
			return nil

		default:
			return fmt.Errorf("未知 command: %q(仅支持 create/update/rewrite)", command)
		}
	})
	if txErr != nil {
		return nil, txErr
	}
	// 旁路通知观察者(异步 best-effort)：业务插件据此对 artifact 落成做旁路处理(如生成留痕/归因)。
	notifyArtifactObservers(sessionID, result)
	return result, nil
}

// SaveArtifactByUser 用户手动编辑 artifact 内容 → append 一个 command="user_edit" 的新版本。
//
// 与 AI 的 create/update/rewrite 共用同一 append-only 版本栈：用户在右侧编辑器直接改文档时调用，
// 保留完整版本可回溯，且和 AI 改动交错在同一时间线上。按 (artifact_id, session_id) 取当前版本兜底
// 类型/标题/语言，仅替换内容。content 允许为空串(用户清空文档也是合法编辑)。
func (s *artifactService) SaveArtifactByUser(ctx context.Context, sessionID, artifactID, content string, createdBy *uint) (*model.AgentArtifact, error) {
	sessUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return nil, fmt.Errorf("非法 artifactID: %w", err)
	}

	var result *model.AgentArtifact
	txErr := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur model.AgentArtifact
		// 会话隔离：artifactID 来自前端(用户可诱导)，不限会话会让任意会话把新版本嫁接到他人 artifact 上。
		if err := tx.Where("artifact_id = ? AND session_id = ?", aid, sessUUID).Order("version DESC").First(&cur).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("本会话中未找到 artifact %s", aid)
			}
			return err
		}
		row := &model.AgentArtifact{
			ID:         uuid.New(),
			ArtifactID: aid,
			Version:    cur.Version + 1,
			SessionID:  &sessUUID,
			Type:       cur.Type,
			Language:   cur.Language,
			Title:      cur.Title,
			Content:    content,
			Command:    "user_edit",
			CreatedBy:  createdBy,
		}
		if err := tx.Create(row).Error; err != nil {
			return err
		}
		result = row
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}
	return result, nil
}

// ListSessionArtifacts 返回某会话下每个 artifact 的「当前版本」(最大 version)，按首次创建时间升序。
func (s *artifactService) ListSessionArtifacts(ctx context.Context, sessionID string) ([]model.AgentArtifact, error) {
	sessUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	var all []model.AgentArtifact
	if err := global.GVA_DB.WithContext(ctx).
		Where("session_id = ?", sessUUID).
		Order("created_at ASC").
		Find(&all).Error; err != nil {
		return nil, err
	}

	latest := make(map[uuid.UUID]model.AgentArtifact, len(all))
	order := make([]uuid.UUID, 0, len(all))
	for _, a := range all {
		prev, ok := latest[a.ArtifactID]
		if !ok {
			order = append(order, a.ArtifactID) // 首次出现 = 最早创建
		}
		if !ok || a.Version > prev.Version {
			latest[a.ArtifactID] = a
		}
	}

	result := make([]model.AgentArtifact, 0, len(order))
	for _, id := range order {
		result = append(result, latest[id])
	}
	return result, nil
}

// GetArtifact 返回某 artifact 的当前版本(最大 version)。
func (s *artifactService) GetArtifact(ctx context.Context, artifactID string) (*model.AgentArtifact, error) {
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return nil, fmt.Errorf("非法 artifactID: %w", err)
	}
	var row model.AgentArtifact
	if err := global.GVA_DB.WithContext(ctx).
		Where("artifact_id = ?", aid).
		Order("version DESC").
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// GetArtifactVersions 返回某 artifact 的全部版本(按 version 升序)。
func (s *artifactService) GetArtifactVersions(ctx context.Context, artifactID string) ([]model.AgentArtifact, error) {
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return nil, fmt.Errorf("非法 artifactID: %w", err)
	}
	rows := make([]model.AgentArtifact, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("artifact_id = ?", aid).
		Order("version ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// artifact 内容注入预算（rune）：跨轮把当前内容给回模型是 update(old_str 逐字匹配)可用的前提。
// 历史重建会丢弃工具结果，不注入的话模型下一轮对内容完全失明——只能盲改：update 必然
// 匹配失败 → 被迫凭记忆盲写整篇 rewrite → 超长输出易被 MaxTokens 截断 → 调用失败循环。
// 预算取值从宽：现代模型上下文普遍 128k~1M token，注入几篇文档远不构成压力，
// 上限只是防极端会话的安全阀，不是节流阀(用户明确要求不要在上下文注入上抠门)；
// 溢出场景由对话压缩(GetCompactedHistory)按模型窗口自适应兜底。
const (
	artifactCtxPerItemRunes = 50_000  // 单个 artifact 注入上限
	artifactCtxTotalRunes   = 200_000 // 全部 artifacts 注入总预算(最近更新的优先)
)

// BuildContextPrompt 生成「本会话已有 artifacts」的系统提示片段：元信息 + 当前内容(限额注入)。
// 让模型在后续轮次能复用已有 id 做 update/rewrite(跨轮迭代/版本切换)，而非每次改动都新建；
// 且 update 的 old_str 能从注入的当前内容里逐字复制。无 artifact 时返回空串。
func (s *artifactService) BuildContextPrompt(ctx context.Context, sessionID string) string {
	rows, err := s.ListSessionArtifacts(ctx, sessionID)
	if err != nil || len(rows) == 0 {
		return ""
	}

	// 内容预算按「最近更新优先」分配(rows 里每条已是该 artifact 的最新版本行，
	// 其 CreatedAt 即最后修改时间)；展示仍按创建顺序稳定输出。
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return rows[order[a]].CreatedAt.After(rows[order[b]].CreatedAt)
	})
	budget := artifactCtxTotalRunes
	type injected struct {
		content   string
		truncated bool
	}
	contents := make(map[int]injected, len(rows))
	for _, idx := range order {
		if budget <= 0 {
			break
		}
		r := []rune(rows[idx].Content)
		limit := min(artifactCtxPerItemRunes, budget)
		if len(r) > limit {
			contents[idx] = injected{content: string(r[:limit]), truncated: true}
			budget -= limit
		} else {
			contents[idx] = injected{content: rows[idx].Content}
			budget -= len(r)
		}
	}

	var b strings.Builder
	b.WriteString("\n\n【本会话已有 artifacts】若用户要求修改下列其中之一，请调用 artifact 工具并【复用对应 id】，不要重新 create 新建。" +
		"小改用 command=update(old_str 必须从下方给出的当前内容里【逐字复制】，含空白/标点)；结构性大改才用 rewrite：\n")
	for i, r := range rows {
		title := r.Title
		if title == "" {
			title = "(未命名)"
		}
		b.WriteString(fmt.Sprintf("- id=%s 标题=%q 类型=%s 当前版本=v%d\n", r.ArtifactID.String(), title, r.Type, r.Version))
		inj, ok := contents[i]
		if !ok {
			b.WriteString("  (当前内容过长未注入：小改直接尝试 update，若报错会附上当前内容供参考)\n")
			continue
		}
		truncAttr := ""
		if inj.truncated {
			truncAttr = ` truncated="true"`
		}
		b.WriteString(fmt.Sprintf("  <artifact_current_content id=%q%s>\n%s\n  </artifact_current_content>\n",
			r.ArtifactID.String(), truncAttr, inj.content))
		if inj.truncated {
			b.WriteString("  (以上内容已截断，后段未展示；修改未展示部分时直接尝试 update，若报错会附上当前完整内容)\n")
		}
	}
	return b.String()
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// snippetWithMark 截断到 n 个 rune，超出时追加省略标记。
func snippetWithMark(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n…(后段省略)"
}

// truncFlag 内容超长时返回 ` truncated="true"` 供伪标签标注。
func truncFlag(s string, n int) string {
	if len([]rune(s)) > n {
		return ` truncated="true"`
	}
	return ""
}

// MineArtifactItem 「我的 artifacts」画廊卡片数据(每个 artifact 的当前版本 + 来源会话 + 发布态)。
type MineArtifactItem struct {
	ArtifactID   string    `json:"artifactId"`
	Version      int       `json:"version"`
	Type         string    `json:"type"`
	Language     string    `json:"language"`
	Title        string    `json:"title"`
	Snippet      string    `json:"snippet"` // 内容截断预览(不回传完整内容，画廊轻量)
	SessionID    string    `json:"sessionId"`
	SessionTitle string    `json:"sessionTitle"`
	Published    bool      `json:"published"`
	ShareToken   string    `json:"shareToken"`
	UpdatedAt    time.Time `json:"updatedAt"`
	CreatedAt    time.Time `json:"createdAt"`
}

func snippet(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// ListMineArtifacts 列出某用户(按会话归属)所有 artifact 的当前版本，供画廊展示。
func (s *artifactService) ListMineArtifacts(ctx context.Context, userID, tenantID uint) ([]MineArtifactItem, error) {
	// 取该用户所有会话下的 artifact(join agent_sessions.created_by)
	var rows []model.AgentArtifact
	if err := global.GVA_DB.WithContext(ctx).
		Joins("JOIN agent_sessions s ON s.session_id = agent_artifacts.session_id AND s.deleted_at IS NULL").
		Where("s.created_by = ? AND s.tenant_id = ?", userID, tenantID).
		Order("agent_artifacts.created_at ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	// 每个 artifact_id 取最大版本(当前版本)，按最近更新排序
	latest := make(map[uuid.UUID]model.AgentArtifact, len(rows))
	for _, a := range rows {
		prev, ok := latest[a.ArtifactID]
		if !ok || a.Version > prev.Version {
			latest[a.ArtifactID] = a
		}
	}
	if len(latest) == 0 {
		return []MineArtifactItem{}, nil
	}

	// 会话标题
	sessionTitles := map[uuid.UUID]string{}
	{
		var sess []model.AgentSession
		if err := global.GVA_DB.WithContext(ctx).
			Where("created_by = ? AND tenant_id = ?", userID, tenantID).
			Find(&sess).Error; err == nil {
			for _, se := range sess {
				if se.SessionID != nil && se.Title != nil {
					sessionTitles[*se.SessionID] = *se.Title
				}
			}
		}
	}

	// 发布态
	active := map[uuid.UUID]model.AgentArtifactShare{}
	{
		ids := make([]uuid.UUID, 0, len(latest))
		for id := range latest {
			ids = append(ids, id)
		}
		var shares []model.AgentArtifactShare
		if err := global.GVA_DB.WithContext(ctx).
			Where("artifact_id IN ? AND active = ?", ids, true).
			Find(&shares).Error; err == nil {
			for _, sh := range shares {
				active[sh.ArtifactID] = sh
			}
		}
	}

	items := make([]MineArtifactItem, 0, len(latest))
	for id, a := range latest {
		sessID := ""
		title := ""
		if a.SessionID != nil {
			sessID = a.SessionID.String()
			title = sessionTitles[*a.SessionID]
		}
		sh, published := active[id]
		items = append(items, MineArtifactItem{
			ArtifactID:   a.ArtifactID.String(),
			Version:      a.Version,
			Type:         a.Type,
			Language:     a.Language,
			Title:        a.Title,
			Snippet:      snippet(a.Content, 280),
			SessionID:    sessID,
			SessionTitle: title,
			Published:    published,
			ShareToken:   sh.Token,
			UpdatedAt:    a.UpdatedAt,
			CreatedAt:    a.CreatedAt,
		})
	}
	// 最近更新优先
	sort.Slice(items, func(i, j int) bool {
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return items, nil
}

// ownsArtifact 校验该 artifact 归属当前用户(其任一版本所在会话属于该用户)。
func (s *artifactService) ownsArtifact(ctx context.Context, artifactID uuid.UUID, userID, tenantID uint) (bool, error) {
	var count int64
	err := global.GVA_DB.WithContext(ctx).Model(&model.AgentArtifact{}).
		Joins("JOIN agent_sessions s ON s.session_id = agent_artifacts.session_id AND s.deleted_at IS NULL").
		Where("agent_artifacts.artifact_id = ? AND s.created_by = ? AND s.tenant_id = ?", artifactID, userID, tenantID).
		Count(&count).Error
	return count > 0, err
}

// PublishArtifact 发布(分享)某 artifact，返回公开访问令牌。幂等：已发布则复用原令牌。
func (s *artifactService) PublishArtifact(ctx context.Context, artifactID string, userID, tenantID uint) (string, error) {
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return "", fmt.Errorf("非法 artifactID: %w", err)
	}
	owned, err := s.ownsArtifact(ctx, aid, userID, tenantID)
	if err != nil {
		return "", err
	}
	if !owned {
		return "", errors.New("无权分享该 artifact")
	}

	var share model.AgentArtifactShare
	err = global.GVA_DB.WithContext(ctx).Where("artifact_id = ?", aid).First(&share).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		uid := userID
		share = model.AgentArtifactShare{
			ID:         uuid.New(),
			ArtifactID: aid,
			Token:      strings.ReplaceAll(uuid.New().String(), "-", ""),
			CreatedBy:  &uid,
			Active:     true,
		}
		if err := global.GVA_DB.WithContext(ctx).Create(&share).Error; err != nil {
			return "", err
		}
		return share.Token, nil
	}
	if err != nil {
		return "", err
	}
	// 已存在 → 复用令牌，置为 active
	if !share.Active {
		share.Active = true
		if err := global.GVA_DB.WithContext(ctx).Model(&share).Update("active", true).Error; err != nil {
			return "", err
		}
	}
	return share.Token, nil
}

// UnpublishArtifact 取消分享。
func (s *artifactService) UnpublishArtifact(ctx context.Context, artifactID string, userID, tenantID uint) error {
	aid, err := uuid.Parse(strings.TrimSpace(artifactID))
	if err != nil {
		return fmt.Errorf("非法 artifactID: %w", err)
	}
	owned, err := s.ownsArtifact(ctx, aid, userID, tenantID)
	if err != nil {
		return err
	}
	if !owned {
		return errors.New("无权操作该 artifact")
	}
	return global.GVA_DB.WithContext(ctx).Model(&model.AgentArtifactShare{}).
		Where("artifact_id = ?", aid).Update("active", false).Error
}

// GetPublicArtifact 按公开令牌取 artifact 当前版本(仅 active 分享)。
func (s *artifactService) GetPublicArtifact(ctx context.Context, token string) (*model.AgentArtifact, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("缺少令牌")
	}
	var share model.AgentArtifactShare
	if err := global.GVA_DB.WithContext(ctx).
		Where("token = ? AND active = ?", token, true).First(&share).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分享不存在或已取消")
		}
		return nil, err
	}
	var row model.AgentArtifact
	if err := global.GVA_DB.WithContext(ctx).
		Where("artifact_id = ?", share.ArtifactID).
		Order("version DESC").First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}
