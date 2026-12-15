package response

type KnowledgeActivityTrendPoint struct {
	Date          string `json:"date"`
	ActivityCount int64  `json:"activityCount"`
	DocumentCount int64  `json:"documentCount"`
	ChunkCount    int64  `json:"chunkCount"`
}

type KnowledgeActivityActionStat struct {
	Action string `json:"action"`
	Count  int64  `json:"count"`
}

type KnowledgeActivitySummary struct {
	StartDate            string                        `json:"startDate"`
	EndDate              string                        `json:"endDate"`
	CurrentDocumentCount int64                         `json:"currentDocumentCount"`
	CurrentChunkCount    int64                         `json:"currentChunkCount"`
	ActivityCount        int64                         `json:"activityCount"`
	ActivityDays         int64                         `json:"activityDays"`
	SuccessCount         int64                         `json:"successCount"`
	FailureCount         int64                         `json:"failureCount"`
	UploadCount          int64                         `json:"uploadCount"`
	ReprocessCount       int64                         `json:"reprocessCount"`
	DeleteCount          int64                         `json:"deleteCount"`
	ChunkEditCount       int64                         `json:"chunkEditCount"`
	Trend                []KnowledgeActivityTrendPoint `json:"trend"`
	ActionStats          []KnowledgeActivityActionStat `json:"actionStats"`
}
