package request

// CreateAgentCategory 创建 Agent 一级分类。
type CreateAgentCategory struct {
	Key         string `json:"key" form:"key" binding:"required"`
	Name        string `json:"name" form:"name" binding:"required"`
	Description string `json:"description" form:"description"`
	Icon        string `json:"icon" form:"icon"`
	Tone        string `json:"tone" form:"tone"`
	SortOrder   int    `json:"sortOrder" form:"sortOrder"`
	Status      int    `json:"status" form:"status"`
}

// UpdateAgentCategory 更新 Agent 一级分类。
type UpdateAgentCategory struct {
	ID uint `json:"id" form:"id" binding:"required"`
	CreateAgentCategory
}

// ReorderAgentCategories 全量设置分类顺序，ID 按前台期望顺序传入。
type ReorderAgentCategories struct {
	IDs []uint `json:"ids" form:"ids" binding:"required"`
}

// AssignAgentCategory 将一组 Agent 原子移动到同一一级分类；CategoryID=0 表示清空分类。
type AssignAgentCategory struct {
	AgentUUIDs []string `json:"agentUUIDs" form:"agentUUIDs" binding:"required,min=1,max=200,dive,required"`
	CategoryID uint     `json:"categoryID" form:"categoryID"`
}
