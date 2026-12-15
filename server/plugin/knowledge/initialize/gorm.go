package initialize

import (
	"context"
	"encoding/json"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Gorm 初始化数据库表
func Gorm(ctx context.Context) {
	// 获取数据库连接
	db := global.GVA_DB

	// 启用检索相关扩展
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		global.GVA_LOG.Error("启用pgvector扩展失败!", zap.Error(err))
	}
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm").Error; err != nil {
		global.GVA_LOG.Warn("启用pg_trgm扩展失败，将跳过三元组检索增强", zap.Error(err))
	}

	// 手动添加 embedding 列（GORM AutoMigrate 对 vector 类型支持不完善）
	addVectorColumns(db)

	// 自动迁移模型
	err := db.AutoMigrate(
		&model.KnowledgeBase{},
		&model.Document{},
		&model.Chunk{},
		&model.QaItem{},
		&model.QaQuestion{},
		&model.KnowledgeActivityLog{},
		&model.SplitterPreset{},
	)

	if err != nil {
		global.GVA_LOG.Error("知识库插件初始化数据库表失败!", zap.Error(err))
	} else {
		ensureKnowledgeBaseDefaults(db)
		removeDeprecatedKnowledgeBaseColumns(db)
		ensureKnowledgeBaseIndexes(db)
		// 初始化全文检索字段和索引
		initChunkSearchColumns(db)
		initQaSearchColumns(db)
		// 创建检索索引
		createVectorIndexes(db)
		// 初始化默认的切割器预设
		initDefaultSplitterPresets(ctx, db)
	}
}

func ensureKnowledgeBaseDefaults(db *gorm.DB) {
	if err := db.Exec(
		"UPDATE knowledge_bases SET status = 1 WHERE status IS NULL",
	).Error; err != nil {
		global.GVA_LOG.Warn("回填知识库状态失败", zap.Error(err))
	}
	if err := db.Exec(
		"UPDATE knowledge_bases SET content_type = 'document' WHERE content_type IS NULL OR content_type = ''",
	).Error; err != nil {
		global.GVA_LOG.Warn("回填知识库内容类型失败", zap.Error(err))
	}
	if err := db.Exec(
		"UPDATE knowledge_bases SET visibility_scope = 'organization' WHERE visibility_scope IS NULL OR visibility_scope = ''",
	).Error; err != nil {
		global.GVA_LOG.Warn("回填知识库可见范围失败", zap.Error(err))
	}
	if err := db.Exec(
		"UPDATE knowledge_bases SET external_enabled = FALSE WHERE external_enabled IS NULL",
	).Error; err != nil {
		global.GVA_LOG.Warn("回填知识库外部访问状态失败", zap.Error(err))
	}
}

func removeDeprecatedKnowledgeBaseColumns(db *gorm.DB) {
	if err := db.Exec(
		"ALTER TABLE knowledge_bases DROP COLUMN IF EXISTS classification",
	).Error; err != nil {
		global.GVA_LOG.Warn("删除知识库废弃字段 classification 失败", zap.Error(err))
	}
}

func ensureKnowledgeBaseIndexes(db *gorm.DB) {
	if err := db.Exec("DROP INDEX IF EXISTS idx_knowledge_bases_name").Error; err != nil {
		global.GVA_LOG.Warn("删除旧知识库名称唯一索引失败", zap.Error(err))
	}
	if err := db.Exec("DROP INDEX IF EXISTS knowledge_bases_name_key").Error; err != nil {
		global.GVA_LOG.Warn("删除旧知识库名称唯一约束索引失败", zap.Error(err))
	}
	if err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_kb_org_name
		ON knowledge_bases (org_id, name)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		global.GVA_LOG.Warn("创建知识库组织内唯一索引失败", zap.Error(err))
	}
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_kb_content_type
		ON knowledge_bases (content_type)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		global.GVA_LOG.Warn("创建知识库内容类型索引失败", zap.Error(err))
	}
}

// addVectorColumns 手动添加 vector 类型列（解决 GORM AutoMigrate 不支持 vector 类型的问题）
func addVectorColumns(db *gorm.DB) {
	// 为 kb_chunks 表添加 embedding 列
	if err := db.Exec("ALTER TABLE kb_chunks ADD COLUMN IF NOT EXISTS embedding vector(1024)").Error; err != nil {
		global.GVA_LOG.Warn("添加kb_chunks.embedding列失败（可能表不存在，将在AutoMigrate后创建）", zap.Error(err))
	}
	if err := db.Exec("ALTER TABLE kb_qa_questions ADD COLUMN IF NOT EXISTS embedding vector(1024)").Error; err != nil {
		global.GVA_LOG.Warn("添加kb_qa_questions.embedding列失败（可能表不存在，将在AutoMigrate后创建）", zap.Error(err))
	}
}

// createVectorIndexes 创建检索索引
func createVectorIndexes(db *gorm.DB) {
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_chunks_embedding ON kb_chunks USING hnsw (embedding vector_cosine_ops)").Error; err != nil {
		global.GVA_LOG.Error("创建kb_chunks向量索引失败!", zap.Error(err))
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_chunks_content_tsvector ON kb_chunks USING GIN (content_tsvector)").Error; err != nil {
		global.GVA_LOG.Error("创建kb_chunks全文检索索引失败!", zap.Error(err))
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_chunks_content_trgm ON kb_chunks USING GIN (content gin_trgm_ops)").Error; err != nil {
		global.GVA_LOG.Warn("创建kb_chunks三元组索引失败，将跳过关键词增强", zap.Error(err))
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_qa_questions_embedding ON kb_qa_questions USING hnsw (embedding vector_cosine_ops)").Error; err != nil {
		global.GVA_LOG.Error("创建kb_qa_questions向量索引失败!", zap.Error(err))
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_qa_questions_tsvector ON kb_qa_questions USING GIN (question_tsvector)").Error; err != nil {
		global.GVA_LOG.Error("创建kb_qa_questions全文检索索引失败!", zap.Error(err))
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_kb_qa_questions_question_trgm ON kb_qa_questions USING GIN (question gin_trgm_ops)").Error; err != nil {
		global.GVA_LOG.Warn("创建kb_qa_questions三元组索引失败，将跳过关键词增强", zap.Error(err))
	}
	if err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_kb_qa_items_unique_question
		ON kb_qa_items (knowledge_base_id, standard_question_normalized)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		global.GVA_LOG.Warn("创建kb_qa_items唯一索引失败", zap.Error(err))
	}
	if err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_kb_qa_questions_unique
		ON kb_qa_questions (qa_item_id, question_normalized)
		WHERE deleted_at IS NULL
	`).Error; err != nil {
		global.GVA_LOG.Warn("创建kb_qa_questions唯一索引失败", zap.Error(err))
	}
}

// initDefaultSplitterPresets 初始化默认的切割器预设配置
func initDefaultSplitterPresets(_ context.Context, db *gorm.DB) {
	// 检查是否已经有系统预设
	var count int64
	db.Model(&model.SplitterPreset{}).Where("is_system = ?", true).Count(&count)
	if count > 0 {
		// 已有系统预设，跳过初始化
		return
	}

	// 定义默认预设配置
	presets := []struct {
		Type        string
		Name        string
		Description string
		ChunkSize   int
		OverlapSize int
		Separators  []string
		Recommended []string
	}{
		{
			Type:        model.SplitterTypeRecursive,
			Name:        "小文档精确切割",
			Description: "适用于短文档、FAQ，提供更精确的切割",
			ChunkSize:   500,
			OverlapSize: 100,
			Separators:  []string{"\n\n", "\n", "。", "！", "？", "，", " "},
			Recommended: []string{".txt", ".md"},
		},
		{
			Type:        model.SplitterTypeRecursive,
			Name:        "标准文档切割",
			Description: "适用于通用文档，平衡性能和效果",
			ChunkSize:   1000,
			OverlapSize: 200,
			Separators:  []string{"\n\n", "\n", "。", "！", "？", "，", " "},
			Recommended: []string{".txt", ".md", ".pdf", ".doc", ".docx"},
		},
		{
			Type:        model.SplitterTypeRecursive,
			Name:        "长文档切割",
			Description: "适用于长篇文档、报告，保持更多上下文",
			ChunkSize:   2000,
			OverlapSize: 400,
			Separators:  []string{"\n\n", "\n", "。", "！", "？", "，", " "},
			Recommended: []string{".pdf", ".doc", ".docx"},
		},
		{
			Type:        model.SplitterTypeMarkdown,
			Name:        "Markdown结构化切割",
			Description: "基于标题层级切割，适用于结构化文档",
			ChunkSize:   0, // Markdown切割不使用固定大小
			OverlapSize: 0,
			Separators:  []string{},
			Recommended: []string{".md", ".markdown"},
		},
		{
			Type:        model.SplitterTypeSemantic,
			Name:        "语义智能切割",
			Description: "基于语义相似度切割，适用于连续性内容",
			ChunkSize:   1000,
			OverlapSize: 200,
			Separators:  []string{"\n\n", "\n", "。", "！", "？", "，"},
			Recommended: []string{".txt", ".md"},
		},
	}

	// 创建预设记录
	for _, preset := range presets {
		// 序列化分隔符
		separatorsJson, _ := json.Marshal(preset.Separators)
		recommendedJson, _ := json.Marshal(preset.Recommended)

		splitterPreset := model.SplitterPreset{
			Type:        preset.Type,
			Name:        preset.Name,
			Description: preset.Description,
			ChunkSize:   preset.ChunkSize,
			OverlapSize: preset.OverlapSize,
			Separators:  string(separatorsJson),
			Recommended: string(recommendedJson),
			IsSystem:    true,
			IsActive:    true,
		}

		if err := db.Create(&splitterPreset).Error; err != nil {
			global.GVA_LOG.Error("创建默认切割器预设失败",
				zap.String("name", preset.Name),
				zap.Error(err))
		}
	}

}

func initChunkSearchColumns(db *gorm.DB) {
	if err := db.Exec(`ALTER TABLE kb_chunks ADD COLUMN IF NOT EXISTS content_tsvector tsvector`).Error; err != nil {
		global.GVA_LOG.Error("添加kb_chunks.content_tsvector列失败", zap.Error(err))
		return
	}

	if err := db.Exec(`
		CREATE OR REPLACE FUNCTION kb_chunks_tsvector_update() RETURNS trigger AS $$
		BEGIN
			NEW.content_tsvector := to_tsvector('simple', COALESCE(NEW.content, ''));
			RETURN NEW;
		END
		$$ LANGUAGE plpgsql;
	`).Error; err != nil {
		global.GVA_LOG.Error("创建kb_chunks全文检索触发函数失败", zap.Error(err))
		return
	}

	if err := db.Exec(`
		DROP TRIGGER IF EXISTS kb_chunks_tsvector_update_trigger ON kb_chunks;
		CREATE TRIGGER kb_chunks_tsvector_update_trigger
		BEFORE INSERT OR UPDATE OF content ON kb_chunks
		FOR EACH ROW EXECUTE FUNCTION kb_chunks_tsvector_update();
	`).Error; err != nil {
		global.GVA_LOG.Error("创建kb_chunks全文检索触发器失败", zap.Error(err))
		return
	}

	if err := db.Exec(`UPDATE kb_chunks SET content_tsvector = to_tsvector('simple', COALESCE(content, '')) WHERE content_tsvector IS NULL`).Error; err != nil {
		global.GVA_LOG.Error("回填kb_chunks全文检索向量失败", zap.Error(err))
	}
}

func initQaSearchColumns(db *gorm.DB) {
	if err := db.Exec(`ALTER TABLE kb_qa_questions ADD COLUMN IF NOT EXISTS question_tsvector tsvector`).Error; err != nil {
		global.GVA_LOG.Error("添加kb_qa_questions.question_tsvector列失败", zap.Error(err))
		return
	}

	if err := db.Exec(`
		CREATE OR REPLACE FUNCTION kb_qa_questions_tsvector_update() RETURNS trigger AS $$
		BEGIN
			NEW.question_tsvector := to_tsvector('simple', COALESCE(NEW.question, ''));
			RETURN NEW;
		END
		$$ LANGUAGE plpgsql;
	`).Error; err != nil {
		global.GVA_LOG.Error("创建kb_qa_questions全文检索触发函数失败", zap.Error(err))
		return
	}

	if err := db.Exec(`
		DROP TRIGGER IF EXISTS kb_qa_questions_tsvector_update_trigger ON kb_qa_questions;
		CREATE TRIGGER kb_qa_questions_tsvector_update_trigger
		BEFORE INSERT OR UPDATE OF question ON kb_qa_questions
		FOR EACH ROW EXECUTE FUNCTION kb_qa_questions_tsvector_update();
	`).Error; err != nil {
		global.GVA_LOG.Error("创建kb_qa_questions全文检索触发器失败", zap.Error(err))
		return
	}

	if err := db.Exec(`UPDATE kb_qa_questions SET question_tsvector = to_tsvector('simple', COALESCE(question, '')) WHERE question_tsvector IS NULL`).Error; err != nil {
		global.GVA_LOG.Error("回填kb_qa_questions全文检索向量失败", zap.Error(err))
	}
}
