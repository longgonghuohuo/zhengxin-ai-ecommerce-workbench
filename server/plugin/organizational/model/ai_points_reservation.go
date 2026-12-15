package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// AIPointsReservation makes the balance change and an AI attempt durable before
// the external call. Reserved rows after a crash require reconciliation; they
// must never silently permit another paid call for the same result.
type AIPointsReservation struct {
	global.GVA_MODEL
	OrgID       uint   `json:"orgId" gorm:"not null;uniqueIndex:idx_ai_reservation_attempt;index:idx_ai_reservation_resource;comment:付费公司"`
	UserID      uint   `json:"userId" gorm:"not null;comment:发起用户"`
	AttemptKey  string `json:"attemptKey" gorm:"size:160;not null;uniqueIndex:idx_ai_reservation_attempt;comment:服务端生成的调用幂等键"`
	ResourceKey string `json:"resourceKey" gorm:"size:128;not null;index:idx_ai_reservation_resource;comment:输出槽位或请求标识"`
	Points      int    `json:"points" gorm:"not null;comment:预留金额分，结算后为实际金额"`
	ModelName   string `json:"modelName" gorm:"size:255;comment:实际调用模型"`
	Unit        string `json:"unit" gorm:"size:24;not null;default:image;comment:计费用量单位image或token"`
	State       string `json:"state" gorm:"size:24;not null;index;comment:reserved/settled/refunded"`
}

func (AIPointsReservation) TableName() string { return "org_ai_points_reservations" }
