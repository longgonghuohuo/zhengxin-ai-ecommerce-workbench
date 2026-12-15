package response

type KnowledgeBaseOption struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ContentType   string `json:"contentType"`
	DocumentCount int64  `json:"documentCount"`
}
