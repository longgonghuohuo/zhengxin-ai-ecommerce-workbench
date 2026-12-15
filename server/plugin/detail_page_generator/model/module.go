package model

// MaxModules caps how many detail modules one module-mode task may request.
// Every module costs one image generation call and the worker runs them
// serially, so the cap bounds both wall-clock time and blast radius.
const MaxModules = 8

// DetailModule describes one composable section of an e-commerce detail page.
// PromptFragment states the visual job of the section and is spliced into the
// per-result generation prompt.
type DetailModule struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Subtitle       string `json:"subtitle"`
	PromptFragment string `json:"-"`
}

var detailModules = []DetailModule{
	{
		Code: "hero", Name: "首屏主视觉", Subtitle: "传递核心价值",
		PromptFragment: "这是详情页首屏。商品居中占据画面主要面积，背景干净且有质感，整体第一眼就能看出这是什么商品、解决什么问题。构图克制，不堆砌元素。",
	},
	{
		Code: "selling_point", Name: "核心卖点图", Subtitle: "突出差点优势",
		PromptFragment: "围绕商品最核心的一个卖点组织画面，用特写、对比或指示线把这个卖点在视觉上放大，让人一眼看到它比同类商品强在哪里。",
	},
	{
		Code: "usage_scene", Name: "使用场景图", Subtitle: "呈现真实使用场景",
		PromptFragment: "把商品放进真实的使用环境里，环境要与商品的目标用户和使用时机吻合。商品仍是画面主角，环境负责说明「什么时候用、谁在用」。",
	},
	{
		Code: "multi_angle", Name: "多角度图", Subtitle: "多角度呈现外观",
		PromptFragment: "在同一画面中以网格或环绕方式呈现商品的多个角度（正面、侧面、背面、俯视等），各角度的商品必须是同一件、比例一致、光源统一。",
	},
	{
		Code: "ambience", Name: "场景氛围图", Subtitle: "展示使用场景",
		PromptFragment: "偏氛围与调性的一张图，弱化参数、强化情绪。用光线、色调和环境营造商品所属的生活方式，商品自然融入而不是硬贴上去。",
	},
	{
		Code: "detail_closeup", Name: "商品细节图", Subtitle: "放大材质与工艺",
		PromptFragment: "微距特写商品的关键局部——材质纹理、接缝、按键、涂层或做工细节。景深浅，质感清晰，让人相信用料扎实。",
	},
	{
		Code: "brand_story", Name: "品牌故事图", Subtitle: "传达品牌理念",
		PromptFragment: "以品牌调性为主的一张图，画面安静、留白充足，商品作为品牌理念的载体出现，而不是促销主体。",
	},
	{
		Code: "size_spec", Name: "尺寸/容量/尺码图", Subtitle: "展示规格信息",
		PromptFragment: "以规格示意为主：商品配尺寸标注线、参照物或容量示意，让人对大小有直观概念。只标注能从产品图确认的尺寸关系，不要编造具体数值。",
	},
	{
		Code: "comparison", Name: "效果对比图", Subtitle: "使用前后效果对比",
		PromptFragment: "左右或上下分栏的对比画面，一侧是使用前状态、一侧是使用后状态，两侧的拍摄角度、光线和构图保持一致，差异只来自商品带来的效果。",
	},
	{
		Code: "spec_table", Name: "详细规格/参数表", Subtitle: "展示详细商品数据",
		PromptFragment: "以规格表为主体的版式：清晰的表格或参数列表区，配一张小的商品示意图。表格结构规整、行列对齐。只列能从产品图确认的项目，不要编造参数值。",
	},
	{
		Code: "craft", Name: "工艺制作图", Subtitle: "展示工艺制作过程",
		PromptFragment: "呈现商品的制作或加工过程，例如材料、工序步骤或工匠操作的画面，传达「怎么做出来的」，强调工艺可信度。",
	},
	{
		Code: "accessory", Name: "配件/赠品图", Subtitle: "明确收货的所有物品",
		PromptFragment: "平铺展示开箱后能拿到的全部物品：主体商品加配件、说明书、收纳件等，逐件分开摆放、互不遮挡，一眼数得清数量。只呈现产品图中确实存在的物件。",
	},
	{
		Code: "series", Name: "系列展示图", Subtitle: "多色或多SKU展示",
		PromptFragment: "并排展示同一商品的多个配色或型号，形态完全一致、只有颜色或规格不同，排列整齐、间距均匀、光线统一。",
	},
	{
		Code: "ingredient", Name: "商品成分图", Subtitle: "展示配方/材质/成分",
		PromptFragment: "把商品与其核心成分或材质原料并置呈现，例如原料实物、材质剖面或成分示意，说明「由什么构成」。不要编造未知成分名称。",
	},
	{
		Code: "warranty", Name: "售后保障图", Subtitle: "说明质保退换政策",
		PromptFragment: "以信任感为主的版式：干净的背景、保障图标区和商品小图，整体传达质保与售后承诺。不要写出具体的天数、金额或法律条款。",
	},
	{
		Code: "usage_tips", Name: "使用建议图", Subtitle: "商品使用的注意事项",
		PromptFragment: "分步骤或分要点地呈现商品的正确使用方式与注意事项，步骤之间有清晰的视觉顺序，画面简洁、指示明确。",
	},
}

// Modules returns a copy of the built-in detail module library.
func Modules() []DetailModule {
	list := make([]DetailModule, len(detailModules))
	copy(list, detailModules)
	return list
}

// FindModule looks up one module by code.
func FindModule(code string) (DetailModule, bool) {
	for _, module := range detailModules {
		if module.Code == code {
			return module, true
		}
	}
	return DetailModule{}, false
}
