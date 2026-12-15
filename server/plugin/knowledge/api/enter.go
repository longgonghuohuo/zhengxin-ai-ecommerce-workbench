package api

type ApiGroup struct {
	KnowledgeBaseApi
	DocumentApi
	ChunkApi
	QaApi
	KnowledgeLogApi
}

var ApiGroupApp = new(ApiGroup)
