package initialize

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestMigrationReplacesLegacyTenantUniqueIndex(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE annotation_agent_profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime,
		tenant_id integer NOT NULL, org_id integer NOT NULL, managed_agent_uuid text NOT NULL,
		source_agent_uuid text NOT NULL, stable_version_id integer, gray_version_id integer,
		created_by integer NOT NULL, updated_by integer, activated_at datetime NOT NULL, disabled_at datetime
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE UNIQUE INDEX idx_annotation_agent_profiles_tenant_id ON annotation_agent_profiles(tenant_id)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateAnnotationAgentSchema(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Raw(`PRAGMA index_list('annotation_agent_profiles')`).Rows()
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	foundNonUnique := false
	for rows.Next() {
		var sequence, unique, partial int
		var name, origin string
		if err := rows.Scan(&sequence, &name, &unique, &origin, &partial); err != nil {
			t.Fatal(err)
		}
		if name == legacyTenantUniqueIndex && unique == 0 {
			foundNonUnique = true
		}
	}
	if !foundNonUnique {
		t.Fatal("tenant index was not recreated as a non-unique index")
	}
}
