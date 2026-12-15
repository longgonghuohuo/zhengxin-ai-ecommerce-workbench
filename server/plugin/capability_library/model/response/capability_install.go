package response

// CapabilityCatalogItem 安装目录条目——脱敏白名单：
// 绝不携带 master_content / internal_note / 客户方案任何字段（红线，见 spec 2026-08-25-capability-install-center）。
type CapabilityCatalogItem struct {
	AssetUUID         string   `json:"assetUUID"`
	Name              string   `json:"name"`
	AssetType         string   `json:"assetType"`
	BusinessModule    string   `json:"businessModule"`
	Scene             string   `json:"scene"`
	PrimaryCategory   string   `json:"primaryCategory"`
	SecondaryCategory string   `json:"secondaryCategory"`
	Description       string   `json:"description"`
	Problem           string   `json:"problem"`
	Input             string   `json:"input"`
	Output            string   `json:"output"`
	Platforms         []string `json:"platforms"`
	Tags              []string `json:"tags"`
	Installed         bool     `json:"installed"`           // 当前组织是否已安装（产物仍存活）
	AgentUUID         string   `json:"agentUUID,omitempty"` // 已安装 agent 型产物的 UUID（跳转用）
}

// InstallCapabilityResult 安装结果。
type InstallCapabilityResult struct {
	AssetType string `json:"assetType"`
	AgentUUID string `json:"agentUUID,omitempty"` // agent 型产物
	SkillID   uint   `json:"skillID,omitempty"`   // skill 型产物
	SkillName string `json:"skillName,omitempty"`
}
