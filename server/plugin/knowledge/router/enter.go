package router

type RouterGroup struct {
	KnowledgeBaseRouter
	DocumentRouter
	ChunkRouter
	QaRouter
	KnowledgeLogRouter
}

var RouterGroupApp = new(RouterGroup)
