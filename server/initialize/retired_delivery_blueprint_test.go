package initialize

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"testing"
)

func retirementDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	statements := []string{
		"CREATE TABLE sys_base_menus (id INTEGER PRIMARY KEY, name TEXT, component TEXT)",
		"INSERT INTO sys_base_menus VALUES (1,'DeliveryBlueprint',''), (2,'DeliveryBlueprintProjects','plugins/delivery-blueprint/pages/project-list-page.tsx'), (3,'Agent','plugins/agent/page.tsx')",
		"CREATE TABLE sys_authority_menus (sys_base_menu_id INTEGER)",
		"CREATE TABLE sys_authority_btns (sys_menu_id INTEGER)",
		"CREATE TABLE sys_base_menu_parameters (sys_base_menu_id INTEGER)",
		"CREATE TABLE sys_base_menu_btns (sys_base_menu_id INTEGER)",
		"CREATE TABLE sys_authorities (id INTEGER, default_router TEXT)",
		"INSERT INTO sys_authorities VALUES (1,'DeliveryBlueprintProjects'), (2,'Agent')",
		"CREATE TABLE sys_apis (id INTEGER, path TEXT)",
		"INSERT INTO sys_apis VALUES (1,'/deliveryBlueprint/createDeliveryProject'), (2,'/agent/list'), (3,'/deliveryBlueprintOther/list')",
		"CREATE TABLE casbin_rule (id INTEGER, v1 TEXT)",
		"INSERT INTO casbin_rule VALUES (1,'/deliveryBlueprint/createDeliveryProject'), (2,'/agent/list')",
		"CREATE TABLE delivery_projects (id INTEGER, title TEXT)",
		"INSERT INTO delivery_projects VALUES (1,'historical project')",
	}
	for _, q := range statements {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"sys_authority_menus", "sys_authority_btns", "sys_base_menu_parameters", "sys_base_menu_btns"} {
		if err := db.Exec("INSERT INTO " + table + " VALUES (2), (3)").Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestRetireDeliveryBlueprintPreservesDataAndIsIdempotent(t *testing.T) {
	db := retirementDB(t)
	for i := 0; i < 2; i++ {
		if err := retireDeliveryBlueprint(db); err != nil {
			t.Fatal(err)
		}
	}
	for table, want := range map[string]int64{"sys_base_menus": 1, "sys_authority_menus": 1, "sys_authority_btns": 1, "sys_base_menu_parameters": 1, "sys_base_menu_btns": 1, "sys_apis": 2, "casbin_rule": 1, "delivery_projects": 1} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Errorf("%s count = %d, want %d", table, count, want)
		}
	}
	var routes []string
	if err := db.Table("sys_authorities").Order("id").Pluck("default_router", &routes).Error; err != nil {
		t.Fatal(err)
	}
	if len(routes) != 2 || routes[0] != "dashboard" || routes[1] != "Agent" {
		t.Fatalf("routes: %v", routes)
	}
}

func TestRetireDeliveryBlueprintRollsBackOnFailure(t *testing.T) {
	db := retirementDB(t)
	if err := db.Exec("CREATE TRIGGER fail_retirement BEFORE DELETE ON sys_apis BEGIN SELECT RAISE(ABORT, 'test failure'); END").Error; err != nil {
		t.Fatal(err)
	}
	if err := retireDeliveryBlueprint(db); err == nil {
		t.Fatal("expected failure")
	}
	for table, want := range map[string]int64{"sys_base_menus": 3, "sys_authority_menus": 2} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Fatalf("%s not rolled back: %d", table, count)
		}
	}
}

func TestRetireDeliveryBlueprintWithoutDatabase(t *testing.T) {
	if err := retireDeliveryBlueprint(nil); err != nil {
		t.Fatal(err)
	}
}
