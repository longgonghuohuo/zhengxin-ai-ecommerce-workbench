package api

type ApiGroup struct {
	AiImageApi
	AiVideoApi
	PromptTemplateApi
	PromptDictApi
	SubjectApi
	SchemeApi
}

var ApiGroupApp = new(ApiGroup)
