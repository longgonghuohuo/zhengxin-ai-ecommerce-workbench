package api

var Api = new(apiGroup)

type apiGroup struct {
	ProductAnalysis ProductAnalysisAPI
}
