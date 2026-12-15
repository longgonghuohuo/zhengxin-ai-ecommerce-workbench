package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	agentPermission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/permission"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type menuNode struct {
	Menu     model.SysBaseMenu
	Children []menuNode
}

var agentCategoryManagerMenuNames = []string{"Agent", "AgentList"}

func Menu(ctx context.Context) {
	_ = ctx

	menus := []menuNode{
		{
			Menu: model.SysBaseMenu{
				ParentId:  0,
				Path:      "agent",
				Name:      "Agent",
				Hidden:    false,
				Component: "components/layout/RouterHolder.tsx",
				Sort:      70,
				Meta:      model.Meta{Title: "智能体", Icon: "user"},
			},
			Children: []menuNode{
				{
					Menu: model.SysBaseMenu{
						Path: "list",
						Name: "AgentList",
						// 侧栏顺序(sort 升序)：对话中心1 智能体中心2 Skills中心3 MCP服务4 会话审计5
						Hidden:    false,
						Component: "plugins/agent/pages/agent-page.tsx",
						Sort:      2,
						Meta:      model.Meta{Title: "智能体中心", Icon: "agent-agent"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// 项目已收进「对话中心」hub 内页（类 Claude），不再作为独立后台菜单入口。
						// 保留 Hidden 路由以兼容旧链接 /agent/projects，但侧边栏不再展示。
						Path:      "projects",
						Name:      "AgentProject",
						Hidden:    true,
						Component: "plugins/agent/pages/project-page.tsx",
						Sort:      9,
						Meta:      model.Meta{Title: "项目", Icon: "folder"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						Path:      "project-detail",
						Name:      "AgentProjectDetail",
						Hidden:    true,
						Component: "plugins/agent/pages/project-detail-page.tsx",
						Sort:      10,
						Meta:      model.Meta{Title: "项目详情", Icon: "folder"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// Skills 中心：团队共享 + 个人技能的统一中台（浏览/创建/共享/引用治理）。
						// 对话中心「自定义」里仍可管个人技能，这里是完整管理入口。
						Path:      "skills",
						Name:      "AgentSkill",
						Hidden:    false,
						Component: "plugins/agent/pages/agent-skill-page.tsx",
						Sort:      3,
						Meta:      model.Meta{Title: "Skills 中心", Icon: "book-open"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// Skill 详情：脱壳独立整页(blank,新标签打开)，/agent/skill-detail?id=
						Path:      "skill-detail",
						Name:      "AgentSkillDetail",
						Hidden:    true,
						Component: "plugins/agent/pages/agent-skill-detail-page.tsx",
						Sort:      31,
						Meta:      model.Meta{Title: "Skill 详情", Icon: "book-open", LayoutMode: "blank"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// Skill 编辑：脱壳独立整页编辑器(blank,含新建)，/agent/skill-edit?id=(空=新建)
						Path:      "skill-edit",
						Name:      "AgentSkillEdit",
						Hidden:    true,
						Component: "plugins/agent/pages/agent-skill-edit-page.tsx",
						Sort:      32,
						Meta:      model.Meta{Title: "Skill 编辑", Icon: "book-open", LayoutMode: "blank"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// 注意：path 不能用 "chat"——App.tsx 已把 /agent/chat 硬编码给 StandaloneChatPage(单agent独立页，需agentUUID)。
						// 对话中心用独立路径 conversations，由后台动态路由加载 ChatPage(自包含会话hub)。
						// Name 保持 "AgentChat"：按名 upsert 会原地更新已有菜单，且它已在 ensureAgentMenusForSuperAdmin 授权名单内。
						Path:      "conversations",
						Name:      "AgentChat",
						Hidden:    false, // 对话中心：顶层可见入口（统一查看/进入所有会话）
						Component: "plugins/agent/pages/chat-page.tsx",
						Sort:      1, // 组内第一位，作为主入口
						// LayoutMode=blank：前端据此①把路由挂到 blankRoutes(独立全屏页,无后台框架) ②点击菜单时新窗口打开
						// （DefaultMenu 菜单除外——首页在侧栏里点击应当本页跳转，见 AppSidebar 的豁免逻辑）。
						// DefaultMenu=true：全站默认首页。`/`、登录落地、面包屑「首页」、侧栏 logo 都经 getDefaultHomePath 落到这里
						// （此标记从 enterprise_ai_workspace 移交而来，全局唯一，两边的 upsert 都会同步 default_menu 列）。
						Meta: model.Meta{Title: "对话中心", Icon: "message", LayoutMode: "blank", DefaultMenu: true},
					},
				},
				{
					Menu: model.SysBaseMenu{
						Path:      "edit",
						Name:      "AgentEdit",
						Hidden:    true,
						Component: "plugins/agent/pages/agent-edit.tsx",
						Sort:      4,
						// LayoutMode=blank：编辑页脱离后台框架整页展示，入口以新标签页打开。
						Meta: model.Meta{Title: "智能体编辑", Icon: "agent-edit", LayoutMode: "blank"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						Path:      "mcp",
						Name:      "AgentMcpServer",
						Hidden:    false,
						Component: "plugins/agent/pages/mcp-server-list.tsx",
						Sort:      4,
						Meta:      model.Meta{Title: "MCP服务", Icon: "cpu"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// MCP 服务器详情：脱壳独立整页(blank,新标签打开)，/agent/mcp-detail?id=
						Path:      "mcp-detail",
						Name:      "AgentMcpDetail",
						Hidden:    true,
						Component: "plugins/agent/mcp/pages/mcp-server-detail-page.tsx",
						Sort:      33,
						Meta:      model.Meta{Title: "MCP 服务详情", Icon: "cpu", LayoutMode: "blank"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						Path:      "audit",
						Name:      "AgentAudit",
						Hidden:    false,
						Component: "plugins/agent/pages/conversation-audit-page.tsx",
						Sort:      5,
						Meta:      model.Meta{Title: "会话审计", Icon: "shield-check"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						// 分享记录已收进「智能体编辑页 · 分享记录」Tab(按当前智能体过滤,角色感知)。
						// 保留 Hidden 路由兼容旧链接 /agent/shares,侧边栏不再展示。
						Path:      "shares",
						Name:      "AgentShareRecords",
						Hidden:    true,
						Component: "plugins/agent/pages/session-share-page.tsx",
						Sort:      7,
						Meta:      model.Meta{Title: "分享记录", Icon: "share-2"},
					},
				},
			},
		},
	}

	if err := registerMenuTree(menus); err != nil {
		global.GVA_LOG.Error(fmt.Sprintf("Agent 菜单注册失败: %v", err))
		return
	}

	// 默认首页全局唯一收口：default_menu 只允许 AgentChat 持有。
	// getDefaultHomePath 取菜单树里第一个命中标记的节点，任何排序靠前的残留标记
	// （历史 seed、菜单管理手工勾选）都会静默压过对话中心，故每次启动强制清扫。
	if err := global.GVA_DB.Model(&model.SysBaseMenu{}).
		Where("name <> ? AND default_menu = ?", "AgentChat", true).
		Update("default_menu", false).Error; err != nil {
		global.GVA_LOG.Error(fmt.Sprintf("清扫非 AgentChat 的 default_menu 标记失败: %v", err))
	}

	if err := ensureAgentMenusForSuperAdmin(); err != nil {
		global.GVA_LOG.Warn(fmt.Sprintf("Agent 菜单授权补齐失败: %v", err))
	}
	for _, authorityID := range []uint{8881, 9527} {
		if err := ensureAgentMenusForAuthority(authorityID, []string{
			"Agent", "AgentList", "AgentSkill", "AgentSkillDetail", "AgentSkillEdit", "AgentChat",
			"AgentEdit", "AgentMcpServer", "AgentMcpDetail", "AgentShareRecords", "AgentProject", "AgentProjectDetail",
		}); err != nil {
			global.GVA_LOG.Warn("企业角色 Agent 菜单授权补齐失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
	for _, authorityID := range agentPermission.AgentCategoryManagerAuthorityIDs() {
		if authorityID == agentPermission.SuperAdminAuthorityID {
			continue
		}
		if err := ensureAgentMenusForAuthority(authorityID, agentCategoryManagerMenuNames); err != nil {
			global.GVA_LOG.Warn("Agent 分类管理员菜单授权补齐失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}

	// Skill 详情/编辑是 Skills 中心的隐藏子页：授权必须跟随 AgentSkill，
	// 否则非超管角色动态路由缺这两条，/agent/skill-edit 直接渲染空白。
	if err := ensureMenusFollowAuthority("AgentSkill", []string{"AgentSkillDetail", "AgentSkillEdit"}); err != nil {
		global.GVA_LOG.Warn(fmt.Sprintf("Skill 子页菜单授权跟随失败: %v", err))
	}
	if err := ensureMenusFollowAuthority("AgentMcpServer", []string{"AgentMcpDetail"}); err != nil {
		global.GVA_LOG.Warn(fmt.Sprintf("MCP 子页菜单授权跟随失败: %v", err))
	}
}

// ensureMenusFollowAuthority 把 followers 菜单授权给所有已拥有 leader 菜单的角色。
func ensureMenusFollowAuthority(leader string, followers []string) error {
	var authorityIDs []uint
	if err := global.GVA_DB.
		Table("sys_authority_menus").
		Joins("JOIN sys_base_menus ON sys_base_menus.id = sys_authority_menus.sys_base_menu_id").
		Where("sys_base_menus.name = ? AND sys_base_menus.deleted_at IS NULL", leader).
		Distinct().
		Pluck("sys_authority_menus.sys_authority_authority_id", &authorityIDs).Error; err != nil {
		return err
	}
	if len(authorityIDs) == 0 {
		return nil
	}

	var followerMenus []model.SysBaseMenu
	if err := global.GVA_DB.Where("name IN ?", followers).Find(&followerMenus).Error; err != nil {
		return err
	}

	for _, menu := range followerMenus {
		for _, authorityID := range authorityIDs {
			if err := global.GVA_DB.Exec(
				"INSERT INTO sys_authority_menus (sys_base_menu_id, sys_authority_authority_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
				menu.ID, authorityID,
			).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func registerMenuTree(trees []menuNode) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for i := range trees {
			if err := upsertMenuNode(tx, trees[i], 0); err != nil {
				return err
			}
		}
		return nil
	})
}

func upsertMenuNode(tx *gorm.DB, node menuNode, parentID uint) error {
	menu := node.Menu
	menu.ParentId = parentID

	var existing model.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err = tx.Create(&menu).Error; err != nil {
			return err
		}
		existing = menu
	} else {
		// parent_id/sort 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时给默认值)
		updates := map[string]interface{}{
			"path":            menu.Path,
			"name":            menu.Name,
			"hidden":          menu.Hidden,
			"component":       menu.Component,
			"title":           menu.Title,
			"icon":            menu.Icon,
			"active_name":     menu.ActiveName,
			"keep_alive":      menu.KeepAlive,
			"default_menu":    menu.DefaultMenu,
			"close_tab":       menu.CloseTab,
			"transition_type": menu.TransitionType,
			"layout_mode":     menu.LayoutMode,
		}
		if err = tx.Model(&existing).Updates(updates).Error; err != nil {
			return err
		}
	}

	for i := range node.Children {
		if err := upsertMenuNode(tx, node.Children[i], existing.ID); err != nil {
			return err
		}
	}
	return nil
}

func ensureAgentMenusForSuperAdmin() error {
	return ensureAgentMenusForAuthority(888, []string{
		"Agent", "AgentList", "AgentSkill", "AgentSkillDetail", "AgentSkillEdit", "AgentChat", "AgentEdit",
		"AgentMcpServer", "AgentMcpDetail", "AgentAudit", "AgentShareRecords", "AgentProject", "AgentProjectDetail",
	})
}

func ensureAgentMenusForAuthority(authorityID uint, menuNames []string) error {
	var auth model.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", authorityID).First(&auth).Error; err != nil {
		return err
	}

	var agentMenus []model.SysBaseMenu
	if err := global.GVA_DB.
		Where("name IN ?", menuNames).
		Find(&agentMenus).Error; err != nil {
		return err
	}

	if len(agentMenus) == 0 {
		return nil
	}

	var currentMenus []model.SysBaseMenu
	if err := global.GVA_DB.Model(&auth).Association("SysBaseMenus").Find(&currentMenus); err != nil {
		return err
	}

	currentMenuMap := make(map[uint]struct{}, len(currentMenus))
	for _, menu := range currentMenus {
		currentMenuMap[menu.ID] = struct{}{}
	}

	missingMenus := make([]model.SysBaseMenu, 0)
	for _, menu := range agentMenus {
		if _, exists := currentMenuMap[menu.ID]; exists {
			continue
		}
		missingMenus = append(missingMenus, menu)
	}

	if len(missingMenus) == 0 {
		return nil
	}

	return global.GVA_DB.Model(&auth).Association("SysBaseMenus").Append(missingMenus)
}
