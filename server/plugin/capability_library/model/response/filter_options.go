package response

// CapabilityFilterOption is a filter value with its active asset count.
type CapabilityFilterOption struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// CapabilityCategoryOption is one ordered primary category and its secondary options.
type CapabilityCategoryOption struct {
	PrimaryCategory     string   `json:"primaryCategory"`
	SecondaryCategories []string `json:"secondaryCategories"`
}

// CapabilityFilterOptions contains distinct values for the filter UI.
type CapabilityFilterOptions struct {
	BusinessModules []string                            `json:"businessModules"`
	Scenes          []string                            `json:"scenes"`
	Platforms       []string                            `json:"platforms"`
	Tags            []string                            `json:"tags"`
	CategoryTree    []CapabilityCategoryOption          `json:"categoryTree"`
	AgentCount      int64                               `json:"agentCount"`
	SkillCount      int64                               `json:"skillCount"`
	ModuleOptions   []CapabilityFilterOption            `json:"moduleOptions"`
	SceneGroups     map[string][]CapabilityFilterOption `json:"sceneGroups"`
}
