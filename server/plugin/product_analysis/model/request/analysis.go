package request

import "encoding/json"

type AnalyzeNeigongRequest struct {
	Task json.RawMessage `json:"task" binding:"required"`
}
