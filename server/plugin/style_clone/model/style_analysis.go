package model

// ReferenceImageAnalysis 保存单张对标图的可追溯视觉证据。
// ImageURL 由服务端按请求顺序回填，不信任模型返回的 URL。
type ReferenceImageAnalysis struct {
	Index          int               `json:"index"`
	ImageURL       string            `json:"imageUrl"`
	Summary        string            `json:"summary"`
	Dimensions     map[string]string `json:"dimensions"`
	UniqueElements []string          `json:"uniqueElements"`
	ForbiddenReuse []string          `json:"forbiddenReuse"`
}

// ConsensusGene 是跨图求同后的固定风格基因。
// 只有至少两张参考图共同支持的 B 类维度才能进入该列表。
type ConsensusGene struct {
	Key           string  `json:"key"`
	Name          string  `json:"name"`
	Rule          string  `json:"rule"`
	SourceIndexes []int   `json:"sourceIndexes"`
	Confidence    float64 `json:"confidence"`
}

// ProductSemanticAnalysis 是产品事实图的服务端视觉识别结果。
// 风格参考只决定视觉语言；该结构决定产品是什么、如何被使用，以及出图时必须保留什么。
type ProductSemanticAnalysis struct {
	Version          string   `json:"version"`
	ProductCategory  string   `json:"productCategory"`
	ProductType      string   `json:"productType"`
	TargetAudience   string   `json:"targetAudience"`
	RecommendedMode  string   `json:"recommendedMode"`
	ModelRequired    bool     `json:"modelRequired"`
	ModelProfile     string   `json:"modelProfile"`
	MustPreserve     []string `json:"mustPreserve"`
	ForbiddenChanges []string `json:"forbiddenChanges"`
	Confidence       float64  `json:"confidence"`
	Rationale        string   `json:"rationale"`
}
