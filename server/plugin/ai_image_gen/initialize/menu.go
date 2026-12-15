package initialize

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func Menu(ctx context.Context) {
	_ = ctx
	// 第一个为父级，后续为子级
	entities := []model.SysBaseMenu{
		// 父级菜单：AI生成
		{ParentId: 0, Path: "ai-gen", Name: "AiGen", Hidden: false, Component: "components/layout/RouterHolder.tsx", Sort: 72, Meta: model.Meta{Title: "AI生成", Icon: "sparkle"}},
		// 子菜单：AI创作台（即梦式独立全屏创作应用）。LayoutMode=blank：独立全屏页，无后台框架，点击新窗口打开。
		{ParentId: 0, Path: "ai-creation-studio", Name: "AiCreationStudio", Hidden: false, Component: "plugins/ai-image-gen/pages/ai-creation-studio-page.tsx", Sort: 0, Meta: model.Meta{Title: "AI创作台", Icon: "sparkles", LayoutMode: "blank"}},
		// 子菜单：AI生成图
		{ParentId: 0, Path: "ai-image-gen", Name: "AiImageGen", Hidden: false, Component: "plugins/ai-image-gen/pages/ai-image-page.tsx", Sort: 1, Meta: model.Meta{Title: "AI生成图", Icon: "image"}},
		// 子菜单：AI生成视频
		{ParentId: 0, Path: "ai-video-gen", Name: "AiVideoGen", Hidden: false, Component: "plugins/ai-image-gen/pages/ai-video-page.tsx", Sort: 2, Meta: model.Meta{Title: "AI生成视频", Icon: "video"}},
		// 子菜单：提示词库
		{ParentId: 0, Path: "prompt-template", Name: "PromptTemplate", Hidden: false, Component: "plugins/ai-image-gen/pages/prompt-template-page.tsx", Sort: 3, Meta: model.Meta{Title: "提示词库", Icon: "book-text"}},
		// 子菜单：提示词工作室（可视化编辑；词典管理已并入此页的抽屉）
		{ParentId: 0, Path: "prompt-studio", Name: "PromptStudio", Hidden: false, Component: "plugins/ai-image-gen/pages/prompt-studio-page.tsx", Sort: 4, Meta: model.Meta{Title: "提示词工作室", Icon: "wand-sparkles"}},
		// 子菜单：主体库（生成原料：产品/人物/IP 形象，生图垫图与 agent 会话 @主体 共用）
		{ParentId: 0, Path: "subject-library", Name: "AigSubjectLibrary", Hidden: false, Component: "plugins/ai-image-gen/pages/subject-library-page.tsx", Sort: 5, Meta: model.Meta{Title: "主体库", Icon: "package"}},
		// 子菜单：视觉策划台（素材按角色分槽 → LLM 出多条方案 → 勾选批量生图）
		{ParentId: 0, Path: "visual-planner", Name: "AigVisualPlanner", Hidden: false, Component: "plugins/ai-image-gen/pages/visual-planner-page.tsx", Sort: 6, Meta: model.Meta{Title: "视觉策划台", Icon: "layout-template"}},
	}

	// 按 name 逐个 upsert（非全有或全无）：新增菜单重启即自动进库
	if err := upsertImageGenMenus(entities); err != nil {
		global.GVA_LOG.Error("AI生成菜单注册失败: " + err.Error())
		return
	}
	// AI生成是全员功能：自动把本插件菜单授权给系统内所有角色，省去逐个手动补 sys_authority_menus
	if err := ensureImageGenMenusForAllAuthorities(entities); err != nil {
		global.GVA_LOG.Warn("AI生成菜单授权补齐失败: " + err.Error())
	}
}

// upsertImageGenMenus 第一个为父级，逐个按 name upsert，子级 parent_id 指向父级
func upsertImageGenMenus(entities []model.SysBaseMenu) error {
	if len(entities) == 0 {
		return nil
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parent := entities[0]
		parentID, err := upsertMenu(tx, parent, 0)
		if err != nil {
			return err
		}
		for i := 1; i < len(entities); i++ {
			if _, err := upsertMenu(tx, entities[i], parentID); err != nil {
				return err
			}
		}
		return nil
	})
}

// upsertMenu 按 name 查找：不存在则创建，存在则更新关键字段，返回菜单ID
func upsertMenu(tx *gorm.DB, menu model.SysBaseMenu, parentID uint) (uint, error) {
	menu.ParentId = parentID
	var existing model.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err = tx.Create(&menu).Error; err != nil {
			return 0, err
		}
		return menu.ID, nil
	}
	// parent_id 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时设置)
	updates := map[string]interface{}{
		"path":        menu.Path,
		"hidden":      menu.Hidden,
		"component":   menu.Component,
		"title":       menu.Title,
		"icon":        menu.Icon,
		"layout_mode": menu.LayoutMode, // 支持独立全屏页(blank)：存量菜单也要跟上
	}
	if existing.Sort == 0 {
		updates["sort"] = menu.Sort
	}
	if err = tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, err
	}
	return existing.ID, nil
}

// ensureImageGenMenusForAllAuthorities 把本插件菜单补齐授权给系统内所有角色（缺哪个补哪个）。
// AI 生成属于全员功能，此前只发 888 会导致非超管账号整栏不可见。
func ensureImageGenMenusForAllAuthorities(entities []model.SysBaseMenu) error {
	names := make([]string, 0, len(entities))
	for _, e := range entities {
		names = append(names, e.Name)
	}
	var menus []model.SysBaseMenu
	if err := global.GVA_DB.Where("name IN ?", names).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
	}

	var authorities []model.SysAuthority
	if err := global.GVA_DB.Find(&authorities).Error; err != nil {
		return err
	}

	var firstErr error
	for i := range authorities {
		auth := authorities[i]
		if err := appendMissingMenus(&auth, menus); err != nil {
			// 单个角色失败不中断其余角色，避免一个脏数据让全员补齐全部落空。
			global.GVA_LOG.Warn("AI生成菜单授权补齐失败(单角色): " + err.Error())
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// appendMissingMenus 给单个角色补齐缺失的菜单关联，已有的不重复写入。
func appendMissingMenus(auth *model.SysAuthority, menus []model.SysBaseMenu) error {
	var current []model.SysBaseMenu
	if err := global.GVA_DB.Model(auth).Association("SysBaseMenus").Find(&current); err != nil {
		return err
	}
	has := make(map[uint]struct{}, len(current))
	for _, m := range current {
		has[m.ID] = struct{}{}
	}
	missing := make([]model.SysBaseMenu, 0, len(menus))
	for _, m := range menus {
		if _, ok := has[m.ID]; !ok {
			missing = append(missing, m)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return global.GVA_DB.Model(auth).Association("SysBaseMenus").Append(missing)
}
