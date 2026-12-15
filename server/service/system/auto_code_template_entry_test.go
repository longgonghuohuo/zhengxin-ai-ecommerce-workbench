package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

func TestAutoCodeTemplatePreviewWithDatabase(t *testing.T) {
	t.Run("plugin", func(t *testing.T) {
		root := prepareAutoCodeTempRoot(t)
		setupAutoCodeTestDB(t, root)

		info := buildPluginAutoCode(t)
		bootstrapAutoCodePackage(t, info.Package, "plugin", info.Description)

		preview, err := AutoCodeTemplate.Preview(context.Background(), info)
		if err != nil {
			t.Fatalf("预览插件代码失败: %v", err)
		}

		pagePath := filepath.Join("web", "src", "plugins", info.Package, "pages", "StudentPage.tsx")
		content, ok := preview[pagePath]
		if !ok {
			t.Fatalf("预览结果缺少页面文件: %s", pagePath)
		}
		if !strings.Contains(content, "@/plugins/my_class/api") {
			t.Fatalf("插件预览内容未使用 React import\n内容:\n%s", content)
		}

		assertAutoCodeHistoryCount(t, info.Package, info.StructName, 0)
	})

	t.Run("package", func(t *testing.T) {
		root := prepareAutoCodeTempRoot(t)
		setupAutoCodeTestDB(t, root)

		info := buildPackageAutoCode(t)
		bootstrapAutoCodePackage(t, info.Package, "package", info.Description)

		preview, err := AutoCodeTemplate.Preview(context.Background(), info)
		if err != nil {
			t.Fatalf("预览功能包代码失败: %v", err)
		}

		pagePath := filepath.Join("web", "src", "features", info.Package, "pages", "UserPage.tsx")
		content, ok := preview[pagePath]
		if !ok {
			t.Fatalf("预览结果缺少页面文件: %s", pagePath)
		}
		if !strings.Contains(content, "@/features/user_feature/api") {
			t.Fatalf("功能包预览内容未使用 React import\n内容:\n%s", content)
		}

		assertAutoCodeHistoryCount(t, info.Package, info.StructName, 0)
	})
}

func TestAutoCodeTemplateCreateWithDatabase(t *testing.T) {
	t.Run("plugin", func(t *testing.T) {
		root := prepareAutoCodeTempRoot(t)
		setupAutoCodeTestDB(t, root)

		info := buildPluginAutoCode(t)
		bootstrapAutoCodePackage(t, info.Package, "plugin", info.Description)

		if err := AutoCodeTemplate.Create(context.Background(), info); err != nil {
			t.Fatalf("创建插件业务代码失败: %v", err)
		}

		assertFileExists(t, filepath.Join(root, "web", "src", "plugins", info.Package, "pages", "StudentPage.tsx"))
		assertFileContains(t, filepath.Join(root, "web", "src", "plugins", info.Package, "pages", "StudentPage.tsx"), "@/plugins/my_class/api")
		assertNoVueArtifacts(t, filepath.Join(root, "web", "src", "plugins", info.Package, "pages", "StudentPage.tsx"))
		assertAutoCodeHistoryCount(t, info.Package, info.StructName, 1)
		assertHistoryHasTemplatePrefix(t, info.Package, info.StructName, "plugins/"+info.Package+"/pages/")

		if err := AutoCodeTemplate.Create(context.Background(), info); err == nil {
			t.Fatal("重复创建插件业务代码时应返回错误")
		}
	})

	t.Run("package", func(t *testing.T) {
		root := prepareAutoCodeTempRoot(t)
		setupAutoCodeTestDB(t, root)

		info := buildPackageAutoCode(t)
		bootstrapAutoCodePackage(t, info.Package, "package", info.Description)

		if err := AutoCodeTemplate.Create(context.Background(), info); err != nil {
			t.Fatalf("创建功能包业务代码失败: %v", err)
		}

		assertFileExists(t, filepath.Join(root, "web", "src", "features", info.Package, "pages", "UserPage.tsx"))
		assertFileContains(t, filepath.Join(root, "web", "src", "features", info.Package, "pages", "UserPage.tsx"), "@/features/user_feature/api")
		assertNoVueArtifacts(t, filepath.Join(root, "web", "src", "features", info.Package, "pages", "UserPage.tsx"))
		assertAutoCodeHistoryCount(t, info.Package, info.StructName, 1)
		assertHistoryHasTemplatePrefix(t, info.Package, info.StructName, "features/"+info.Package+"/pages/")

		if err := AutoCodeTemplate.Create(context.Background(), info); err == nil {
			t.Fatal("重复创建功能包业务代码时应返回错误")
		}
	})
}

func TestAutoCodeTemplateFullCycleWithDatabase(t *testing.T) {
	root := prepareAutoCodeTempRoot(t)
	setupAutoCodeTestDB(t, root)
	_ = utils.GetCasbin()

	info := buildPluginAutoCode(t)
	info.AutoCreateApiToSql = true
	info.AutoCreateMenuToSql = true
	info.AutoCreateBtnAuth = true
	info.AutoMigrate = true

	bootstrapAutoCodePackage(t, info.Package, "plugin", info.Description)

	if err := AutoCodeTemplate.Create(context.Background(), info); err != nil {
		t.Fatalf("执行完整生成链路失败: %v", err)
	}
	normalizeGeneratedRecordIDs(t, info.Package, info.StructName, info.Abbreviation)

	pagePath := filepath.Join(root, "web", "src", "plugins", info.Package, "pages", "StudentPage.tsx")
	assertFileExists(t, pagePath)
	assertAutoCodeHistoryCount(t, info.Package, info.StructName, 1)
	assertSysApiCount(t, info.Abbreviation, 6)
	menuID := assertMenuCreated(t, info.Abbreviation, "plugins/"+info.Package+"/pages/"+info.StructName+"Page.tsx")
	assertMenuButtonCount(t, menuID, 5)

	var historyID uint
	if err := global.GVA_DB.Model(&model.SysAutoCodeHistory{}).
		Where("package = ? AND struct_name = ?", info.Package, info.StructName).
		Pluck("id", &historyID).Error; err != nil {
		t.Fatalf("查询历史记录 ID 失败: %v", err)
	}
	if historyID == 0 {
		t.Fatal("历史记录 ID 异常: 0")
	}

	err := AutocodeHistory.RollBack(context.Background(), request.SysAutoHistoryRollBack{
		GetById:     common.GetById{ID: int(historyID)},
		DeleteApi:   true,
		DeleteMenu:  true,
		DeleteTable: false,
	})
	if err != nil {
		t.Fatalf("执行回滚失败: %v", err)
	}

	assertSysApiCount(t, info.Abbreviation, 0)
	assertMenuRemoved(t, menuID)
	assertAutoCodeHistoryFlag(t, historyID, 1)
	assertFileMovedToRollbackArea(t, root, filepath.Join("web", "src", "plugins", info.Package, "pages", "StudentPage.tsx"))
}

func setupAutoCodeTestDB(t *testing.T, root string) {
	t.Helper()

	originalDB := global.GVA_DB
	originalDBList := global.GVA_DBList
	t.Cleanup(func() {
		global.GVA_DB = originalDB
		global.GVA_DBList = originalDBList
	})

	db, err := gorm.Open(sqlite.Open(filepath.Join(root, "autocode-test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.SysApi{},
		&model.SysAutoCodePackage{},
		&model.SysAutoCodeHistory{},
		&model.SysBaseMenu{},
		&model.SysBaseMenuBtn{},
		&model.SysBaseMenuParameter{},
		&model.SysAuthority{},
		&model.SysAuthorityMenu{},
		&model.SysAuthorityBtn{},
	); err != nil {
		t.Fatalf("迁移测试数据库失败: %v", err)
	}

	global.GVA_DB = db
	global.GVA_DBList = map[string]*gorm.DB{}
}

func normalizeGeneratedRecordIDs(t *testing.T, packageName string, structName string, abbreviation string) {
	t.Helper()

	statements := []string{
		"UPDATE sys_auto_code_packages SET id = rowid WHERE id IS NULL",
		"UPDATE sys_auto_code_histories SET id = rowid WHERE id IS NULL",
		"UPDATE sys_apis SET id = rowid WHERE id IS NULL",
		"UPDATE sys_base_menus SET id = rowid WHERE id IS NULL",
		"UPDATE sys_base_menu_btns SET id = rowid WHERE id IS NULL",
	}
	for _, stmt := range statements {
		if err := global.GVA_DB.Exec(stmt).Error; err != nil {
			t.Fatalf("执行 ID 归一化失败 [%s]: %v", stmt, err)
		}
	}

	var menuID uint
	if err := global.GVA_DB.Model(&model.SysBaseMenu{}).Where("name = ?", abbreviation).Pluck("id", &menuID).Error; err != nil {
		t.Fatalf("查询菜单 ID 失败: %v", err)
	}
	if menuID == 0 {
		t.Fatalf("菜单 ID 异常: %s", abbreviation)
	}
	if err := global.GVA_DB.Exec(
		"UPDATE sys_base_menu_btns SET sys_base_menu_id = ? WHERE sys_base_menu_id IS NULL OR sys_base_menu_id = 0",
		menuID,
	).Error; err != nil {
		t.Fatalf("修正菜单按钮关联失败: %v", err)
	}

	var apiIDs []uint
	if err := global.GVA_DB.Model(&model.SysApi{}).
		Where("path LIKE ?", "/"+abbreviation+"/%").
		Order("path").
		Pluck("id", &apiIDs).Error; err != nil {
		t.Fatalf("查询 API IDs 失败: %v", err)
	}
	if len(apiIDs) == 0 {
		t.Fatalf("API IDs 为空: %s", abbreviation)
	}

	var history model.SysAutoCodeHistory
	if err := global.GVA_DB.Where("package = ? AND struct_name = ?", packageName, structName).First(&history).Error; err != nil {
		t.Fatalf("查询历史记录失败: %v", err)
	}
	history.MenuID = menuID
	history.ApiIDs = apiIDs
	if err := global.GVA_DB.Save(&history).Error; err != nil {
		t.Fatalf("修正历史记录关联失败: %v", err)
	}
}

func bootstrapAutoCodePackage(t *testing.T, packageName string, template string, description string) {
	t.Helper()

	req := &request.SysAutoCodePackageCreate{
		PackageName:    packageName,
		Template:       template,
		Label:          description,
		Desc:           description,
		GenerateWeb:    true,
		GenerateServer: true,
	}

	if err := AutoCodePackage.Create(context.Background(), req); err != nil {
		t.Fatalf("创建空包骨架失败 [%s/%s]: %v", template, packageName, err)
	}

	var count int64
	if err := global.GVA_DB.Model(&model.SysAutoCodePackage{}).
		Where("package_name = ? AND template = ?", packageName, template).
		Count(&count).Error; err != nil {
		t.Fatalf("查询包记录失败: %v", err)
	}
	if count != 1 {
		t.Fatalf("包记录数量异常 [%s/%s]: %d", template, packageName, count)
	}
}

func assertAutoCodeHistoryCount(t *testing.T, packageName string, structName string, expected int64) {
	t.Helper()

	var count int64
	if err := global.GVA_DB.Model(&model.SysAutoCodeHistory{}).
		Where("package = ? AND struct_name = ?", packageName, structName).
		Count(&count).Error; err != nil {
		t.Fatalf("查询代码生成历史失败: %v", err)
	}
	if count != expected {
		t.Fatalf("代码生成历史数量异常 [%s/%s]: got=%d want=%d", packageName, structName, count, expected)
	}
}

func assertHistoryHasTemplatePrefix(t *testing.T, packageName string, structName string, expectedPrefix string) {
	t.Helper()

	var history model.SysAutoCodeHistory
	if err := global.GVA_DB.Where("package = ? AND struct_name = ?", packageName, structName).First(&history).Error; err != nil {
		t.Fatalf("查询代码生成历史失败: %v", err)
	}

	for _, target := range history.Templates {
		if strings.HasPrefix(target, expectedPrefix) {
			return
		}
	}

	t.Fatalf("历史记录中未找到以 %s 开头的模板路径: %#v", expectedPrefix, history.Templates)
}

func assertSysApiCount(t *testing.T, abbreviation string, expected int64) {
	t.Helper()

	var count int64
	if err := global.GVA_DB.Model(&model.SysApi{}).Where("path LIKE ?", "/"+abbreviation+"/%").Count(&count).Error; err != nil {
		t.Fatalf("查询 API 数量失败: %v", err)
	}
	if count != expected {
		t.Fatalf("API 数量异常 [%s]: got=%d want=%d", abbreviation, count, expected)
	}
}

func assertMenuCreated(t *testing.T, menuName string, expectedComponent string) uint {
	t.Helper()

	var menu model.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", menuName).First(&menu).Error; err != nil {
		t.Fatalf("查询菜单失败: %v", err)
	}
	if menu.Component != expectedComponent {
		t.Fatalf("菜单组件路径错误: got=%s want=%s", menu.Component, expectedComponent)
	}
	return menu.ID
}

func assertMenuButtonCount(t *testing.T, menuID uint, expected int64) {
	t.Helper()

	var count int64
	if err := global.GVA_DB.Model(&model.SysBaseMenuBtn{}).Where("sys_base_menu_id = ?", menuID).Count(&count).Error; err != nil {
		t.Fatalf("查询菜单按钮数量失败: %v", err)
	}
	if count != expected {
		t.Fatalf("菜单按钮数量异常: got=%d want=%d", count, expected)
	}
}

func assertMenuRemoved(t *testing.T, menuID uint) {
	t.Helper()

	var count int64
	if err := global.GVA_DB.Model(&model.SysBaseMenu{}).Where("id = ?", menuID).Count(&count).Error; err != nil {
		t.Fatalf("查询菜单是否删除失败: %v", err)
	}
	if count != 0 {
		t.Fatalf("菜单未删除: %d", menuID)
	}
}

func assertAutoCodeHistoryFlag(t *testing.T, historyID uint, expected int) {
	t.Helper()

	var history model.SysAutoCodeHistory
	if err := global.GVA_DB.First(&history, historyID).Error; err != nil {
		t.Fatalf("查询历史记录失败: %v", err)
	}
	if history.Flag != expected {
		t.Fatalf("历史记录状态异常: got=%d want=%d", history.Flag, expected)
	}
}

func assertFileMovedToRollbackArea(t *testing.T, root string, relativePath string) {
	t.Helper()

	originalPath := filepath.Join(root, relativePath)
	if _, err := os.Stat(originalPath); !os.IsNotExist(err) {
		t.Fatalf("回滚后原始文件仍存在: %s", originalPath)
	}

	rollbackRoot := filepath.Join(root, "rm_file")
	found := false
	_ = filepath.Walk(rollbackRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, filepath.FromSlash(relativePath)) {
			found = true
		}
		return nil
	})

	if !found {
		t.Fatalf("未在回滚目录中找到文件: %s", relativePath)
	}
}
