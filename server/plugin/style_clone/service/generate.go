package service

import (
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	imageRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	imageService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/response"
	"go.uber.org/zap"
)

// BatchService 批量出图：把用户产品保真地摆进参考风格的场景里，一次出多版。
//
// 不自己起生成链路，而是逐版下发给 ai_image_gen 的 CreateAiImage——
// 任务落库、异步执行、积分扣费、SSE 通知、生成历史全部复用，且出图耗时不占 HTTP 连接。
type BatchService struct{}

// bizRefStyleClone 生成历史按来源过滤用；让本插件产出的图能在生成页单独筛出来。
const bizRefStyleClone = "style_clone"

// presentationVariants 每个展示模式都有自己的 A 类构图变化。
// 服装不再复用静物的悬浮/平铺模板，家具也不会被人物遮挡或被模型重绘成另一件产品。
var presentationVariants = map[string][]string{
	displayModeModelWorn: {
		"真人模特全身入镜，在真实场景中自然站立或缓步行走，完整展示产品穿着后的正面廓形与长度",
		"真人模特四分之三身入镜，身体略微转向镜头，以自然动作展示产品正面和侧面结构",
		"真人模特在场景中做符合产品用途的轻微动态动作，产品仍完整清楚，不被手臂、头发或道具遮挡",
		"真人模特正面平视站立，使用克制的编辑式构图和留白，重点表现版型、材质与穿着比例",
		"真人模特侧前方行走，镜头捕捉自然垂坠与动态褶皱，同时保持产品全部关键结构可辨认",
		"真人模特在环境中短暂停驻，三分之二身构图，产品占据主要视觉面积",
		"双机位感的正面主视角，真人模特自然伸展，产品轮廓完整且与背景形成明确层次",
		"真人模特靠近场景中的真实承载物但不倚压产品，光影突出材质和结构细节",
	},
	displayModeHumanInteraction: {
		"符合目标人群的真人正在自然使用、手持或携带产品，动作符合真实功能，产品完整清楚",
		"人物与产品形成明确使用关系，采用四分之三侧面构图，手部位置自然且不遮挡关键结构",
		"真实生活方式场景中的使用瞬间，人物是关系载体，产品仍是画面视觉中心",
		"近中景记录人物操作产品的关键动作，产品结构、接口和使用方向准确",
		"人物自然移动并携带产品，镜头保留产品正面与侧面识别特征",
		"人物在环境中停留并使用产品，背景退让，避免无意义摆拍",
		"轻微俯视的人物互动场景，产品完整入镜，手部与产品接触关系真实",
		"平视编辑摄影构图，人物动作克制，产品用途一眼可理解",
	},
	displayModeNoPeopleScene: {
		"产品完整置于符合用途的真实环境中，正面平视，所有结构与支撑关系清晰，无人物",
		"产品以四分之三侧前方角度完整入镜，展示正面、侧面和真实落地关系，无人物遮挡",
		"产品居中略偏下，场景保留纵深和适量留白，几何结构不得改变，无人物",
		"产品在真实使用位置中完整展示，镜头高度符合日常观察视角，不增删任何部件",
		"产品正面主视角配合轻微侧光，场景道具数量克制且不接触关键结构，无人物",
		"产品与环境形成自然尺度关系，广角感克制无畸变，完整保留支撑和连接关系",
		"产品位于黄金分割位置，背景体现使用语义，主体完整、无遮挡、无人物",
		"产品完整陈列在真实承载面上，前中后景层次明确，不悬浮、不变形、无人物",
	},
	displayModeProductOnly: {
		"产品居中、正面平视、三角构图，背景大面积留白",
		"产品偏左放置、右侧留出文案区，对角线构图带纵深",
		"产品以四分之三角度完整展示，浅景深背景突出材质细节",
		"产品偏右下、黄金分割位，左上留白，光影从左上打入",
		"产品居中略偏下、对称构图，前景仅加少量同色系道具",
		"产品正面微仰视，背景中心引导视线但不制造悬浮假象",
		"产品置于画面下三分之一，上方保留场景氛围，主体完整落地",
		"产品完整置于承载面，轻微俯拍，道具沿边缘退让",
	},
}

const productFidelityBlock = `【产品事实优先】用户上传的产品图是产品外观的唯一事实来源；参考图只提供视觉风格，不能提供产品、人物身份、品牌或独特道具。
【产品硬锁定】必须保持产品图中可见的颜色、版型或几何结构、材质、纹理、部件数量、连接关系、开合方式、配件、标签与主要识别特征。不得改色、改版、增删部件、替换材质或重绘成同类的另一件产品。
【真实融合】产品与人物或场景的透视、受光、接触、遮挡和尺度关系必须物理合理，不能像抠图贴片。服装允许产生穿着所必需的自然褶皱，但不能改变设计和版型。`

const negativeBlock = "产品变形、比例失真、颜色偏移、材质错乱、结构或部件被增删、包装文字或 Logo 被改写涂抹、出现其他品牌标识、产品像贴图浮在背景上、画面模糊脏乱"

// BatchGenerate 下发 N 版出图任务。
func (s *BatchService) BatchGenerate(req *request.BatchGenerateRequest, userID, orgID uint) (*response.BatchGenerateResponse, error) {
	stylePrompt, table, err := resolveStyleForGeneration(req, userID, orgID)
	if err != nil {
		return nil, err
	}
	productImageURLs := (&request.AnalyzeProductRequest{ImageURLs: req.ProductImageUrls}).NormalizedImageURLs()
	if len(productImageURLs) < 1 || len(productImageURLs) > 5 {
		return nil, fmt.Errorf("批量出图需要 1-5 张有效产品图")
	}
	if err := imageService.ValidateUserImageURLs(productImageURLs...); err != nil {
		return nil, err
	}
	if req.ProductAnalysis == nil {
		return nil, fmt.Errorf("缺少产品语义识别结果，请先点击「识别产品与展示方式」")
	}
	if err := verifyProductAnalysisProof(
		req.ProductAnalysisProof, userID, orgID, productImageURLs, req.ProductInfo, *req.ProductAnalysis,
	); err != nil {
		return nil, err
	}
	if err := validateProductPresentationConfidence(*req.ProductAnalysis, req.DisplayMode); err != nil {
		return nil, err
	}
	displayMode, err := resolveDisplayMode(req.DisplayMode, *req.ProductAnalysis)
	if err != nil {
		return nil, err
	}

	items := make([]response.BatchGenerateItem, 0, req.Count)
	var firstErr error
	for i := 0; i < req.Count; i++ {
		prompt := buildVariantPrompt(stylePrompt, req, displayMode, i)
		created, err := imageService.ServiceGroupApp.AiImageService.CreateAiImage(&imageRequest.CreateAiImageRequest{
			ModelID:     req.ModelID,
			Model:       req.Model,
			Action:      "edit", // 必须走图像编辑：产品图作为输入图，模型才能保住产品真实外观
			Prompt:      prompt,
			ImageUrls:   productImageURLs,
			AspectRatio: req.AspectRatio,
			BizRef:      bizRefStyleClone,
		}, userID, orgID)
		if err != nil {
			// 单版失败不放弃整批：已下发的版本继续跑，最后再把第一个错误报给用户
			global.GVA_LOG.Error("风格复制批量出图下发失败",
				zap.Int("variantIndex", i), zap.Uint("userID", userID),
				zap.Uint("orgID", orgID), zap.Uint("styleTableID", req.StyleTableID),
				zap.Error(err))
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		items = append(items, response.BatchGenerateItem{TaskID: created.ID, Prompt: prompt})
	}

	if len(items) == 0 {
		if firstErr != nil {
			return nil, fmt.Errorf("出图任务下发失败: %w", firstErr)
		}
		return nil, fmt.Errorf("出图任务下发失败")
	}

	if table != nil {
		// 使用计数是 best-effort：失败不影响已下发的出图，但必须留痕
		if err := global.GVA_DB.Model(&model.StyleTable{}).Where("id = ?", table.ID).
			UpdateColumn("usage_count", global.GVA_DB.Raw("usage_count + ?", len(items))).Error; err != nil {
			global.GVA_LOG.Warn("累加风格表格使用次数失败: "+err.Error(), zap.Uint("styleTableID", table.ID))
		}
	}
	return &response.BatchGenerateResponse{Items: items}, nil
}

// resolveStyleForGeneration is the only style-source gate used by batch generation.
// Official rules come from the catalog; saved rules retain their owner scope.
func resolveStyleForGeneration(req *request.BatchGenerateRequest, userID, orgID uint) (string, *model.StyleTable, error) {
	preset, err := Service.Preset.Resolve(req)
	if err != nil {
		return "", nil, err
	}
	if preset != nil {
		return preset.StylePrompt, nil, nil
	}
	var table *model.StyleTable
	stylePrompt := strings.TrimSpace(req.StylePrompt)
	if req.StyleTableID > 0 {
		row, err := Service.Table.Get(req.StyleTableID, userID, orgID)
		if err != nil {
			return "", nil, err
		}
		table = row
		stylePrompt = resolveBatchStylePrompt(req.StylePrompt, row)
	}
	if stylePrompt == "" {
		return "", nil, fmt.Errorf("缺少风格规则，请从风格库选择或上传参考图反推")
	}
	return stylePrompt, table, nil
}

func resolveBatchStylePrompt(clientPrompt string, table *model.StyleTable) string {
	if table != nil {
		return strings.TrimSpace(table.StylePrompt)
	}
	return strings.TrimSpace(clientPrompt)
}

// buildVariantPrompt 组装第 index 版的完整提示词。
// 注意不要在这里加「不得出现 AI 生成角标」——CreateAiImage 内部统一走 aimedia.WithoutVisibleAIMark，
// 两处都写会让同一条约束在提示词里出现两遍。
func buildVariantPrompt(stylePrompt string, req *request.BatchGenerateRequest, displayMode string, index int) string {
	analysis := req.ProductAnalysis
	sections := []string{stylePrompt}
	if analysis != nil {
		sections = append(sections, buildProductSemanticsBlock(*analysis, displayMode))
	}
	sections = append(sections, productFidelityBlock, presentationRequirement(displayMode, analysis))

	variants := presentationVariants[displayMode]
	if len(variants) == 0 {
		variants = presentationVariants[displayModeProductOnly]
	}
	variant := variants[index%len(variants)]
	sections = append(sections, fmt.Sprintf("【本版构图】第 %d 版：%s", index+1, variant))

	if info := strings.TrimSpace(req.ProductInfo); info != "" {
		sections = append(sections, "【产品信息】"+info+"\n只能使用这里给出的信息，不得编造价格、折扣、促销、赠品、功效或认证。")
	}

	if req.TextMode == "withText" {
		sections = append(sections, "【文字】画面可排布简短中文文案，只能取自上面的产品信息；文字排版整洁、不遮挡产品主体。")
	} else {
		sections = append(sections, "【文字】纯画面，不要出现任何文字、标题、价格或水印。")
	}

	sections = append(sections, "请严格避免："+negativeBlockForMode(displayMode))
	return strings.Join(sections, "\n\n")
}

func negativeBlockForMode(mode string) string {
	switch mode {
	case displayModeModelWorn:
		return negativeBlock + "、错误穿戴、空心衣物、无人穿着的服装摆拍、模特只站在产品旁边"
	case displayModeHumanInteraction:
		return negativeBlock + "、错误手势、错误使用方向、人物只站在产品旁边、手部遮挡产品关键结构"
	case displayModeNoPeopleScene:
		return negativeBlock + "、出现人物、几何结构重设计、支撑或连接关系改变"
	default:
		return negativeBlock + "、无依据增加人物、产品悬浮、道具遮挡产品关键结构"
	}
}

func resolveDisplayMode(requested string, analysis model.ProductSemanticAnalysis) (string, error) {
	mode := strings.TrimSpace(requested)
	if mode == "" || mode == displayModeAuto {
		mode = analysis.RecommendedMode
	}
	if _, ok := presentationVariants[mode]; !ok {
		return "", fmt.Errorf("无效展示方式 %q，请重新识别产品或选择展示方式", mode)
	}
	return mode, nil
}

func validateProductPresentationConfidence(analysis model.ProductSemanticAnalysis, requested string) error {
	if analysis.Confidence < 0.55 && (requested == "" || requested == displayModeAuto) {
		return fmt.Errorf("产品识别置信度较低，请补充产品信息后重新识别，或手动选择展示方式")
	}
	return nil
}

func buildProductSemanticsBlock(analysis model.ProductSemanticAnalysis, displayMode string) string {
	lines := []string{
		"【产品语义】产品类型：" + analysis.ProductType,
		"目标使用者：" + analysis.TargetAudience,
		"展示方式：" + displayModeLabel(displayMode),
	}
	if analysis.ModelProfile != "" && (displayMode == displayModeModelWorn || displayMode == displayModeHumanInteraction) {
		lines = append(lines, "人物约束："+analysis.ModelProfile)
	}
	if len(analysis.MustPreserve) > 0 {
		lines = append(lines, "必须保留："+strings.Join(analysis.MustPreserve, "；"))
	}
	if len(analysis.ForbiddenChanges) > 0 {
		lines = append(lines, "禁止改变："+strings.Join(analysis.ForbiddenChanges, "；"))
	}
	return strings.Join(lines, "\n")
}

func presentationRequirement(displayMode string, analysis *model.ProductSemanticAnalysis) string {
	switch displayMode {
	case displayModeModelWorn:
		childRule := ""
		if analysis != nil && analysis.ProductCategory == productCategoryChildApparel {
			childRule = "必须使用年龄与产品目标尺码匹配的儿童模特，健康自然、姿态得体。"
		}
		return "【人物与产品关系】必须由符合目标人群的真人模特实际、完整、正确地穿着或佩戴该产品。产品必须被人体自然撑起并形成真实穿着褶皱，不得生成悬浮、挂拍、平铺、空心衣物或模特站在产品旁边。" + childRule + "不得复制参考图人物脸部或身份。"
	case displayModeHumanInteraction:
		return "【人物与产品关系】必须让符合目标人群的真人以正确方式实际使用、手持或携带产品，接触点、手部动作、尺度和功能关系真实；不得只把人物放在产品旁边，不得复制参考图人物脸部或身份。"
	case displayModeNoPeopleScene:
		return "【无人使用场景】画面不得出现人物。产品必须完整入镜并处于符合用途的真实环境；严格保持板件数量、连接关系、支撑、接口、杯架、轮脚或其他结构，不能为适配场景而重设计产品。"
	default:
		return "【产品静物】画面不依赖人物，产品完整、自然地置于符合用途的承载面或环境中；不得悬浮，不得用道具遮挡产品关键结构。"
	}
}

func displayModeLabel(mode string) string {
	switch mode {
	case displayModeModelWorn:
		return "真人上身/佩戴"
	case displayModeHumanInteraction:
		return "人物真实互动"
	case displayModeNoPeopleScene:
		return "无人物真实使用场景"
	default:
		return "产品静物"
	}
}
