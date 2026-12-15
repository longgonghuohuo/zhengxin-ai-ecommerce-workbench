package initialize

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// setupDB 起一个内存库并把 global.GVA_DB / GVA_LOG 换掉，用完还原。
//
// 这几个测试存在的理由：Menu() 只在真实启动时才会跑，而本地无法在不打扰开发环境的前提下
// 启第二个后端验证（配置文件受保护、Asynq 会抢同一套 Redis 队列）。
// 把「菜单落库」这件事钉进测试，就不必靠一次手工启动来证明它。
func setupDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.SysBaseMenu{}, &model.SysAuthority{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}

	prevDB, prevLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = prevDB, prevLog
	})

	// 超管角色。Menu() 找不到 888 时只会 warn，不会失败，所以必须显式种进去，
	// 否则授权断言会变成永远通不过却看不出原因。
	if err := db.Create(&model.SysAuthority{AuthorityId: 888, AuthorityName: "超级管理员"}).Error; err != nil {
		t.Fatalf("种超管角色失败: %v", err)
	}
	return db
}

func fetchMenu(t *testing.T, db *gorm.DB) model.SysBaseMenu {
	t.Helper()
	var menu model.SysBaseMenu
	if err := db.Where("name = ?", menuName).First(&menu).Error; err != nil {
		t.Fatalf("菜单 %s 没有落库: %v", menuName, err)
	}
	return menu
}

// 菜单必须真的写进 sys_base_menus，且带上 blank 布局 —— 少了 layout_mode，
// 这页会被塞进 MainLayout 里渲染，整屏设计当场错版。
func TestMenuWritesRowWithBlankLayout(t *testing.T) {
	db := setupDB(t)

	Menu(context.Background())

	menu := fetchMenu(t, db)
	if menu.Path != "aiOrgSandbox" {
		t.Errorf("path = %q, want aiOrgSandbox", menu.Path)
	}
	if menu.Component != "plugins/ai-org-sandbox/pages/ai-org-sandbox-page.tsx" {
		t.Errorf("component = %q，与前端页面实际路径不符（写错不会报错，只会静默渲染空白页）", menu.Component)
	}
	if menu.LayoutMode != "blank" {
		t.Errorf("layoutMode = %q, want blank", menu.LayoutMode)
	}
	if menu.ParentId != 0 {
		t.Errorf("parentId = %d, want 0（一级菜单）", menu.ParentId)
	}
	if menu.Hidden {
		t.Error("hidden = true，菜单不会出现在侧边栏")
	}
}

// 光写菜单不补 sys_authority_menus，超管侧边栏里同样看不到。
func TestMenuGrantsSuperAdmin(t *testing.T) {
	db := setupDB(t)

	Menu(context.Background())

	menu := fetchMenu(t, db)
	var auth model.SysAuthority
	if err := db.Where("authority_id = ?", 888).First(&auth).Error; err != nil {
		t.Fatalf("查超管角色失败: %v", err)
	}
	var granted []model.SysBaseMenu
	if err := db.Model(&auth).Association("SysBaseMenus").Find(&granted); err != nil {
		t.Fatalf("查授权失败: %v", err)
	}
	for _, m := range granted {
		if m.ID == menu.ID {
			return
		}
	}
	t.Fatalf("超管 888 没有被授予菜单 %s", menuName)
}

// 每次启动都会重跑 Menu()。重复注册不能产生第二行，也不能重复挂授权。
func TestMenuIsIdempotent(t *testing.T) {
	db := setupDB(t)

	Menu(context.Background())
	Menu(context.Background())

	var count int64
	if err := db.Model(&model.SysBaseMenu{}).Where("name = ?", menuName).Count(&count).Error; err != nil {
		t.Fatalf("计数失败: %v", err)
	}
	if count != 1 {
		t.Fatalf("菜单行数 = %d, want 1（重复启动把菜单写重了）", count)
	}

	var auth model.SysAuthority
	if err := db.Where("authority_id = ?", 888).First(&auth).Error; err != nil {
		t.Fatalf("查超管角色失败: %v", err)
	}
	links := db.Model(&auth).Association("SysBaseMenus").Count()
	if links != 1 {
		t.Fatalf("授权行数 = %d, want 1", links)
	}
}

// 字段所有权：后台编排归管理员，插件只同步自己持有的结构性字段。
// 这条规则踩过 —— 此前插件每次启动都把标题图标排序刷回硬编码值，
// 管理员在后台拖好的位置一发布就跳回去。
func TestMenuKeepsAdminEdits(t *testing.T) {
	db := setupDB(t)

	// 模拟管理员在后台改过的菜单：换了标题图标、挪了位置、调了排序
	existing := model.SysBaseMenu{
		ParentId:  7,
		Path:      "oldPath",
		Name:      menuName,
		Hidden:    true,
		Component: "plugins/ai-org-sandbox/pages/old-page.tsx",
		Sort:      99,
		Meta:      model.Meta{Title: "管理员改过的标题", Icon: "custom-icon"},
	}
	existing.ID = 1001
	if err := db.Create(&existing).Error; err != nil {
		t.Fatalf("种既有菜单失败: %v", err)
	}

	Menu(context.Background())

	menu := fetchMenu(t, db)
	if menu.ID != existing.ID {
		t.Fatalf("菜单被重建成了新行 (id %d → %d)，管理员的编排会丢", existing.ID, menu.ID)
	}
	// 插件持有的：必须同步回来
	if menu.Component != "plugins/ai-org-sandbox/pages/ai-org-sandbox-page.tsx" {
		t.Errorf("component 没有被同步: %q", menu.Component)
	}
	if menu.Path != "aiOrgSandbox" {
		t.Errorf("path 没有被同步: %q", menu.Path)
	}
	if menu.LayoutMode != "blank" {
		t.Errorf("layoutMode 没有被同步: %q", menu.LayoutMode)
	}
	if menu.ParentId != 0 {
		t.Errorf("parentId 没有被同步: %d", menu.ParentId)
	}
	// 管理员持有的：一律不许回写
	if menu.Title != "管理员改过的标题" {
		t.Errorf("标题被插件覆盖成了 %q", menu.Title)
	}
	if menu.Icon != "custom-icon" {
		t.Errorf("图标被插件覆盖成了 %q", menu.Icon)
	}
	if menu.Sort != 99 {
		t.Errorf("排序被插件覆盖成了 %d（管理员拖好的位置会跳回去）", menu.Sort)
	}
}
