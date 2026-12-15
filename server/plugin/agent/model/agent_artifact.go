package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AgentArtifact Claude 式 artifact 的「版本栈」存储。
//
// 设计：append-only —— 同一个 artifact(业务标识 ArtifactID)每被 create/update/rewrite 一次，
// 就 INSERT 一条新行(Version 递增)，绝不原地改旧行。当前版本 = 该 ArtifactID 下最大 Version。
// 仿 Vercel ai-chatbot 的 Document(id, createdAt) 复合主键版本模型，便于版本切换/对比/回溯。
//
// 完整内容存在这里(Content)，对话消息里只落一条「指针」分片(artifactId+version)；
// 这样历史还原时正文不被大段内容污染，前端按指针向本表取内容。
type AgentArtifact struct {
	ID        uuid.UUID      `json:"id" gorm:"primarykey;type:uuid;column:id;comment:行ID(每个版本一行);"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	// ArtifactID 业务标识：同一 artifact 的多个版本共享同一个 ArtifactID。
	ArtifactID uuid.UUID `json:"artifactID" gorm:"type:uuid;column:artifact_id;uniqueIndex:idx_agent_artifact_ver,priority:1;comment:artifact业务标识(多版本共享);"`
	Version    int       `json:"version" gorm:"column:version;uniqueIndex:idx_agent_artifact_ver,priority:2;comment:版本号(从1递增);"`
	SessionID  *uuid.UUID `json:"sessionID" gorm:"type:uuid;column:session_id;index;comment:所属会话;"`
	MessageID  *uuid.UUID `json:"messageID" gorm:"type:uuid;column:message_id;comment:产生该版本的助手消息(可空);"`
	// Type 内容类型(MIME 风格)：text/html、application/vnd.react、application/vnd.mermaid、
	// image/svg+xml、text/markdown、application/vnd.code。
	Type      string `json:"type" gorm:"column:type;comment:内容类型;"`
	Language  string `json:"language" gorm:"column:language;comment:代码语言(可空,type=application/vnd.code 时用);"`
	Title     string `json:"title" gorm:"column:title;comment:标题;"`
	Content   string `json:"content" gorm:"column:content;type:text;comment:本版本完整内容;"`
	Command   string `json:"command" gorm:"column:command;comment:产生该版本的命令(create/update/rewrite);"`
	CreatedBy *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者;"`
}

// TableName 自定义表名 agent_artifacts
func (AgentArtifact) TableName() string {
	return "agent_artifacts"
}

// AgentArtifactShare artifact 的对外分享(发布)记录，按 artifact_id 粒度(一个 artifact 一条)。
// 发布生成 Token，公开页按 Token 取当前版本渲染；取消发布置 Active=false(行保留，便于复用 Token)。
type AgentArtifactShare struct {
	ID         uuid.UUID `json:"id" gorm:"primarykey;type:uuid;column:id;"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	ArtifactID uuid.UUID `json:"artifactID" gorm:"type:uuid;column:artifact_id;uniqueIndex;comment:artifact业务标识;"`
	Token      string    `json:"token" gorm:"column:token;type:varchar(64);uniqueIndex;comment:公开访问令牌;"`
	CreatedBy  *uint     `json:"createdBy" gorm:"column:created_by;comment:发布者;"`
	Active     bool      `json:"active" gorm:"column:active;default:true;comment:是否在分享中;"`
}

// TableName 自定义表名 agent_artifact_share
func (AgentArtifactShare) TableName() string {
	return "agent_artifact_share"
}
