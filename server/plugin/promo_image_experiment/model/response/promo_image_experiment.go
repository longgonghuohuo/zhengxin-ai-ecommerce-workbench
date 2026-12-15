package response

import "time"

// FissionTaskOption 是「从裂变导入」下拉里的一项。
// 只列已经出过图的任务——没出图的方案对测试台没有意义。
type FissionTaskOption struct {
	TaskID         uint      `json:"taskId"`
	Direction      string    `json:"direction"`
	RulePack       string    `json:"rulePack"`
	Status         string    `json:"status"`
	ReadyPlanCount int       `json:"readyPlanCount"`
	CreatedAt      time.Time `json:"createdAt"`
}

// FissionPlanOption 是一个可导入的裂变方案。
// Inherited / Changed 是裂变生成时就记录的设计意图，
// 导入后会快照进 Variant，作为日后归因的依据。
type FissionPlanOption struct {
	PlanID           uint   `json:"planId"`
	Position         int    `json:"position"`
	Title            string `json:"title"`
	NewFormula       string `json:"newFormula"`
	Inherited        string `json:"inherited"`
	Changed          string `json:"changed"`
	TargetsWeakness  string `json:"targetsWeakness"`
	GeneratedAssetID uint   `json:"generatedAssetId"`
}
