package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"

// OperationSpec 是下发给前端的操作契约：上传槽的角色、数量与必填由后端说了算，
// 前端照此渲染。新增一个原子操作时前端无需改代码。
type OperationSpec struct {
	Operation   string     `json:"operation"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Slots       []SlotSpec `json:"slots"`
	// DefaultOutputCount 是默认出图数量，MaxOutputCount 是用户可选的上限。
	// 上限等于该操作差异化取景指令的条数：再多只会出几乎一样的图。
	DefaultOutputCount int `json:"defaultOutputCount"`
	MaxOutputCount     int `json:"maxOutputCount"`
	// MaxTotalInputs 是所有槽位合计的输入图上限。各槽单独看都合法时仍可能超它，
	// 前端据此在提交前拦住，而不是等后端报错。
	MaxTotalInputs int `json:"maxTotalInputs"`
	OutputWidth    int `json:"outputWidth"`
	OutputHeight   int `json:"outputHeight"`
	// ConstraintPreview 让用户看到后端会替他加上哪些硬约束，避免「我没让它保持花色」的误解。
	ConstraintPreview string `json:"constraintPreview"`
}

// SlotSpec 描述一个上传槽。
type SlotSpec struct {
	Role     string `json:"role"`
	Title    string `json:"title"`
	Hint     string `json:"hint"`
	Required bool   `json:"required"`
	MinCount int    `json:"minCount"`
	MaxCount int    `json:"maxCount"`
}

// AvailabilityStatus 报告生图链路当前是否可用，供前端在提交前提示。
type AvailabilityStatus struct {
	GenerationAvailable bool   `json:"generationAvailable"`
	UnavailableReason   string `json:"unavailableReason,omitempty"`
	ImageModel          string `json:"imageModel,omitempty"`
}

// OperationCatalog 是 GetApparelOperationList 的响应体。
type OperationCatalog struct {
	Operations   []OperationSpec    `json:"operations"`
	Availability AvailabilityStatus `json:"availability"`
}

// TaskAssetView 是任务输入素材的展示投影。
type TaskAssetView struct {
	AssetID uint   `json:"assetId"`
	Role    string `json:"role"`
	// RoleTitle 是该角色在操作契约里的中文标题，供生成记录直接展示，
	// 免得前端再硬编码一份角色名与后端漂移。
	RoleTitle string `json:"roleTitle"`
	Position  int    `json:"position"`
	Name      string `json:"name"`
	MIMEType  string `json:"mimeType"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

// TaskDetail 是任务详情，含输入素材与全部结果槽位。
type TaskDetail struct {
	Task      model.Task      `json:"task"`
	Assets    []TaskAssetView `json:"assets"`
	Results   []model.Result  `json:"results"`
	CanManage bool            `json:"canManage"`
}

// TaskListItem 是列表项，不带素材明细以免列表接口过重。
type TaskListItem struct {
	model.Task
	// PreviewAssetID 取第一个成功结果的生成素材，供列表做缩略图。
	PreviewAssetID *uint `json:"previewAssetId"`
	CanManage      bool  `json:"canManage"`
}
