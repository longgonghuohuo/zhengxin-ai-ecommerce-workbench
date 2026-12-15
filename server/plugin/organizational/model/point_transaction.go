package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// PointTransaction 积分变动 结构体
type PointTransaction struct {
	global.GVA_MODEL
	OrgNodeId                *uint   `json:"orgNodeId" form:"orgNodeId" gorm:"comment:表明这条积分变动属于哪个组织节点（organizational节点ID）;column:org_node_id;" binding:"required"`                                                                                                                   //组织节点ID
	TransactionType          *string `json:"transactionType" form:"transactionType" gorm:"comment:交易类型。例如: 'deduction' (扣减), 'recharge' (充值), 'initial' (初始积分), 'correction_add' (后台校正增加), 'correction_deduct' (后台校正扣减)。建议格式 '插件名:操作描述';column:transaction_type;" binding:"required"` //交易类型
	PointsChanged            *int    `json:"pointsChanged" form:"pointsChanged" gorm:"comment:本次交易变动的积分数量 (正数表示增加, 负数表示扣除)。;column:points_changed;" binding:"required"`                                                                                                               //积分变动数
	BalanceBeforeTransaction *int    `json:"balanceBeforeTransaction" form:"balanceBeforeTransaction" gorm:"comment:本次交易发生前，该组织的积分余额。;column:balance_before_transaction;" binding:"required"`                                                                                         //交易前余额
	BalanceAfterTransaction  *int    `json:"balanceAfterTransaction" form:"balanceAfterTransaction" gorm:"comment:本次交易发生后，该组织的积分余额。(balance_before_transaction + points_changed = balance_after_transaction);column:balance_after_transaction;" binding:"required"`                   //交易后余额
	Source                   *string `json:"source" form:"source" gorm:"comment:积分变动来源，用于区分不同的调用场景或插件。;column:source;"`                                                                                                                                                               //来源
	Remarks                  *string `json:"remarks" form:"remarks" gorm:"comment:积分变动的详细说明或备注信息。;column:remarks;"`                                                                                                                                                                   //备注
	RelatedOrderId           *string `json:"relatedOrderId" form:"relatedOrderId" gorm:"comment:如果积分变动与某个订单相关 (例如在线充值订单号)，可以在此记录。;column:related_order_id;"`                                                                                                                          //相关订单ID
	OperatorType             *string `json:"operatorType" form:"operatorType" gorm:"comment:操作者类型。例如: 'system' (系统自动), 'admin' (管理员手动), 'user' (组织用户操作), 'plugin' (插件操作)。;column:operator_type;"`                                                                                     //操作者类型
	OperatorId               *string `json:"operatorId" form:"operatorId" gorm:"comment:操作者的用户ID或插件内部用户标识。如果 operator_type 是 'system'，此字段可为 NULL。;column:operator_id;"`                                                                                                               //操作者ID
	// 消费明细（AI 扣费时填写，供账单展开查看「什么模型、多少 token/张/秒、多少钱」）
	ModelName    *string  `json:"modelName" gorm:"column:model_name;comment:调用的模型名;"`         //模型名
	InputTokens  *int     `json:"inputTokens" gorm:"column:input_tokens;comment:输入token(LLM);"`   //输入token
	OutputTokens *int     `json:"outputTokens" gorm:"column:output_tokens;comment:输出token(LLM);"` //输出token
	CachedTokens *int     `json:"cachedTokens" gorm:"column:cached_tokens;comment:缓存命中输入token(LLM,已含在input_tokens内);"` //缓存命中token
	Quantity     *float64 `json:"quantity" gorm:"column:quantity;comment:通用用量(张/秒/小时/token);"`     //用量
	Unit         *string  `json:"unit" gorm:"column:unit;comment:用量单位:token/image/second/hour;"`  //用量单位
}

// TableName 积分变动 PointTransaction自定义表名 org_point_transactions
func (PointTransaction) TableName() string {
	return "org_point_transactions"
}
