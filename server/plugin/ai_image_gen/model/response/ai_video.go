package response

import (
	"encoding/json"
	"time"
)

// AiVideoResponse AI视频生成任务响应
type AiVideoResponse struct {
	ID              uint       `json:"ID"`
	CreatedAt       time.Time  `json:"CreatedAt"`
	UpdatedAt       time.Time  `json:"UpdatedAt"`
	Model           string     `json:"model"`
	TaskID          string     `json:"taskId"`
	Action          string     `json:"action"`
	Prompt          string     `json:"prompt"`
	AspectRatio     string     `json:"aspectRatio"`
	Orientation     string     `json:"orientation"`
	DurationSec     int        `json:"durationSec"`
	Resolution      string     `json:"resolution"`
	FirstFrameUrl   string     `json:"firstFrameUrl"`
	LastFrameUrl    string     `json:"lastFrameUrl"`
	SourceImageList []string   `json:"sourceImageList"`
	ResultVideoList []string   `json:"resultVideoList"`
	Status          string     `json:"status"`
	ErrorMessage    string     `json:"errorMessage"`
	CreatedBy       *uint      `json:"createdBy"`
	CompletedAt     *time.Time `json:"completedAt"`
}

// ParseVideos 解析视频URL列表
func ParseVideos(jsonStr string) []string {
	if jsonStr == "" || jsonStr == "null" {
		return []string{}
	}
	var videos []string
	if err := json.Unmarshal([]byte(jsonStr), &videos); err != nil || videos == nil {
		return []string{}
	}
	return videos
}
