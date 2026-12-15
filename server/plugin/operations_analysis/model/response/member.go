package response

type Member struct {
	MemberKey      string `json:"memberKey"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	AgentUUID      string `json:"agentUUID"`
	Configured     bool   `json:"configured"`
	RequiresVision bool   `json:"requiresVision"`
	ModelID        *uint  `json:"modelID"`
	ModelName      string `json:"modelName"`
	ModelReady     bool   `json:"modelReady"`
	Reason         string `json:"reason"`
	Custom         bool   `json:"custom"`
}
type Team struct {
	Members      []Member `json:"members"`
	CanConfigure bool     `json:"canConfigure"`
}
type MemberConfig struct {
	MemberKey    string `json:"memberKey"`
	SystemPrompt string `json:"systemPrompt"`
	ModelID      *uint  `json:"modelID"`
}
type ModelOption struct {
	ID     uint   `json:"ID"`
	Name   string `json:"name"`
	Vision bool   `json:"vision"`
}
