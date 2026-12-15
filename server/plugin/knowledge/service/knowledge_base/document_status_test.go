package knowledge_base

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"gorm.io/gorm"
)

func TestMarkDocumentReprocessingCreatesActiveLease(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE kb_documents (
			id INTEGER PRIMARY KEY,
			process_status INTEGER NOT NULL,
			error_message TEXT NOT NULL DEFAULT '',
			claimed_by TEXT NOT NULL DEFAULT '',
			claimed_at DATETIME NULL,
			created_at DATETIME NULL,
			updated_at DATETIME NULL,
			deleted_at DATETIME NULL
		)
	`).Error; err != nil {
		t.Fatalf("create document table: %v", err)
	}
	if err := db.Exec(
		"INSERT INTO kb_documents (id, process_status, error_message) VALUES (?, ?, ?)",
		1,
		model.ImportProcessStatusFailed,
		"old failure",
	).Error; err != nil {
		t.Fatalf("insert document: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	startedAt := time.Now().Add(-time.Second)
	if err := markDocumentReprocessing(1); err != nil {
		t.Fatalf("mark document reprocessing: %v", err)
	}

	var state struct {
		ProcessStatus int
		ErrorMessage  string
		ClaimedBy     string
		ClaimedAt     *time.Time
	}
	if err := db.Table("kb_documents").Where("id = ?", 1).Scan(&state).Error; err != nil {
		t.Fatalf("read document state: %v", err)
	}
	if state.ProcessStatus != model.ImportProcessStatusImporting {
		t.Fatalf("process status = %d, want importing", state.ProcessStatus)
	}
	if state.ErrorMessage != "" {
		t.Fatalf("error message = %q, want empty", state.ErrorMessage)
	}
	if state.ClaimedBy != processInstanceID {
		t.Fatalf("claimed by = %q, want %q", state.ClaimedBy, processInstanceID)
	}
	if state.ClaimedAt == nil || state.ClaimedAt.Before(startedAt) {
		t.Fatalf("claimed at = %v, want active lease", state.ClaimedAt)
	}

	if err := markDocumentReprocessing(1); err == nil {
		t.Fatal("duplicate reprocess should be rejected while the document is leased")
	}
	(&DocumentService{}).recoverInterruptedDocuments()
	assertDocumentState(t, db, 1, model.ImportProcessStatusImporting, "", processInstanceID)
}

func TestDocumentTerminalStatePersistsAndClearsProcessingError(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE kb_documents (
			id INTEGER PRIMARY KEY,
			process_status INTEGER NOT NULL,
			error_message TEXT NOT NULL DEFAULT '',
			claimed_by TEXT NOT NULL DEFAULT '',
			claimed_at DATETIME NULL,
			created_at DATETIME NULL,
			updated_at DATETIME NULL,
			deleted_at DATETIME NULL
		)
	`).Error; err != nil {
		t.Fatalf("create document table: %v", err)
	}
	if err := db.Exec(
		"INSERT INTO kb_documents (id, process_status, claimed_by, claimed_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
		1,
		model.ImportProcessStatusImporting,
		"worker-1",
	).Error; err != nil {
		t.Fatalf("insert document: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	failDocument(1, "429 Too Many Requests")
	assertDocumentState(t, db, 1, model.ImportProcessStatusFailed, "429 Too Many Requests", "")

	if err := finishDocument(1, model.ImportProcessStatusCompleted); err != nil {
		t.Fatalf("finish document: %v", err)
	}
	assertDocumentState(t, db, 1, model.ImportProcessStatusCompleted, "", "")
}

func assertDocumentState(t *testing.T, db *gorm.DB, id uint, status int, message, claimedBy string) {
	t.Helper()
	var state struct {
		ProcessStatus int
		ErrorMessage  string
		ClaimedBy     string
	}
	if err := db.Table("kb_documents").Where("id = ?", id).Scan(&state).Error; err != nil {
		t.Fatalf("read document state: %v", err)
	}
	if state.ProcessStatus != status || state.ErrorMessage != message || state.ClaimedBy != claimedBy {
		t.Fatalf("document state = %#v, want status=%d error=%q claimedBy=%q", state, status, message, claimedBy)
	}
}
