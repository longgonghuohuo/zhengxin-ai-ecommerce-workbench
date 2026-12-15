package model

import "time"

// CategoryMigration records the once-only classification change and its prior values.
// It contains identifiers/category assignments only, never prompts or skill contents.
type CategoryMigration struct {
	Version   string    `json:"version" gorm:"column:version;size:64;primaryKey;comment:迁移版本"`
	CreatedAt time.Time `json:"CreatedAt" gorm:"column:created_at;comment:执行时间"`
	Snapshot  string    `json:"snapshot" gorm:"column:snapshot;type:text;not null;comment:分类变更前后审计快照"`
}

func (CategoryMigration) TableName() string { return "agent_category_migrations" }
