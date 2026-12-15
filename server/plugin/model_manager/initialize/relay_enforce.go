package initialize

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const relayPolicyWatchInterval = time.Minute

// EnforceRelayPolicy 把数据库里不符合中转站规则的配置改为停用。
// 只改启用状态和中转站地址，并清掉指向已停用模型的默认项；不删除服务商和模型；重复执行结果不变。
func EnforceRelayPolicy(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	db := global.GVA_DB.WithContext(ctx)
	relayType := model.ProviderTypeMuskLoveAI.String()

	// 1. 不允许的服务商一律停用。
	providers := db.Model(&model.ModelProvider{}).
		Where("(type NOT IN ? OR type IS NULL) AND status = ?", model.AllowedProviderTypes(), true).
		Update("status", false)

	// 2. 中转站服务商的地址被改成其他域名时恢复为官方地址。
	var relays []struct {
		ID      uint
		BaseUrl string
	}
	resetURLs := int64(0)
	scanErr := db.Model(&model.ModelProvider{}).Select("id, base_url").Where("type = ?", relayType).Scan(&relays).Error
	for _, relay := range relays {
		if model.ValidateRelayBaseURL(relay.BaseUrl) == nil {
			continue
		}
		res := db.Model(&model.ModelProvider{}).Where("id = ?", relay.ID).Update("base_url", model.RelayDefaultBaseURL)
		resetURLs += res.RowsAffected
	}

	// 3. 模型与服务商的组合不合规的一律停用：其他服务商名下的对话、嵌入、图片、图片识别和视频模型，
	//    专用服务商名下不属于它的类型，以及任何未知类型。
	var rows []struct {
		ID           uint
		ModelType    string
		ProviderType string
		Status       *bool
	}
	pairErr := db.Table("mm_model AS m").
		Select("m.id, m.model_type, m.status, p.type AS provider_type").
		Joins("LEFT JOIN mm_provider AS p ON p.id = m.provider_id AND p.deleted_at IS NULL").
		Where("m.deleted_at IS NULL").
		Scan(&rows).Error
	var badModels, nonCompliant []uint
	for _, row := range rows {
		if model.ValidateModelPair(row.ProviderType, row.ModelType) == nil {
			continue
		}
		nonCompliant = append(nonCompliant, row.ID)
		if row.Status != nil && *row.Status {
			badModels = append(badModels, row.ID)
		}
	}
	disabledModels := int64(0)
	var modelErr error
	if len(badModels) > 0 {
		res := db.Model(&model.Model{}).Where("id IN ?", badModels).Update("status", false)
		disabledModels, modelErr = res.RowsAffected, res.Error
	}

	// 4. 指向不合规模型的默认项清掉，这样在中转站下配置好模型后默认项可以重新补齐。
	defaults := db.Session(&gorm.Session{})
	if len(nonCompliant) > 0 {
		defaults = db.Where("model_id IN ?", nonCompliant).Delete(&model.ModelDefault{})
	}

	for _, err := range []error{providers.Error, scanErr, pairErr, modelErr, defaults.Error} {
		if err != nil {
			zap.L().Error("中转站合规巡检失败", zap.Error(err))
			return
		}
	}
	if providers.RowsAffected+disabledModels+resetURLs+defaults.RowsAffected > 0 {
		zap.L().Warn("已停用不符合中转站规则的配置",
			zap.Int64("providers", providers.RowsAffected),
			zap.Int64("models", disabledModels),
			zap.Int64("resetRelayURLs", resetURLs),
			zap.Int64("clearedDefaults", defaults.RowsAffected))
	}
}

var relayPolicyWatchOnce sync.Once

// startRelayPolicyWatch 在进程存活期间定期巡检，覆盖运行中直接改数据库的情况。
func startRelayPolicyWatch() {
	if testing.Testing() {
		return
	}
	relayPolicyWatchOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(relayPolicyWatchInterval)
			defer ticker.Stop()
			for range ticker.C {
				EnforceRelayPolicy(context.Background())
			}
		}()
	})
}
