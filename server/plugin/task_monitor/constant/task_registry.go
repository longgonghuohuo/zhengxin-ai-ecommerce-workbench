package constant

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model/response"

// TaskTypeRegistry 已知 asynq task type 的元数据登记表。
//
// key = asynq task type 字符串。用于：
//  1. 任务列表/详情展示中文名 + 所属插件；
//  2. 定时任务管理页的 task type 下拉选择（Schedulable=true 的项）。
//
// 数据来源：扫描各业务插件的 constant / task 文件得到的真实 task type。
// 后续可入库做成可编辑的注册中心，当前先用静态 map（轻量、零依赖）。
var TaskTypeRegistry = map[string]response.TaskTypeMeta{
	"sku-image-generator:generate": {Type: "sku-image-generator:generate", Name: "SKU 图生成", Plugin: "sku_image_generator", DefaultQueue: "default", Schedulable: false},
	// ---- system 系统级 ----
	"system:clear_table": {Type: "system:clear_table", Name: "清理过期表数据", Plugin: "system", DefaultQueue: "default", Schedulable: true},

	// ---- main_image_ctr 主图点击率预测 ----
	"main-image-ctr:analyze":  {Type: "main-image-ctr:analyze", Name: "主图点击率诊断", Plugin: "main_image_ctr", DefaultQueue: "default", Schedulable: false},
	"main-image-ctr:generate": {Type: "main-image-ctr:generate", Name: "主图 CTR 优化生图", Plugin: "main_image_ctr", DefaultQueue: "default", Schedulable: false},

	// ---- main_image_fission 爆款主图裂变 ----
	"main-image-fission:analyze":  {Type: "main-image-fission:analyze", Name: "爆款主图拆解", Plugin: "main_image_fission", DefaultQueue: "default", Schedulable: false},
	"main-image-fission:plan":     {Type: "main-image-fission:plan", Name: "爆款主图方案扩展", Plugin: "main_image_fission", DefaultQueue: "default", Schedulable: false},
	"main-image-fission:generate": {Type: "main-image-fission:generate", Name: "爆款主图方案生成", Plugin: "main_image_fission", DefaultQueue: "default", Schedulable: false},

	// ---- main_image_replicator 主图视觉复刻 ----
	"main-image-replicator:plan":          {Type: "main-image-replicator:plan", Name: "主图视觉规划", Plugin: "main_image_replicator", DefaultQueue: "default", Schedulable: false},
	"main-image-replicator:generate":      {Type: "main-image-replicator:generate", Name: "主图视觉复刻生图", Plugin: "main_image_replicator", DefaultQueue: "default", Schedulable: false},
	"promo-image-experiment:parse-intake": {Type: "promo-image-experiment:parse-intake", Name: "推广图实验进料解析", Plugin: "promo_image_experiment", DefaultQueue: "default", Schedulable: false},

	// ---- viral_video_replicator 爆款短视频复刻 ----
	"viral-video-replicator:monitor":  {Type: "viral-video-replicator:monitor", Name: "视频复刻生成监控", Plugin: "viral_video_replicator", DefaultQueue: "default", Schedulable: false},
	"viral-video-replicator:finalize": {Type: "viral-video-replicator:finalize", Name: "视频复刻原声封装", Plugin: "viral_video_replicator", DefaultQueue: "default", Schedulable: false},

	// ---- amazon_main_image 亚马逊 Listing 7图 ----
	"amazon-main-image:plan":     {Type: "amazon-main-image:plan", Name: "亚马逊7图视觉规划", Plugin: "amazon_main_image", DefaultQueue: "default", Schedulable: false},
	"amazon-main-image:generate": {Type: "amazon-main-image:generate", Name: "亚马逊Listing图片生成", Plugin: "amazon_main_image", DefaultQueue: "default", Schedulable: false},

	// ---- detail_page_generator 独立详情页生成器 ----
	"detail-page-generator:generate":               {Type: "detail-page-generator:generate", Name: "详情页参考图生成", Plugin: "detail_page_generator", DefaultQueue: "default", Schedulable: false},
	"detail-page-generator:recover-selling-points": {Type: "detail-page-generator:recover-selling-points", Name: "AI帮写超时费用恢复", Plugin: "detail_page_generator", DefaultQueue: "default", Schedulable: false},

	"low-angle-fashion:generate": {Type: "low-angle-fashion:generate", Name: "低角度时尚广告照片", Plugin: "low_angle_fashion", DefaultQueue: "default", Schedulable: false},

	// ---- 在此登记你的业务插件任务 ----
	// key = asynq task type 字符串，必须与 asynq.NewTask(...) 里用的完全一致。
	// Schedulable: true 表示该任务能被「定时任务管理」页选中并配置 cron。
	// 例：
	// "myplugin:sync_daily": {Type: "myplugin:sync_daily", Name: "每日同步", Plugin: "myplugin", DefaultQueue: "default", Schedulable: true},
}

// Lookup 返回 task type 的元数据；未登记时返回基于 type 推断的兜底元数据。
func Lookup(taskType string) response.TaskTypeMeta {
	if meta, ok := TaskTypeRegistry[taskType]; ok {
		return meta
	}
	return response.TaskTypeMeta{
		Type:         taskType,
		Name:         taskType,
		Plugin:       inferPlugin(taskType),
		DefaultQueue: "default",
	}
}

// inferPlugin 从 task type 前缀粗略推断所属插件。
func inferPlugin(taskType string) string {
	for i := 0; i < len(taskType); i++ {
		if taskType[i] == ':' {
			return taskType[:i]
		}
	}
	return "unknown"
}

// List 返回全部已登记的 task type 元数据（无序，调用方可自行排序）。
func List() []response.TaskTypeMeta {
	out := make([]response.TaskTypeMeta, 0, len(TaskTypeRegistry))
	for _, v := range TaskTypeRegistry {
		out = append(out, v)
	}
	return out
}
