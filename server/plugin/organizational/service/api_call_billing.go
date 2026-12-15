package service

import (
	"errors"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"go.uber.org/zap"
)

// ============================================================================
// 第三方接口「按次」计费（通用）
// ----------------------------------------------------------------------------
// 第三方接口每调用一次就扣一次费，价格按「接口场景(scene)」逐个配置。
// scene 是插件自定义的稳定标识（形如 <plugin>_<action>，例：weather_query=天气查询），
// 管理员在 org_api_call_price 表里给每个 scene 配「每次调用价(分)」并启用。
//
// 安全默认：表里没有该 scene 的启用记录 → 不扣（先加记录、配价、启用后才计费）。
// 各插件在第三方接口调用点调 ChargeApiCall(orgID, userID, scene, remarks) 即可。
// ============================================================================

// ApiCallPrice 第三方接口按次计价表：一行一个接口场景。
type ApiCallPrice struct {
	ID         uint   `json:"id" gorm:"primarykey"`
	Scene      string `json:"scene" gorm:"column:scene;size:64;uniqueIndex;comment:接口场景标识(如 weather_query)"`
	Name       string `json:"name" gorm:"column:name;size:128;comment:中文名(账单展示用)"`
	PriceCents int    `json:"priceCents" gorm:"column:price_cents;default:0;comment:每次调用价(分，人民币)"`
	Enabled    bool   `json:"enabled" gorm:"column:enabled;default:false;comment:是否对该接口计费"`
}

// TableName 第三方接口计价表 org_api_call_price
func (ApiCallPrice) TableName() string { return "org_api_call_price" }

var apiCallPriceOnce sync.Once

// ensureApiCallPriceTable 首次使用时建表（幂等）。价格由管理员自行录入。
func ensureApiCallPriceTable() {
	apiCallPriceOnce.Do(func() {
		if global.GVA_DB == nil {
			return
		}
		if err := global.GVA_DB.AutoMigrate(&ApiCallPrice{}); err != nil {
			global.GVA_LOG.Warn("[接口计费] org_api_call_price 建表失败", zap.Error(err))
		}
	})
}

// ChargeApiCall 第三方接口按次扣费：按 scene 从价格表取每次价，扣组织账户 + 落账单明细。
//
//	orgID   归属组织（为 0 不扣，由调用方解析）
//	userID  操作人（后台定时任务传 0，不计入个人配额，只扣团队池）
//	scene   接口场景标识（与价格表 scene 对应，如 "weather_query"）
//	remarks 账单备注
//
// best-effort：未配价/未启用/org 为空则不扣、不留流水；扣费失败仅记日志，不阻断业务。
func (s *org) ChargeApiCall(orgID, userID uint, scene, remarks string) {
	if orgID == 0 || scene == "" {
		return
	}
	ensureApiCallPriceTable()
	var p ApiCallPrice
	if err := global.GVA_DB.Where("scene = ? AND enabled = ?", scene, true).First(&p).Error; err != nil {
		return // 未配置该场景 / 未启用
	}
	if p.PriceCents <= 0 {
		return
	}
	name := p.Name
	if name == "" {
		name = scene
	}
	req := ReqModel.PointsRequest{
		OrgNodeId:       orgID,
		Points:          p.PriceCents,
		TransactionType: "第三方接口调用",
		OperatorID:      userID,
		OperatorType:    "user",
		Source:          "third_party_api",
		Remarks:         remarks,
		ModelName:       name,
		Quantity:        1,
		Unit:            "call",
	}
	if err := s.DeductPoints(req); err != nil {
		global.GVA_LOG.Warn("[接口计费] 扣费失败(best-effort)",
			zap.Uint("org", orgID), zap.String("scene", scene), zap.Int("cents", p.PriceCents), zap.Error(err))
	}
}

// ============================================================================
// 接口场景「目录注册中心」
// ----------------------------------------------------------------------------
// 各插件在自己的 initialize 里 RegisterApiCallScenes(...) 把本插件所有
// 计费场景登记进来；配置页「同步接口目录」按钮据此把缺失的 scene 以「停用+0价」补进
// org_api_call_price，管理员只需逐个填价并启用。避免 organizational 反向依赖各业务插件。
// ============================================================================

// ApiCallScene 目录项：一个可计费的第三方接口场景。
type ApiCallScene struct {
	Scene    string `json:"scene"`    // 稳定标识，与计费表 scene 对应
	Name     string `json:"name"`     // 中文名(账单/配置页展示)
	Platform string `json:"platform"` // 平台归属，如 xiaohongshu / douyin
}

var (
	apiCallSceneRegistry []ApiCallScene
	apiCallSceneMu       sync.RWMutex
)

// RegisterApiCallScenes 由各插件 init 调用，登记本插件的计费场景目录（幂等按 scene 去重）。
func RegisterApiCallScenes(scenes ...ApiCallScene) {
	apiCallSceneMu.Lock()
	defer apiCallSceneMu.Unlock()
	for _, sc := range scenes {
		if sc.Scene == "" {
			continue
		}
		exists := false
		for _, e := range apiCallSceneRegistry {
			if e.Scene == sc.Scene {
				exists = true
				break
			}
		}
		if !exists {
			apiCallSceneRegistry = append(apiCallSceneRegistry, sc)
		}
	}
}

// ApiCallSceneCatalog 返回已注册的全部场景目录（副本）。
func ApiCallSceneCatalog() []ApiCallScene {
	apiCallSceneMu.RLock()
	defer apiCallSceneMu.RUnlock()
	out := make([]ApiCallScene, len(apiCallSceneRegistry))
	copy(out, apiCallSceneRegistry)
	return out
}

// ============================================================================
// 计价表 CRUD（平台级配置，仅超管；价格全局统一，不分组织）
// ============================================================================

// ListApiCallPrices 列出全部接口计价行（按 scene 排序）。
func (s *org) ListApiCallPrices() ([]ApiCallPrice, error) {
	ensureApiCallPriceTable()
	rows := make([]ApiCallPrice, 0)
	err := global.GVA_DB.Order("scene asc").Find(&rows).Error
	return rows, err
}

// UpsertApiCallPrice 按 scene 新增或更新一条计价（存在则改名/改价/改开关，不存在则建）。
func (s *org) UpsertApiCallPrice(in ApiCallPrice) (ApiCallPrice, error) {
	ensureApiCallPriceTable()
	if in.Scene == "" {
		return in, errors.New("scene 不能为空")
	}
	if in.PriceCents < 0 {
		return in, errors.New("单价不能为负")
	}
	var existing ApiCallPrice
	err := global.GVA_DB.Where("scene = ?", in.Scene).First(&existing).Error
	if err == nil {
		existing.Name = in.Name
		existing.PriceCents = in.PriceCents
		existing.Enabled = in.Enabled
		if e := global.GVA_DB.Save(&existing).Error; e != nil {
			return existing, e
		}
		return existing, nil
	}
	if e := global.GVA_DB.Create(&in).Error; e != nil {
		return in, e
	}
	return in, nil
}

// DeleteApiCallPrice 删除一条计价行。
func (s *org) DeleteApiCallPrice(id uint) error {
	ensureApiCallPriceTable()
	if id == 0 {
		return errors.New("id 不能为空")
	}
	return global.GVA_DB.Delete(&ApiCallPrice{}, id).Error
}

// SyncApiCallCatalog 把注册中心里「计价表还没有」的场景以「停用+0价」补进表，返回新增条数。
func (s *org) SyncApiCallCatalog() (int, error) {
	ensureApiCallPriceTable()
	added := 0
	for _, sc := range ApiCallSceneCatalog() {
		var cnt int64
		global.GVA_DB.Model(&ApiCallPrice{}).Where("scene = ?", sc.Scene).Count(&cnt)
		if cnt > 0 {
			continue
		}
		row := ApiCallPrice{Scene: sc.Scene, Name: sc.Name, PriceCents: 0, Enabled: false}
		if err := global.GVA_DB.Create(&row).Error; err != nil {
			global.GVA_LOG.Warn("[接口计费] 同步目录失败", zap.String("scene", sc.Scene), zap.Error(err))
			continue
		}
		added++
	}
	return added, nil
}
