package service

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"

// canonicalAnalyzeFields is the server-owned 11-category, 60-dimension contract.
// Client-supplied names, classes and hints are never used to construct model instructions.
var canonicalAnalyzeFields = []request.AnalyzeField{
	{Key: "styleOverall", Name: "整体风格", Hint: "国风/轻奢/极简/INS/法式/中式复古/森系/国潮", Cls: "B"},
	{Key: "styleTag", Name: "风格标签", Hint: "高级感/仪式感/浪漫感/氛围感/治愈感/复古感", Cls: "B"},
	{Key: "toneWord", Name: "调性关键词", Hint: "高端/平价/年轻化/复古/文艺/商务", Cls: "B"},
	{Key: "mainColor", Name: "主色调", Hint: "红/金/白/黑/莫兰迪/马卡龙/大地色，占比至少70%", Cls: "B"},
	{Key: "assistColor", Name: "辅助色", Hint: "占比10%到30%，平衡画面", Cls: "B"},
	{Key: "accentColor", Name: "点缀色", Hint: "不超过10%，突出卖点或按钮", Cls: "B"},
	{Key: "colorCount", Name: "色彩数量", Hint: "1/2/3/3+色，高客单不超过3色", Cls: "B"},
	{Key: "saturation", Name: "饱和度", Hint: "高饱和抓眼，低饱和显高级", Cls: "B"},
	{Key: "brightness", Name: "明度", Hint: "高亮/暗调/中调", Cls: "B"},
	{Key: "warmth", Name: "冷暖倾向", Hint: "暖色温馨喜庆，冷色清爽高级", Cls: "B"},
	{Key: "colorLogic", Name: "配色逻辑", Hint: "同色系/撞色/邻近色/对比色", Cls: "B"},
	{Key: "colorEmotion", Name: "色彩情绪", Hint: "喜庆/浪漫/高级/治愈/活力/沉稳", Cls: "B"},
	{Key: "subjectPos", Name: "主体位置", Hint: "居中/偏左/偏右/偏上/偏下", Cls: "A"},
	{Key: "compose", Name: "构图方式", Hint: "三角/对角线/黄金分割/对称/放射/框架", Cls: "A"},
	{Key: "layout", Name: "版式布局", Hint: "左文右图/上文下图/上文右图/纯图无文案", Cls: "A"},
	{Key: "whitespace", Name: "留白比例", Hint: "10%到80%，越多越高级", Cls: "A"},
	{Key: "focus", Name: "视觉重心", Hint: "产品/文案/场景/价格/卖点", Cls: "A"},
	{Key: "layer", Name: "层级关系", Hint: "前景/中景/背景，前虚-中实-后虚", Cls: "A"},
	{Key: "sightFlow", Name: "视线流向", Hint: "Z型/F型/对角线/中心辐射", Cls: "A"},
	{Key: "guide", Name: "视觉引导", Hint: "箭头/光束/线条/手势/光影", Cls: "A"},
	{Key: "ratio", Name: "产品占比", Hint: "建议至少50%，避免喧宾夺主", Cls: "A"},
	{Key: "state", Name: "展示状态", Hint: "静态/动态/悬浮/摆拍/手持", Cls: "A"},
	{Key: "complete", Name: "展示完整度", Hint: "全展示/局部特写/细节放大", Cls: "A"},
	{Key: "angle", Name: "产品角度", Hint: "正面/45度/俯拍/仰拍/侧拍/微距", Cls: "B"},
	{Key: "special", Name: "特殊展示", Hint: "开合/爆炸图/结构拆解/尺寸对比", Cls: "A"},
	{Key: "material", Name: "材质表现", Hint: "纸质/丝绸/金属/亚克力/布艺/木质", Cls: "B"},
	{Key: "surface", Name: "表面质感", Hint: "哑光/亮光/磨砂/覆膜/烫金/UV/压纹/浮雕", Cls: "B"},
	{Key: "craft", Name: "工艺展示", Hint: "烫金/UV/压纹/镂空/刺绣/印刷", Cls: "B"},
	{Key: "detail", Name: "细节清晰度", Hint: "高/中/低，避免发虚", Cls: "B"},
	{Key: "shotSize", Name: "景别", Hint: "大景/中景/特写/微距", Cls: "B"},
	{Key: "camera", Name: "机位", Hint: "平视/仰拍/俯拍/侧拍", Cls: "B"},
	{Key: "lens", Name: "焦段感", Hint: "广角/标准/长焦，标准无畸变", Cls: "B"},
	{Key: "dof", Name: "景深", Hint: "大景深背景清晰/小景深背景虚化", Cls: "B"},
	{Key: "lightDir", Name: "光源方向", Hint: "左/右/顶/侧/逆/顺光", Cls: "B"},
	{Key: "lightType", Name: "光线类型", Hint: "柔光/硬光/混合光", Cls: "B"},
	{Key: "shadow", Name: "阴影表现", Hint: "无/自然/硬阴影", Cls: "B"},
	{Key: "highlight", Name: "高光处理", Hint: "强/弱/无高光", Cls: "B"},
	{Key: "contrast", Name: "明暗对比", Hint: "高对比抓眼/低对比高级", Cls: "B"},
	{Key: "bgType", Name: "背景类型", Hint: "纯色/实景空间/搭景摄影/概念氛围/混合", Cls: "B"},
	{Key: "tableLayer", Name: "承载层(桌面)", Hint: "布艺/木纹/亚克力/大理石/金属/皮革", Cls: "B"},
	{Key: "envLayer", Name: "环境层(背景板)", Hint: "棉布/纸背景/渐变板/柔焦布景", Cls: "B"},
	{Key: "propLayer", Name: "点缀层(道具)", Hint: "花/丝带/光斑/喜字/蜡烛/礼盒堆叠", Cls: "A"},
	{Key: "spaceVF", Name: "空间虚实", Hint: "实焦产品、虚焦背景，对比越强主体越突出", Cls: "B"},
	{Key: "density", Name: "元素疏密", Hint: "极简不超过3个/场景不超过5个/留白款无多余", Cls: "B"},
	{Key: "atmosphere", Name: "氛围特征", Hint: "温暖/冷感/梦幻/高级/活泼/简约", Cls: "B"},
	{Key: "title", Name: "主标题", Hint: "核心卖点不超过10字，字体最大", Cls: "C"},
	{Key: "subtitle", Name: "副标题", Hint: "辅助卖点/场景/利益点", Cls: "C"},
	{Key: "sellType", Name: "卖点类型", Hint: "功能/情感/差异化卖点", Cls: "A"},
	{Key: "wordCount", Name: "字数", Hint: "主图文案建议不超过20字", Cls: "A"},
	{Key: "fontStyle", Name: "字体风格", Hint: "黑体/宋体/书法体/圆体/手写体", Cls: "A"},
	{Key: "fontColor", Name: "字体颜色", Hint: "金/红/黑/白/品牌色，对比足够", Cls: "A"},
	{Key: "fontLevel", Name: "字体层级", Hint: "一级主标/二级副标/三级利益点", Cls: "A"},
	{Key: "useScene", Name: "使用场景", Hint: "婚礼/订婚/回礼/生日/纪念日", Cls: "B"},
	{Key: "giftScene", Name: "礼赠/节庆场景", Hint: "伴手礼/回礼/商务礼/春节/情人节", Cls: "B"},
	{Key: "sceneLevel", Name: "场景等级", Hint: "白底/半场景/全场景", Cls: "B"},
	{Key: "sellCount", Name: "核心卖点数量", Hint: "聚焦1到2个，避免过载", Cls: "A"},
	{Key: "priceAnchor", Name: "价格锚点", Hint: "原价到现价/划线价/到手价", Cls: "C"},
	{Key: "trust", Name: "信任背书", Hint: "认证/质检/销量/评价，小图标不遮主体", Cls: "C"},
	{Key: "cta", Name: "行动引导", Hint: "立即购买/加购，低客单适用", Cls: "A"},
	{Key: "emotion", Name: "主打情绪", Hint: "仪式感/高级感/浪漫感/珍藏感/幸福感/面子", Cls: "B"},
}

func CanonicalAnalyzeFields() []request.AnalyzeField {
	return append([]request.AnalyzeField(nil), canonicalAnalyzeFields...)
}

func canonicalFieldByKey() map[string]request.AnalyzeField {
	out := make(map[string]request.AnalyzeField, len(canonicalAnalyzeFields))
	for _, field := range canonicalAnalyzeFields {
		out[field.Key] = field
	}
	return out
}

func evidenceDimensionForField(key string) string {
	switch key {
	case "mainColor", "assistColor", "accentColor", "colorCount", "saturation", "brightness", "warmth", "colorLogic", "colorEmotion":
		return "colorSystem"
	case "material", "surface", "craft", "detail":
		return "materialTexture"
	case "lightDir", "lightType", "shadow", "highlight", "contrast":
		return "lighting"
	case "bgType", "tableLayer", "envLayer", "spaceVF", "density":
		return "backgroundEnvironment"
	case "angle", "shotSize", "camera", "lens", "dof":
		return "composition"
	case "useScene", "giftScene", "sceneLevel":
		return "sceneSemantics"
	case "styleOverall", "styleTag", "toneWord", "atmosphere", "emotion":
		return "emotionalTone"
	default:
		return "subjectPresentation"
	}
}
