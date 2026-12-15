package router

type RouterGroup struct {
	AiImageRouter
	AiVideoRouter
	PromptTemplateRouter
	PromptDictRouter
	SubjectRouter
	SchemeRouter
}

var RouterGroupApp = new(RouterGroup)
