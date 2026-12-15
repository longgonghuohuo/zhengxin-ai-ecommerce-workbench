package system

import (
	"context"

	. "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

const initOrderMenu = initOrderAuthority + 1

type initMenu struct{}

// auto run
func init() {
	system.RegisterInit(initOrderMenu, &initMenu{})
}

func (i *initMenu) InitializerName() string {
	return SysBaseMenu{}.TableName()
}

func (i *initMenu) MigrateTable(ctx context.Context) (context.Context, error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return ctx, system.ErrMissingDBContext
	}
	return ctx, db.AutoMigrate(
		&SysBaseMenu{},
		&SysBaseMenuParameter{},
		&SysBaseMenuBtn{},
	)
}

func (i *initMenu) TableCreated(ctx context.Context) bool {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return false
	}
	m := db.Migrator()
	return m.HasTable(&SysBaseMenu{}) &&
		m.HasTable(&SysBaseMenuParameter{}) &&
		m.HasTable(&SysBaseMenuBtn{})
}

func (i *initMenu) InitializeData(ctx context.Context) (next context.Context, err error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return ctx, system.ErrMissingDBContext
	}

	// 定义所有菜单 - 更新为React组件路径和Lucide图标
	allMenus := []SysBaseMenu{
		{MenuLevel: 0, Hidden: false, ParentId: 0, Path: "dashboard", Name: "dashboard", Component: "features/dashboard/pages/DashboardPage.tsx", Sort: 1, Meta: Meta{Title: "仪表盘", Icon: "gauge"}},
		{MenuLevel: 0, Hidden: false, ParentId: 0, Path: "admin", Name: "superAdmin", Component: "features/admin/pages/AdminPage.tsx", Sort: 2, Meta: Meta{Title: "超级管理员", Icon: "user"}},
		{MenuLevel: 0, Hidden: true, ParentId: 0, Path: "person", Name: "person", Component: "features/profile/pages/ProfilePage.tsx", Sort: 12, Meta: Meta{Title: "个人信息", Icon: "message-circle"}},
		{MenuLevel: 0, Hidden: false, ParentId: 0, Path: "systemTools", Name: "systemTools", Component: "features/system-tools/pages/SystemToolsPage.tsx", Sort: 3, Meta: Meta{Title: "系统工具", Icon: "wrench"}},
		{MenuLevel: 0, Hidden: false, ParentId: 0, Path: "state", Name: "state", Component: "features/system-monitor/pages/SystemMonitorPage.tsx", Sort: 11, Meta: Meta{Title: "服务器状态", Icon: "cloud"}},
		{MenuLevel: 0, Hidden: false, ParentId: 0, Path: "plugin", Name: "plugin", Component: "features/plugins/pages/PluginsPage.tsx", Sort: 4, Meta: Meta{Title: "插件系统", Icon: "cherry"}},
	}

	// 先创建父级菜单（ParentId = 0 的菜单）
	if err = db.Create(&allMenus).Error; err != nil {
		return ctx, errors.Wrap(err, SysBaseMenu{}.TableName()+"父级菜单初始化失败!")
	}

	// 建立菜单映射 - 通过Name查找已创建的菜单及其ID
	menuNameMap := make(map[string]uint)
	for _, menu := range allMenus {
		menuNameMap[menu.Name] = menu.ID
	}

	// 定义子菜单，并设置正确的ParentId - 更新为React组件路径和Lucide图标
	childMenus := []SysBaseMenu{
		// superAdmin子菜单
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "authority", Name: "authority", Component: "features/role/pages/RolePage.tsx", Sort: 1, Meta: Meta{Title: "角色管理", Icon: "users"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "menu", Name: "menu", Component: "features/menu/pages/MenuPage.tsx", Sort: 2, Meta: Meta{Title: "菜单管理", Icon: "menu", KeepAlive: true}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "api", Name: "api", Component: "features/api-manage/pages/ApiPage.tsx", Sort: 3, Meta: Meta{Title: "api管理", Icon: "code", KeepAlive: true}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "user", Name: "user", Component: "features/user/pages/UserPage.tsx", Sort: 4, Meta: Meta{Title: "用户管理", Icon: "user-check"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "dictionary", Name: "dictionary", Component: "features/dictionary/pages/DictionaryPage.tsx", Sort: 5, Meta: Meta{Title: "字典管理", Icon: "book-open"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "operation", Name: "operation", Component: "features/operation/pages/OperationPage.tsx", Sort: 6, Meta: Meta{Title: "操作历史", Icon: "pie-chart"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["superAdmin"], Path: "sysParams", Name: "sysParams", Component: "features/system-params/pages/SystemParamsPage.tsx", Sort: 7, Meta: Meta{Title: "参数管理", Icon: "settings"}},

		// example子菜单
		// {MenuLevel: 1, Hidden: false, ParentId: menuNameMap["example"], Path: "upload", Name: "upload", Component: "features/file/pages/FilePage.tsx", Sort: 5, Meta: Meta{Title: "媒体库（上传下载）", Icon: "upload"}},
		// {MenuLevel: 1, Hidden: false, ParentId: menuNameMap["example"], Path: "breakpoint", Name: "breakpoint", Component: "features/upload/pages/BreakpointUploadPage.tsx", Sort: 6, Meta: Meta{Title: "断点续传", Icon: "upload-cloud"}},
		// systemTools子菜单
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "autoCodeAdmin", Name: "autoCodeAdmin", Component: "features/auto-code/pages/AutoCodeAdminPage.tsx", Sort: 2, Meta: Meta{Title: "自动化代码管理", Icon: "wand-2"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "autoCodeEdit/:id", Name: "autoCodeEdit", Component: "features/auto-code/pages/CodeGeneratePage.tsx", Sort: 0, Meta: Meta{Title: "自动化代码", Icon: "wand-2"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "autoPkg", Name: "autoPkg", Component: "features/auto-code/pages/PackageManagePage.tsx", Sort: 3, Meta: Meta{Title: "模板配置", Icon: "folder"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "mcpTool", Name: "mcpTool", Component: "features/auto-code/pages/MCPPage.tsx", Sort: 4, Meta: Meta{Title: "MCP工具", Icon: "magnet"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "mcpGenerate", Name: "mcpGenerate", Component: "features/auto-code/pages/MCPGeneratePage.tsx", Sort: 5, Meta: Meta{Title: "MCP生成", Icon: "wand-2"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "mcpTest", Name: "mcpTest", Component: "features/auto-code/pages/MCPTestPage.tsx", Sort: 6, Meta: Meta{Title: "MCP测试", Icon: "cloud-drizzle"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "skills", Name: "skills", Component: "features/skills/pages/SkillsPage.tsx", Sort: 7, Meta: Meta{Title: "技能库", Icon: "book-open"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "system", Name: "system", Component: "features/system-settings/pages/SystemSettingsPage.tsx", Sort: 8, Meta: Meta{Title: "系统配置", Icon: "settings"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["systemTools"], Path: "exportTemplate", Name: "exportTemplate", Component: "features/export-template/pages/ExportTemplatePage.tsx", Sort: 9, Meta: Meta{Title: "导出模板", Icon: "file-text"}},

		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["plugin"], Path: "installPlugin", Name: "installPlugin", Component: "features/plugins/pages/PluginInstallPage.tsx", Sort: 2, Meta: Meta{Title: "插件安装", Icon: "package"}},
		{MenuLevel: 1, Hidden: false, ParentId: menuNameMap["plugin"], Path: "pubPlug", Name: "pubPlug", Component: "features/plugins/pages/PluginPublishPage.tsx", Sort: 3, Meta: Meta{Title: "打包插件", Icon: "files"}},
	}

	// 创建子菜单
	if err = db.Create(&childMenus).Error; err != nil {
		return ctx, errors.Wrap(err, SysBaseMenu{}.TableName()+"子菜单初始化失败!")
	}

	// 组合所有菜单作为返回结果
	allEntities := append(allMenus, childMenus...)
	next = context.WithValue(ctx, i.InitializerName(), allEntities)
	return next, nil
}

func (i *initMenu) DataInserted(ctx context.Context) bool {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return false
	}
	if errors.Is(db.Where("path = ?", "autoPkg").First(&SysBaseMenu{}).Error, gorm.ErrRecordNotFound) { // 判断是否存在数据
		return false
	}
	return true
}
