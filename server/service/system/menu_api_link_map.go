package system

// 菜单→接口联动的集中映射。
//
// key 是前端插件目录名，来自菜单 component 路径的第二段（"plugins/<name>/pages/..."）。
// Prefixes/ExtraPrefixes 按 sys_apis 登记实例化成具体 (path, method)，联动只会授予已登记接口，
// 天然规避「casbin 有规则但 sys_apis 未登记 → 角色页保存被清」的历史坑（PR #67）。
//
// 维护约定：新插件上线时在此加一行；漏加会在启动时打 Warn 日志提醒（见 warnUnmappedPluginMenus）。
// 各插件后端 initialize/api.go 是前缀的权威来源，别凭记忆写。

type pluginAPILink struct {
	// Excluded 为 true 时该插件菜单完全不参与联动（如客户情报台，走 SensitivePermissionGuard 独立管控）。
	Excluded bool
	// Prefixes 本插件自身的接口前缀，按 sys_apis 实例化后整体授予。
	Prefixes []string
	// ExtraPrefixes 页面依赖的其它插件接口前缀（整段授予，如内嵌聊天需要 /agent/）。
	ExtraPrefixes []string
	// ExtraRefs 页面依赖的精确接口（可用于本插件只读接口或跨插件依赖）。
	ExtraRefs []menuAPIRef
}

type menuAPIRef struct {
	Path   string
	Method string
}

// mmReadRefs 模型选择器/默认模型的跨插件只读依赖，多个业务页面共用。
var mmReadRefs = []menuAPIRef{
	{Path: "/MM/model/all", Method: "GET"},
	{Path: "/MM/default/list", Method: "GET"},
}

// linkExcludedRefs 联动永不授予的管理面高危接口：即便命中前缀也会被 resolveGrants 过滤。
// 这些是密钥/接入配置管理，不属于「开通某业务菜单」应带来的能力；
// 确需授予时由管理员在角色管理的「API权限」页显式勾选（手动授权不受此清单影响）。
var linkExcludedRefs = map[string]struct{}{
	"POST /agent/createApiKey":         {},
	"PUT /agent/updateApiKey":          {},
	"DELETE /agent/deleteApiKey":       {},
	"GET /agent/getApiKeyList":         {},
	"POST /MCP/createMcpServer":        {},
	"PUT /MCP/updateMcpServer":         {},
	"DELETE /MCP/deleteMcpServer":      {},
	"DELETE /MCP/deleteMcpServerByIds": {},
	"POST /MCP/refreshMcpServer":       {},
	// 跨用户会话审计面：handler 自带 CanAuditConversations 组织级守卫，但 casbin 面也不随联动放开，
	// 让授权面贴近意图。用户自助的 getMySessionShareList / revokeMySessionShare / createSessionShare 不排除。
	"GET /agent/audit/getSessionAuditList":   {},
	"GET /agent/audit/getSessionAuditDetail": {},
	"GET /agent/audit/getSessionShareList":   {},
	"POST /agent/audit/revokeSessionShare":   {},
	// 效果案例是跨组织全局可见的展示面：发布/维护属于平台管理，不随业务菜单自动放开。
	"POST /whiteBgRetouch/publishShowcase": {},
	"POST /visualShowcase/createShowcase":  {},
	"POST /visualShowcase/updateShowcase":  {},
	"POST /visualShowcase/deleteShowcase":  {},
}

var pluginAPILinks = map[string]pluginAPILink{
	// 聊天页内联生图依赖 aiImageGen；模型选择器依赖 MM 只读。
	"agent":             {Prefixes: []string{"/agent/", "/MCP/"}, ExtraPrefixes: []string{"/aiImageGen/"}, ExtraRefs: mmReadRefs},
	"ai-image-gen":      {Prefixes: []string{"/aiImageGen/"}, ExtraPrefixes: []string{"/agent/", "/MCP/"}, ExtraRefs: mmReadRefs}, // AI创作台内嵌 agent 聊天
	"amazon-main-image": {Prefixes: []string{"/amazonMainImage/"}},
	"annotation-agent":  {Prefixes: []string{"/annotationAgent/"}, ExtraPrefixes: []string{"/agent/"}},
	// 服饰套图/详情复用详情引擎，素材选择、上传和预览只联动明确依赖。
	"apparel-visual": {Prefixes: []string{"/apparelVisual/", "/detailPageGenerator/"}, ExtraRefs: []menuAPIRef{
		{Path: "/mediaLibrary/getAssetList", Method: "GET"},
		{Path: "/mediaLibrary/uploadAssets", Method: "POST"},
		{Path: "/mediaLibrary/previewAsset", Method: "GET"},
	}},
	"capability-library": {Prefixes: []string{"/capabilityLibrary/"}, ExtraPrefixes: []string{"/agent/"}},
	// 客户情报台：敏感数据，授权只走 SensitivePermissionGuard 的白名单机制，联动一律不碰。
	"customer-intelligence":   {Excluded: true},
	"detail-page-generator":   {Prefixes: []string{"/detailPageGenerator/"}},
	"enterprise-ai-workspace": {Prefixes: []string{"/enterpriseWorkspace/"}, ExtraPrefixes: []string{"/agent/", "/capabilityLibrary/"}},
	"knowledge":               {Prefixes: []string{"/knowledge/"}},
	"main-image-ctr":          {Prefixes: []string{"/mainImageCTR/"}},
	"main-image-fission":      {Prefixes: []string{"/mainImageFission/"}},
	"main-image-replicator":   {Prefixes: []string{"/mainImageReplicator/"}},
	// 精修白底图：页面顶部案例区依赖效果案例库两条只读接口；发布案例在 linkExcludedRefs 里排除。
	"white-bg-retouch": {Prefixes: []string{"/whiteBgRetouch/"}, ExtraRefs: []menuAPIRef{
		{Path: "/visualShowcase/getShowcaseList", Method: "GET"},
		{Path: "/visualShowcase/getShowcaseAsset", Method: "GET"},
	}},
	"media-library":     {Prefixes: []string{"/mediaLibrary/"}},
	"meeting-assistant": {Prefixes: []string{"/meetingAssistant/"}},
	// 模型管理是管理员控制台：只有被授予「模型管理」菜单的角色才拿到 /MM/ 全量（含服务商与密钥配置）。
	"model-manager":    {Prefixes: []string{"/MM/"}},
	"notification":     {Prefixes: []string{"/notification/"}},
	"organizational":   {Prefixes: []string{"/org/"}},
	"product-analysis": {Prefixes: []string{"/productAnalysis/"}},
	"sse":              {Prefixes: []string{"/sse/", "/SSEMsg/"}},
	"style-clone":      {Prefixes: []string{"/styleClone/"}, ExtraRefs: mmReadRefs},
	"task-monitor":     {Prefixes: []string{"/taskMonitor/"}},
	// 培训中心只联动明确列出的只读接口；未来同前缀新增写接口也不会被菜单自动授予。
	"training-center": {ExtraRefs: []menuAPIRef{
		{Path: "/trainingCenter/getCourseList", Method: "GET"},
		{Path: "/trainingCenter/getCourse", Method: "GET"},
		{Path: "/trainingCenter/exportAllTranscripts", Method: "GET"},
	}},
	"viral-video-replicator": {Prefixes: []string{"/viralVideoReplicator/"}},
	"visual-asset-center":    {Prefixes: []string{"/visualAssetCenter/"}},
}
