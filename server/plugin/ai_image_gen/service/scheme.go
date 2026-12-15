package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmsvc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// SchemeService 策划编排：素材 + 场景 → LLM 出 N 条可执行方案 → 用户勾选 → 批量生图。
//
// 这是「一句提示词一张图」补不上的那一段：单次提示词无法先产出多个互相区分的方案让人挑，
// 也无法把第一段的产出当第二段的输入。所以策划与生图必须是两次调用，中间态落库。
type SchemeService struct{}

// scenePlanBrief 每个场景告诉策划模型「要产出什么样的方案」。
// 只描述方案维度，具体的产品一致性/文案护栏由生图阶段的提示词模板负责，避免两边重复且漂移。
var scenePlanBrief = map[string]string{
	"main_image": "电商主图。每条方案是一张独立主图，覆盖不同卖点角度（核心卖点、场景化使用、参数对比、材质细节、信任背书等），画面结构与文案层级要互相区分。",
	"detail":     "详情页分屏。每条方案是详情页的一屏，按屏序推进（首屏冲击 → 核心卖点 → 使用场景 → 细节工艺 → 参数规格 → 售后信任），屏与屏之间视觉风格连续。",
	"sku":        "SKU 陈列图。每条方案是一种陈列方式（并排、阶梯、俯视、场景化摆放等），统一机位与光影。",
	"buyer_show": "买家秀。每条方案是一张真实生活感的 UGC 照片，覆盖不同场景（室内居家、户外街拍、办公书桌、独特创意），环境整洁、无任何文字。",
	"storyboard": "短视频宫格分镜板。每条方案是一个分段，按时间顺序推进，段与段之间人物、商品、环境、光影保持连续。",
}

// SceneOptions 暴露给前端的可选场景。
func (s *SchemeService) SceneOptions() []map[string]string {
	return []map[string]string{
		{"value": "main_image", "label": "电商主图"},
		{"value": "detail", "label": "详情分屏"},
		{"value": "sku", "label": "SKU 陈列"},
		{"value": "buyer_show", "label": "买家秀"},
		{"value": "storyboard", "label": "短视频分镜"},
	}
}

func scopeSchemeByOwner(db *gorm.DB, orgID, userID uint) *gorm.DB {
	if orgID == 0 {
		return db.Where("org_id IS NULL AND created_by = ?", userID)
	}
	return db.Where("org_id = ?", orgID)
}

// CreatePlan 落库策划批次并异步跑 LLM 策划。立即返回 planning 态，前端轮询/SSE 拿结果。
func (s *SchemeService) CreatePlan(req *request.CreateSchemePlanRequest, userID, orgID uint) (*model.AigSchemePlan, error) {
	scene := strings.TrimSpace(req.Scene)
	if _, ok := scenePlanBrief[scene]; !ok {
		return nil, fmt.Errorf("不支持的策划场景: %s", req.Scene)
	}
	count := req.Count
	if count <= 0 {
		count = 4
	}
	if count > 12 {
		count = 12
	}

	// 素材里的 URL 会被服务端与模型抓取，提交即校验，拒绝内网地址
	var allURLs []string
	for _, slot := range req.Materials {
		allURLs = append(allURLs, slot.Urls...)
	}
	if err := ValidateUserImageURLs(allURLs...); err != nil {
		return nil, err
	}

	materialsJSON, err := json.Marshal(req.Materials)
	if err != nil {
		return nil, fmt.Errorf("序列化素材失败: %w", err)
	}
	varsJSON, err := json.Marshal(req.Vars)
	if err != nil {
		return nil, fmt.Errorf("序列化模板变量失败: %w", err)
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = fmt.Sprintf("%s 策划", sceneLabel(scene))
	}

	plan := &model.AigSchemePlan{
		Scene:       scene,
		Title:       title,
		ProductInfo: strings.TrimSpace(req.ProductInfo),
		Demand:      strings.TrimSpace(req.Demand),
		Materials:   string(materialsJSON),
		Vars:        string(varsJSON),
		TemplateID:  req.TemplateID,
		ModelID:     req.ModelID,
		Model:       strings.TrimSpace(req.Model),
		AspectRatio: strings.TrimSpace(req.AspectRatio),
		Count:       count,
		Status:      model.SchemePlanPlanning,
		CreatedBy:   &userID,
		OrgID:       orgPtr(orgID),
	}
	if err := global.GVA_DB.Create(plan).Error; err != nil {
		return nil, fmt.Errorf("创建策划批次失败: %w", err)
	}

	go s.runPlanning(plan.ID, userID, orgID)
	return plan, nil
}

func sceneLabel(scene string) string {
	for _, item := range (&SchemeService{}).SceneOptions() {
		if item["value"] == scene {
			return item["label"]
		}
	}
	return scene
}

func (s *SchemeService) failPlan(planID uint, msg string) {
	if err := global.GVA_DB.Model(&model.AigSchemePlan{}).Where("id = ?", planID).Updates(map[string]any{
		"status":        model.SchemePlanFailed,
		"error_message": msg,
	}).Error; err != nil {
		global.GVA_LOG.Error("标记策划批次失败状态时写库失败", zap.Uint("planId", planID), zap.Error(err))
	}
}

// runPlanning 调默认对话模型产出方案数组并落库。
func (s *SchemeService) runPlanning(planID, userID, orgID uint) {
	defer func() {
		if r := recover(); r != nil {
			global.GVA_LOG.Error("策划任务 panic", zap.Any("recover", r), zap.Uint("planId", planID))
			s.failPlan(planID, "策划任务异常终止")
		}
	}()

	var plan model.AigSchemePlan
	if err := global.GVA_DB.First(&plan, planID).Error; err != nil {
		global.GVA_LOG.Error("加载策划批次失败", zap.Error(err))
		return
	}

	schemes, err := s.callPlanningModel(&plan)
	if err != nil {
		s.failPlan(planID, err.Error())
		return
	}
	if len(schemes) == 0 {
		s.failPlan(planID, "策划结果为空，请补充产品信息后重试")
		return
	}

	rows := make([]model.AigScheme, 0, len(schemes))
	for i, item := range schemes {
		rows = append(rows, model.AigScheme{
			PlanID:    planID,
			Seq:       i + 1,
			Title:     item.Title,
			Intent:    item.Intent,
			Content:   item.Content,
			Copy:      item.Copy,
			Status:    model.SchemeDraft,
			CreatedBy: &userID,
			OrgID:     orgPtr(orgID),
		})
	}
	if err := global.GVA_DB.Create(&rows).Error; err != nil {
		s.failPlan(planID, "保存方案失败: "+err.Error())
		return
	}

	now := time.Now()
	if err := global.GVA_DB.Model(&model.AigSchemePlan{}).Where("id = ?", planID).Updates(map[string]any{
		"status":       model.SchemePlanReady,
		"completed_at": now,
	}).Error; err != nil {
		s.failPlan(planID, "更新策划完成状态失败: "+err.Error())
	}
}

type planningItem struct {
	Title   string `json:"title"`
	Intent  string `json:"intent"`
	Content string `json:"content"`
	Copy    string `json:"copy"`
}

// callPlanningModel 复用 model_manager 的默认对话模型；素材图以多模态 image_url 一起送进去，
// 这样「参考版式图分析」和「方案策划」合并成一次调用，不用再单开一个 VLM 分析步骤。
func (s *SchemeService) callPlanningModel(plan *model.AigSchemePlan) ([]planningItem, error) {
	m, err := mmsvc.Service.DefaultService.GetDefaultLLM(context.Background())
	if err != nil {
		return nil, fmt.Errorf("未配置对话模型(请在模型管理-默认配置设置对话模型)")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(m.Provider.BaseUrl), "/")
	apiKey := strings.TrimSpace(m.Provider.ApiKey)
	if baseURL == "" || apiKey == "" {
		return nil, fmt.Errorf("默认对话模型服务商未配置网关地址或密钥")
	}

	var slots []request.MaterialSlot
	if err := json.Unmarshal([]byte(plan.Materials), &slots); err != nil {
		return nil, fmt.Errorf("解析策划素材失败: %w", err)
	}
	roleBlock, urls, err := ServiceGroupApp.PromptTemplateService.AssembleMaterials(slots, uintOrZero(plan.CreatedBy), uintOrZero(plan.OrgID))
	if err != nil {
		return nil, err
	}

	sys := fmt.Sprintf(`R Role 角色
你是资深电商视觉策划总监。

T Task 任务
基于给定的商品信息与素材图，产出 %d 条互不重复、各自完整、可直接交付给生图模型执行的方案。
场景要求：%s

C Constraint 约束
1. 每条方案必须明确写出：画面主体与摆放、场景与道具、光影与色调、镜头景别、信息层级、文案内容与排版位置。
2. content 字段是要直接拼进生图提示词的正文，必须是可执行的画面描述，不能写成"建议""可以考虑"这类评论口吻。
3. 所有卖点、参数、文案只能基于给定的商品信息，不得编造价格、折扣、促销、赠品、库存、功效或认证。
4. 不得描述或改写商品包装上的品牌名与 logo 文字；涉及商品外观时写"保持与商品素材图完全一致"。
5. 若提供了参考版式图，方案必须复刻其版式结构与信息层级，只替换商品与文案。
6. %d 条方案之间必须有明确差异，不能只是换个形容词。

F Format 格式
只输出一个 JSON 数组，不要 markdown 代码块，不要任何解释。每个对象严格包含四个字段：
[{"title":"方案标题","intent":"设计意图，给人看的一句话","content":"可直接执行的完整画面描述","copy":"画面文案与排版，没有文案则留空字符串"}]

E Example 示例
[{"title":"核心卖点冲击","intent":"用大字号主标题+产品特写建立第一印象","content":"产品居中偏下占画面约 60%%，正面视角……","copy":"主标题：\"…\"（顶部居中，粗黑体，深色）"}]`,
		plan.Count, scenePlanBrief[plan.Scene], plan.Count)

	userParts := []map[string]any{}
	userText := strings.Join([]string{
		roleBlock,
		"【商品信息与卖点】\n" + fallbackText(plan.ProductInfo, "未提供，只能基于素材图中可见的客观事实策划，不得编造"),
		"【本次画面要求】\n" + fallbackText(plan.Demand, "无额外要求"),
		fmt.Sprintf("【画面比例】%s", fallbackText(plan.AspectRatio, "未指定")),
	}, "\n\n")
	userParts = append(userParts, map[string]any{"type": "text", "text": userText})
	for _, url := range urls {
		userParts = append(userParts, map[string]any{
			"type":      "image_url",
			"image_url": map[string]string{"url": url},
		})
	}

	body := map[string]any{
		"model": m.Name,
		"messages": []map[string]any{
			{"role": "system", "content": sys},
			{"role": "user", "content": userParts},
		},
		"temperature": 0.8,
		"stream":      false,
		// 策划正文很长，留足输出预算：思考型模型把 token 花在思考上会直接导致 JSON 截断
		"max_tokens": 8000,
	}
	bodyBytes, _ := json.Marshal(body)

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 190 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("策划请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBytes, readErr := external_api.ReadAllLimited(resp.Body, external_api.MaxProviderJSONBytes)
	if readErr != nil {
		return nil, fmt.Errorf("读取策划响应失败: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("策划网关返回 %d", resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("解析策划结果失败: %v", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("策划结果为空")
	}

	items, err := parsePlanningItems(parsed.Choices[0].Message.Content)
	if err != nil {
		return nil, err
	}
	if len(items) > plan.Count {
		items = items[:plan.Count]
	}
	return items, nil
}

// parsePlanningItems 解析策划 JSON。
// 与 Meiao 的教训相反：解析失败必须显式报错，绝不静默降级成占位文案——
// 那样用户会拿到一屏「通用结构」方案却以为策划成功了。
func parsePlanningItems(content string) ([]planningItem, error) {
	text := strings.TrimSpace(content)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	left := strings.Index(text, "[")
	right := strings.LastIndex(text, "]")
	if left < 0 || right <= left {
		return nil, errors.New("策划结果不是 JSON 数组，可能被模型截断，请减少方案条数后重试")
	}

	var items []planningItem
	if err := json.Unmarshal([]byte(text[left:right+1]), &items); err != nil {
		return nil, fmt.Errorf("策划结果解析失败(可能被截断)：%v", err)
	}

	out := make([]planningItem, 0, len(items))
	for i, item := range items {
		item.Title = strings.TrimSpace(item.Title)
		item.Intent = strings.TrimSpace(item.Intent)
		item.Content = strings.TrimSpace(item.Content)
		item.Copy = strings.TrimSpace(item.Copy)
		if item.Content == "" {
			continue
		}
		if item.Title == "" {
			item.Title = fmt.Sprintf("方案 %d", i+1)
		}
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, errors.New("策划结果里没有可执行方案正文")
	}
	return out, nil
}

func fallbackText(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func uintOrZero(p *uint) uint {
	if p == nil {
		return 0
	}
	return *p
}

// GetPlan 读取批次与其方案。
func (s *SchemeService) GetPlan(id, userID, orgID uint) (*model.AigSchemePlan, error) {
	var plan model.AigSchemePlan
	if err := scopeSchemeByOwner(global.GVA_DB.Model(&model.AigSchemePlan{}), orgID, userID).
		Where("id = ?", id).First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("策划批次不存在或无权限访问")
		}
		return nil, err
	}
	var schemes []model.AigScheme
	if err := global.GVA_DB.Where("plan_id = ?", id).Order("seq ASC").Find(&schemes).Error; err != nil {
		return nil, err
	}
	plan.Schemes = schemes
	return &plan, nil
}

// ListPlans 分页列出本组织的策划批次。
func (s *SchemeService) ListPlans(req *request.SchemePlanSearchRequest, userID, orgID uint) ([]model.AigSchemePlan, int64, error) {
	db := scopeSchemeByOwner(global.GVA_DB.Model(&model.AigSchemePlan{}), orgID, userID)
	if strings.TrimSpace(req.Scene) != "" {
		db = db.Where("scene = ?", strings.TrimSpace(req.Scene))
	}
	if strings.TrimSpace(req.Status) != "" {
		db = db.Where("status = ?", strings.TrimSpace(req.Status))
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	list := make([]model.AigSchemePlan, 0)
	if err := db.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DeletePlan 删除批次及其方案。
func (s *SchemeService) DeletePlan(id, userID, orgID uint) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var plan model.AigSchemePlan
		if err := scopeSchemeByOwner(tx.Model(&model.AigSchemePlan{}), orgID, userID).
			Where("id = ?", id).First(&plan).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("策划批次不存在或无权限删除")
			}
			return err
		}
		if err := scopeSchemeByOwner(tx.Where("plan_id = ?", id), orgID, userID).
			Delete(&model.AigScheme{}).Error; err != nil {
			return fmt.Errorf("删除策划方案失败: %w", err)
		}
		result := tx.Delete(&plan)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("策划批次不存在或无权限删除")
		}
		return nil
	})
}

// UpdateScheme 允许用户在生图前手改方案正文与文案。
func (s *SchemeService) UpdateScheme(req *request.UpdateSchemeRequest, userID, orgID uint) error {
	updates := map[string]any{
		"title":     strings.TrimSpace(req.Title),
		"intent":    strings.TrimSpace(req.Intent),
		"content":   strings.TrimSpace(req.Content),
		"copy_text": strings.TrimSpace(req.Copy),
	}
	result := scopeSchemeByOwner(global.GVA_DB.Model(&model.AigScheme{}), orgID, userID).
		Where("id = ?", req.ID).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("方案不存在或无权限修改")
	}
	return nil
}

// GenerateSchemes 勾选后批量生图：每条方案 = 一次生图任务。
// 方案正文拼进生图提示词模板的 {{画面要求}} 位，素材角色沿用策划时那一批，保证策划与生图看到同一批图。
func (s *SchemeService) GenerateSchemes(req *request.GenerateSchemesRequest, userID, orgID uint) (int, error) {
	plan, err := s.GetPlan(req.PlanID, userID, orgID)
	if err != nil {
		return 0, err
	}
	if plan.Status != model.SchemePlanReady {
		return 0, fmt.Errorf("策划尚未完成，无法生图")
	}

	wanted := make(map[uint]struct{}, len(req.SchemeIDs))
	for _, id := range req.SchemeIDs {
		wanted[id] = struct{}{}
	}

	var slots []request.MaterialSlot
	if err := json.Unmarshal([]byte(plan.Materials), &slots); err != nil {
		return 0, fmt.Errorf("解析策划素材失败: %w", err)
	}
	vars := map[string]string{}
	if err := json.Unmarshal([]byte(plan.Vars), &vars); err != nil {
		return 0, fmt.Errorf("解析策划变量失败: %w", err)
	}

	genModel := strings.TrimSpace(req.Model)
	genModelID := req.ModelID
	if genModel == "" {
		genModel = plan.Model
	}
	if genModelID == 0 {
		genModelID = plan.ModelID
	}
	if genModel == "" {
		return 0, fmt.Errorf("请选择生图模型")
	}
	ratio := strings.TrimSpace(req.AspectRatio)
	if ratio == "" {
		ratio = plan.AspectRatio
	}
	if ratio == "" {
		ratio = "1:1"
	}

	submitted := 0
	for _, scheme := range plan.Schemes {
		if len(wanted) > 0 {
			if _, ok := wanted[scheme.ID]; !ok {
				continue
			}
		}
		if scheme.Status == model.SchemeGenerating {
			continue
		}

		// 每条方案独立一份变量表，把方案正文与文案灌进模板占位
		schemeVars := make(map[string]string, len(vars)+4)
		for k, v := range vars {
			schemeVars[k] = v
		}
		schemeVars["产品信息"] = plan.ProductInfo
		schemeVars["画面比例"] = ratio
		schemeVars["画面要求"] = buildSchemeDemand(plan.Demand, &scheme)

		assembled, err := ServiceGroupApp.PromptTemplateService.BuildPrompt(request.AssemblePromptRequest{
			TemplateID: plan.TemplateID,
			Prompt:     schemeDirectPrompt(plan.TemplateID, &scheme),
			Vars:       schemeVars,
			Materials:  slots,
		}, userID, orgID)
		if err != nil {
			s.markSchemeFailed(scheme.ID, err.Error())
			continue
		}

		action := "generate"
		if len(assembled.ImageUrls) > 0 {
			action = "edit"
		}
		created, err := ServiceGroupApp.AiImageService.CreateAiImage(&request.CreateAiImageRequest{
			ModelID:     genModelID,
			Model:       genModel,
			Action:      action,
			Prompt:      assembled.Prompt,
			ImageUrls:   assembled.ImageUrls,
			AspectRatio: ratio,
			BizRef:      fmt.Sprintf("aig_scheme:%d", scheme.ID),
		}, userID, orgID)
		if err != nil {
			s.markSchemeFailed(scheme.ID, err.Error())
			continue
		}

		imageID := created.ID
		if err := global.GVA_DB.Model(&model.AigScheme{}).Where("id = ?", scheme.ID).Updates(map[string]any{
			"selected":      true,
			"status":        model.SchemeGenerating,
			"image_id":      imageID,
			"error_message": "",
		}).Error; err != nil {
			s.markSchemeFailed(scheme.ID, "关联生图任务失败: "+err.Error())
			continue
		}
		submitted++
	}

	if submitted == 0 {
		return 0, fmt.Errorf("没有可提交的方案")
	}
	return submitted, nil
}

// schemeDirectPrompt 没选模板时，方案正文本身就是提示词。
func schemeDirectPrompt(templateID uint, scheme *model.AigScheme) string {
	if templateID > 0 {
		return ""
	}
	parts := []string{scheme.Content}
	if scheme.Copy != "" {
		parts = append(parts, "【画面文案与排版】\n"+scheme.Copy)
	}
	return strings.Join(parts, "\n\n")
}

func buildSchemeDemand(planDemand string, scheme *model.AigScheme) string {
	parts := make([]string, 0, 3)
	if strings.TrimSpace(planDemand) != "" {
		parts = append(parts, strings.TrimSpace(planDemand))
	}
	parts = append(parts, scheme.Content)
	if scheme.Copy != "" {
		parts = append(parts, "画面文案与排版："+scheme.Copy)
	}
	return strings.Join(parts, "\n")
}

func (s *SchemeService) markSchemeFailed(schemeID uint, msg string) {
	if err := global.GVA_DB.Model(&model.AigScheme{}).Where("id = ?", schemeID).Updates(map[string]any{
		"status":        model.SchemeFailed,
		"error_message": msg,
	}).Error; err != nil {
		global.GVA_LOG.Error("标记策划方案失败状态时写库失败", zap.Uint("schemeId", schemeID), zap.Error(err))
	}
}

// SyncSchemeResults 把生图任务的终态回写到方案行。
// 生图是异步的，方案卡要显示结果就得对账；这里按 image_id 批量拉一次，避免给生图链路加耦合。
func (s *SchemeService) SyncSchemeResults(planID, userID, orgID uint) error {
	var schemes []model.AigScheme
	if err := scopeSchemeByOwner(global.GVA_DB.Model(&model.AigScheme{}), orgID, userID).
		Where("plan_id = ? AND status = ? AND image_id IS NOT NULL", planID, model.SchemeGenerating).
		Find(&schemes).Error; err != nil {
		return err
	}
	if len(schemes) == 0 {
		return nil
	}

	ids := make([]uint, 0, len(schemes))
	for _, scheme := range schemes {
		ids = append(ids, *scheme.ImageID)
	}
	var images []model.AiImage
	if err := global.GVA_DB.Where("id IN ?", ids).Find(&images).Error; err != nil {
		return err
	}
	byID := make(map[uint]model.AiImage, len(images))
	for _, image := range images {
		byID[image.ID] = image
	}

	for _, scheme := range schemes {
		image, ok := byID[*scheme.ImageID]
		if !ok {
			continue
		}
		switch image.Status {
		case model.StatusCompleted:
			var results []string
			if err := json.Unmarshal([]byte(image.ResultImages), &results); err != nil {
				return fmt.Errorf("解析生图任务 %d 结果失败: %w", image.ID, err)
			}
			first := ""
			if len(results) > 0 {
				first = results[0]
			}
			if err := global.GVA_DB.Model(&model.AigScheme{}).Where("id = ?", scheme.ID).Updates(map[string]any{
				"status":       model.SchemeCompleted,
				"result_image": first,
			}).Error; err != nil {
				return fmt.Errorf("回写策划方案 %d 完成状态失败: %w", scheme.ID, err)
			}
		case model.StatusFailed:
			if err := global.GVA_DB.Model(&model.AigScheme{}).Where("id = ?", scheme.ID).Updates(map[string]any{
				"status":        model.SchemeFailed,
				"error_message": image.ErrorMessage,
			}).Error; err != nil {
				return fmt.Errorf("回写策划方案 %d 失败状态失败: %w", scheme.ID, err)
			}
		}
	}
	return nil
}
