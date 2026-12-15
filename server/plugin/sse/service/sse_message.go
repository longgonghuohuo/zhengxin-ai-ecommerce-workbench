package service

import (
	"strconv"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/model/request"
	"gorm.io/gorm"
)

var SSEMessage = new(SSEMsg)

type SSEMsg struct{}

var allowedSSESortColumns = map[string]string{
	"created_at": "sse_message.created_at",
	"updated_at": "sse_message.updated_at",
	"title":      "sse_message.title",
}

// CreateSSEMessage 创建消息体记录
// Author [yourname](https://github.com/yourname)
func (s *SSEMsg) CreateSSEMessage(SSEMsg *model.SSEMessage) (err error) {
	err = global.GVA_DB.Create(SSEMsg).Error
	if err != nil {
		return err
	}
	// 如果是私人消息，则为接收者创建一条初始状态记录
	if SSEMsg.ReceiverId != 0 {
		status := model.UserMessageStatus{
			UserID:    SSEMsg.ReceiverId,
			MessageID: SSEMsg.ID,
		}
		err = global.GVA_DB.Create(&status).Error
	}
	return err
}

// DeleteSSEMessage 删除消息体记录
// Author [yourname](https://github.com/yourname)
func (s *SSEMsg) DeleteSSEMessage(id uint, userId uint) (err error) {
	var status model.UserMessageStatus
	// 查找或创建状态记录，然后标记为已删除
	err = global.GVA_DB.FirstOrCreate(&status, model.UserMessageStatus{UserID: userId, MessageID: id}).Error
	if err != nil {
		return err
	}
	status.IsDeleted = true
	return global.GVA_DB.Save(&status).Error
}

// MarkMessageAsRead 标记消息为已读
func (s *SSEMsg) MarkMessageAsRead(messageId uint, userId uint) (err error) {
	var status model.UserMessageStatus
	// 查找或创建状态记录，然后标记为已读
	err = global.GVA_DB.FirstOrCreate(&status, model.UserMessageStatus{UserID: userId, MessageID: messageId}).Error
	if err != nil {
		return err
	}
	if !status.IsRead {
		status.IsRead = true
		err = global.GVA_DB.Save(&status).Error
	}
	return err
}

// DeleteSSEMessageByIdsAsAdmin 管理员批量删除消息体记录（物理删除）
func (s *SSEMsg) DeleteSSEMessageByIdsAsAdmin(IDs []string) (err error) {
	// 注意：此操作会物理删除消息，同时也应考虑删除关联的状态记录
	// 建议在后台管理等场景下使用
	err = global.GVA_DB.Delete(&[]model.SSEMessage{}, "id in ?", IDs).Error
	if err == nil {
		global.GVA_DB.Delete(&[]model.UserMessageStatus{}, "message_id in ?", IDs)
	}
	return err
}

// DeleteSSEMessageByIds 批量删除消息体记录（软删：写用户状态位），整批放进一个事务
func (s *SSEMsg) DeleteSSEMessageByIds(IDs []string, userId uint) (err error) {
	ids := make([]uint, 0, len(IDs))
	for _, idStr := range IDs {
		id, parseErr := strconv.ParseUint(idStr, 10, 32)
		if parseErr != nil {
			continue // 非法ID跳过
		}
		ids = append(ids, uint(id))
	}
	if len(ids) == 0 {
		return nil
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			var status model.UserMessageStatus
			if err := tx.FirstOrCreate(&status, model.UserMessageStatus{UserID: userId, MessageID: id}).Error; err != nil {
				return err
			}
			if !status.IsDeleted {
				status.IsDeleted = true
				if err := tx.Save(&status).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// DeleteSSEMessageAsAdmin 管理员删除消息体记录（物理删除）
func (s *SSEMsg) DeleteSSEMessageAsAdmin(id uint) (err error) {
	// 物理删除消息
	err = global.GVA_DB.Delete(&model.SSEMessage{}, "id = ?", id).Error
	if err != nil {
		return err
	}
	// 同时删除关联的状态记录
	return global.GVA_DB.Delete(&model.UserMessageStatus{}, "message_id = ?", id).Error
}

// UpdateSSEMessage 更新消息体记录
// Author [yourname](https://github.com/yourname)
func (s *SSEMsg) UpdateSSEMessage(SSEMsg model.SSEMessage) (err error) {
	err = global.GVA_DB.Model(&model.SSEMessage{}).Where("id = ?", SSEMsg.ID).Updates(&SSEMsg).Error
	return err
}

// GetSSEMessage 根据ID获取消息体记录
// Author [yourname](https://github.com/yourname)
func (s *SSEMsg) GetSSEMessage(ID string) (SSEMsg model.SSEMessage, err error) {
	err = global.GVA_DB.Preload("Receiver").Where("id = ?", ID).First(&SSEMsg).Error
	return
}

func (s *SSEMsg) GetSSEMessageForUser(id uint, userId uint) (SSEMsg model.SSEMessage, err error) {
	query := global.GVA_DB.Model(&model.SSEMessage{}).
		Preload("Receiver").
		Where("sse_message.id = ?", id).
		Where("(sse_message.recipient_id = ? OR sse_message.recipient_id = 0)", userId).
		Joins("LEFT JOIN sse_user_message_statuses AS ums ON sse_message.id = ums.message_id AND ums.user_id = ?", userId).
		Where("ums.is_deleted IS NULL OR ums.is_deleted = ?", false)

	err = query.First(&SSEMsg).Error
	if err != nil {
		return
	}

	var status model.UserMessageStatus
	if statusErr := global.GVA_DB.Where("user_id = ? AND message_id = ? AND is_read = ?", userId, id, true).First(&status).Error; statusErr == nil {
		SSEMsg.IsRead = true
	}

	return
}

func (s *SSEMsg) GetSSEMessageListAll(info request.SSEMessageSearch) (list []model.SSEMessage, total int64, err error) {
	db := global.GVA_DB.Model(&model.SSEMessage{}).Preload("Receiver")
	db = applySSEMessageFilters(db, info)

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db = db.Limit(limit).Offset(offset).Order(resolveSSEOrder(info))
	err = db.Find(&list).Error
	if err != nil {
		return
	}
	return
}

// GetSSEMessageInfoList 分页获取消息体记录
// Author [yourname](https://github.com/yourname)
func (s *SSEMsg) GetSSEMessageInfoList(info request.SSEMessageSearch, userId uint) (list []model.SSEMessage, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&model.SSEMessage{}).Preload("Receiver")
	var messages []model.SSEMessage

	// 构建基础查询，包括个人消息和广播消息
	query := db.Where("sse_message.recipient_id = ? OR sse_message.recipient_id = 0", userId)

	// 使用 LEFT JOIN 关联用户消息状态表，以排除用户已删除的消息
	// 修正表名为 sse_message.id
	query = query.Joins("LEFT JOIN sse_user_message_statuses AS ums ON sse_message.id = ums.message_id AND ums.user_id = ?", userId).
		Where("ums.is_deleted IS NULL OR ums.is_deleted = ?", false)
	query = applySSEMessageFilters(query, info)

	// 处理已读/未读筛选
	if info.IsRead != nil {
		if *info.IsRead {
			// 查询已读消息
			query = query.Where("EXISTS (SELECT 1 FROM sse_user_message_statuses WHERE message_id = sse_message.id AND user_id = ? AND is_read = ?)", userId, true)
		} else {
			// 查询未读消息
			query = query.Where("NOT EXISTS (SELECT 1 FROM sse_user_message_statuses WHERE message_id = sse_message.id AND user_id = ? AND is_read = ?)", userId, true)
		}
	}

	err = query.Count(&total).Error
	if err != nil {
		return
	}

	// 获取消息列表
	err = query.Limit(limit).Offset(offset).Order(resolveSSEOrder(info)).Find(&messages).Error
	if err != nil {
		return
	}

	// 批量检查并设置 IsRead 状态
	if len(messages) > 0 {
		var messageIDs []uint
		for _, msg := range messages {
			messageIDs = append(messageIDs, msg.ID)
		}

		var readStatuses []model.UserMessageStatus
		global.GVA_DB.Where("user_id = ? AND message_id IN ? AND is_read = ?", userId, messageIDs, true).Find(&readStatuses)

		readMap := make(map[uint]bool)
		for _, status := range readStatuses {
			readMap[status.MessageID] = true
		}

		for i := range messages {
			messages[i].IsRead = readMap[messages[i].ID]
		}
	}

	return messages, total, err
}

func applySSEMessageFilters(db *gorm.DB, info request.SSEMessageSearch) *gorm.DB {
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("sse_message.created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if info.Title != "" {
		db = db.Where("sse_message.title LIKE ?", "%"+info.Title+"%")
	}
	if info.Type != "" {
		db = db.Where("sse_message.message_type = ?", info.Type)
	}
	return db
}

func resolveSSEOrder(info request.SSEMessageSearch) string {
	sortColumn, ok := allowedSSESortColumns[info.Sort]
	if !ok {
		sortColumn = "sse_message.created_at"
	}

	order := strings.ToUpper(info.Order)
	if order != "ASC" {
		order = "DESC"
	}

	return sortColumn + " " + order
}
