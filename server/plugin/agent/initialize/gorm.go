package initialize

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/catalog"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		model.AgentCategory{},
		model.CategoryMigration{},
		model.Agent{},
		model.AgentSession{},
		model.AgentSessionShare{},
		model.AgentShare{},
		model.AgentMessage{},
		model.AgentArtifact{},
		model.AgentArtifactShare{},
		model.AgentArtifactAnnotation{},
		model.AgentKnowledge{},
		model.AgentMcpServer{},
		model.AgentApiKey{},
		model.AgentTag{},
		model.AgentTagRelation{},
		model.AgentOrgGrant{},
		model.AgentMemberGrant{},
		model.AgentSkill{},
		model.Project{},
		model.ProjectKnowledge{},
		model.ProjectMemory{},
		model.UserMemory{},
		model.AgentScheduledTask{},
		model.AgentScheduledTaskRun{},
		model.PromptOptimizeTemplate{},
		model.PromptOptimizeFavorite{},
		model.AgentFeishuBot{},
		model.AgentWecomBot{},
	)
	if err != nil {
		err = errors.Wrap(err, "注册表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}
	if err = seedAgentCategories(ctx); err != nil {
		zap.L().Error("初始化智能体分类失败", zap.Error(err))
		return
	}

	if err = agentService.MigrateSceneCategories(ctx, global.GVA_DB); err != nil {
		zap.L().Error("迁移首页场景分类失败，事务已回滚", zap.Error(err))
		message := err.Error()
		go func() {
			notify.Send(notify.SendInput{Title: "首页分类迁移失败", Content: message, Level: notify.LevelError,
				DedupKey: "home-scene-category-migration-v1", DedupWindowSec: 3600})
		}()
		return
	}

	if err = migratePostgresUUIDColumns(ctx); err != nil {
		zap.L().Error("迁移Agent UUID列失败", zap.Error(err))
		return
	}

	if err = global.GVA_DB.WithContext(ctx).Exec(
		"UPDATE agents SET visibility_scope = 'organization' WHERE visibility_scope IS NULL OR visibility_scope = ''",
	).Error; err != nil {
		zap.L().Warn("回填Agent可见范围失败", zap.Error(err))
	}
	if global.GVA_CONFIG.System.DbType != "pgsql" {
		return
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		UPDATE agent_sessions AS s
		SET tenant_id = u.tenant_id,
		    org_id = u.org_id
		FROM sys_users AS u
		WHERE s.created_by = u.id
		  AND s.is_anonymous = false
		  AND s.tenant_id IS NULL
	`).Error; err != nil {
		zap.L().Warn("回填会话企业租户失败", zap.Error(err))
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		UPDATE agent_session_share AS sh
		SET tenant_id = s.tenant_id
		FROM agent_sessions AS s
		WHERE sh.session_id = s.session_id
		  AND sh.tenant_id IS NULL
	`).Error; err != nil {
		zap.L().Warn("回填会话分享企业租户失败", zap.Error(err))
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		UPDATE agent_scheduled_tasks AS t
		SET tenant_id = u.tenant_id,
		    org_id = u.org_id
		FROM sys_users AS u
		WHERE t.created_by = u.id
		  AND t.tenant_id = 0
	`).Error; err != nil {
		zap.L().Warn("回填定时任务企业租户失败", zap.Error(err))
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		UPDATE agent_scheduled_tasks
		SET work_dir = '/home/gem/tenants/' || tenant_id || '/scheduled/task-' || id
		WHERE tenant_id > 0
		  AND work_dir NOT LIKE '/home/gem/tenants/' || tenant_id || '/%'
	`).Error; err != nil {
		zap.L().Warn("迁移定时任务企业沙箱目录失败", zap.Error(err))
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		UPDATE agent_user_memory AS m
		SET tenant_id = u.tenant_id,
		    org_id = u.org_id
		FROM sys_users AS u
		WHERE m.user_id = u.id
		  AND m.tenant_id = 0
	`).Error; err != nil {
		zap.L().Warn("回填用户记忆企业租户失败", zap.Error(err))
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		DELETE FROM agent_user_memory AS older
		USING agent_user_memory AS newer
		WHERE older.tenant_id = newer.tenant_id
		  AND older.user_id = newer.user_id
		  AND older.id < newer.id
	`).Error; err != nil {
		zap.L().Warn("清理重复企业用户记忆失败", zap.Error(err))
		return
	}
	if err = global.GVA_DB.WithContext(ctx).Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_user_memory_tenant_user
		ON agent_user_memory (tenant_id, user_id)
	`).Error; err != nil {
		zap.L().Warn("创建企业用户记忆唯一索引失败", zap.Error(err))
	}
}

func seedAgentCategories(ctx context.Context) error {
	manifest, err := catalog.Load()
	if err != nil {
		return fmt.Errorf("读取场景分类清单失败: %w", err)
	}
	defaults := make([]model.AgentCategory, 0, len(manifest.Categories))
	for _, def := range manifest.Categories {
		defaults = append(defaults, model.AgentCategory{Key: def.Key, Name: def.Name, Description: def.Description, Icon: def.Icon, Tone: def.Tone, SortOrder: def.SortOrder, Status: 1})
	}
	for i := range defaults {
		category := defaults[i]
		if err := global.GVA_DB.WithContext(ctx).
			Unscoped().
			Where("key = ?", category.Key).
			FirstOrCreate(&category).Error; err != nil {
			return fmt.Errorf("初始化分类 %s 失败: %w", category.Key, err)
		}
	}
	return nil
}

type uuidColumnMigration struct {
	table            string
	column           string
	allowBlankAsNull bool
}

func migratePostgresUUIDColumns(ctx context.Context) error {
	if global.GVA_CONFIG.System.DbType != "pgsql" {
		return nil
	}

	migrations := []uuidColumnMigration{
		{table: "agents", column: "uuid"},
		{table: "agent_sessions", column: "session_id"},
		{table: "agent_sessions", column: "agent_uuid", allowBlankAsNull: true},
		{table: "agent_session_share", column: "session_id"},
		{table: "agent_message", column: "message_id"},
		{table: "agent_message", column: "session_id"},
	}

	for _, migration := range migrations {
		dataType, err := getColumnDataType(ctx, migration.table, migration.column)
		if err != nil {
			return err
		}
		if dataType == "" || dataType == "uuid" {
			continue
		}

		if err := validateUUIDColumnData(ctx, migration); err != nil {
			return err
		}

		alterSQL := fmt.Sprintf(
			"ALTER TABLE %s ALTER COLUMN %s TYPE uuid USING NULLIF(%s::text, '')::uuid",
			migration.table,
			migration.column,
			migration.column,
		)
		if err := global.GVA_DB.WithContext(ctx).Exec(alterSQL).Error; err != nil {
			return fmt.Errorf("迁移 %s.%s 为 uuid 失败: %w", migration.table, migration.column, err)
		}
	}

	return nil
}

func getColumnDataType(ctx context.Context, tableName string, columnName string) (string, error) {
	row := global.GVA_DB.WithContext(ctx).Raw(`
		SELECT data_type
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = ?
		  AND column_name = ?
	`, tableName, columnName).Row()

	var dataType string
	if err := row.Scan(&dataType); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("读取 %s.%s 列类型失败: %w", tableName, columnName, err)
	}

	return dataType, nil
}

func validateUUIDColumnData(ctx context.Context, migration uuidColumnMigration) error {
	const uuidPattern = "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"

	var invalidCount int64
	var query string

	if migration.allowBlankAsNull {
		query = fmt.Sprintf(`
			SELECT COUNT(1)
			FROM %s
			WHERE %s IS NOT NULL
			  AND NULLIF(%s::text, '') IS NOT NULL
			  AND NOT (%s::text ~* ?)
		`, migration.table, migration.column, migration.column, migration.column)
	} else {
		query = fmt.Sprintf(`
			SELECT COUNT(1)
			FROM %s
			WHERE %s IS NULL
			   OR NULLIF(%s::text, '') IS NULL
			   OR NOT (%s::text ~* ?)
		`, migration.table, migration.column, migration.column, migration.column)
	}

	if err := global.GVA_DB.WithContext(ctx).Raw(query, uuidPattern).Scan(&invalidCount).Error; err != nil {
		return fmt.Errorf("校验 %s.%s UUID 数据失败: %w", migration.table, migration.column, err)
	}

	if invalidCount > 0 {
		return fmt.Errorf("%s.%s 存在 %d 条非 UUID 数据，请先清洗后再启动迁移", migration.table, migration.column, invalidCount)
	}

	return nil
}
