-- 创建切割器预设配置表的数据库迁移脚本

-- 创建切割器预设表
CREATE TABLE IF NOT EXISTS kb_splitter_presets (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    type VARCHAR(20) NOT NULL COMMENT '切割器类型',
    name VARCHAR(50) NOT NULL COMMENT '预设名称',
    description VARCHAR(255) COMMENT '描述',
    chunk_size INT NOT NULL COMMENT '块大小',
    overlap_size INT NOT NULL COMMENT '重叠大小',
    separators TEXT COMMENT '分隔符 (JSON格式)',
    recommended TEXT COMMENT '推荐文档类型 (JSON格式)',
    is_system BOOLEAN DEFAULT FALSE COMMENT '是否为系统预设',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    INDEX idx_kb_splitter_presets_deleted_at (deleted_at),
    INDEX idx_kb_splitter_presets_type (type),
    INDEX idx_kb_splitter_presets_is_system (is_system),
    INDEX idx_kb_splitter_presets_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;