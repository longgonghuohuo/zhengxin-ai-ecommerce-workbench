package request

type ListRequest struct {
	PluginKey     string `json:"pluginKey" form:"pluginKey" binding:"required,max=64"`
	IncludeHidden bool   `json:"includeHidden" form:"includeHidden"`
}
type AssetRequest struct {
	ID   uint   `form:"id" binding:"required"`
	Side string `form:"side" binding:"required,oneof=before after"`
}
type IDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
type CreateShowcaseRequest struct {
	PluginKey     string `json:"pluginKey" binding:"required,max=64"`
	Title         string `json:"title" binding:"required,max=120"`
	Category      string `json:"category" binding:"max=64"`
	BeforeAssetID uint   `json:"beforeAssetId" binding:"required"`
	AfterAssetID  uint   `json:"afterAssetId" binding:"required"`
	SourceTaskID  uint   `json:"sourceTaskId"`
	Sort          int    `json:"sort"`
}
type UpdateShowcaseRequest struct {
	ID       uint    `json:"id" binding:"required"`
	Title    *string `json:"title" binding:"omitempty,max=120"`
	Category *string `json:"category" binding:"omitempty,max=64"`
	Sort     *int    `json:"sort"`
	Visible  *bool   `json:"visible"`
}
