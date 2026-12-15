package service

import (
	"fmt"
	"sort"

	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/response"
)

type FissionDirection struct {
	ID    string
	Label string
	Hint  string
	Brief string
}

type BenefitOption struct {
	Code   string
	Combo  string
	Bottom string
}

type OptionMenus struct {
	Titles   []string
	Benefits []BenefitOption
	Prices   []string
	Layouts  []string
}

type RulePack struct {
	ID                    string
	Name                  string
	Description           string
	ProductFacts          string
	BannedTerms           []string
	CopyRules             []string
	MaxBlockChars         int
	VisualRules           []string
	FidelityRules         []string
	Directions            []FissionDirection
	OptionMenus           OptionMenus
	BannedBackgroundTerms []string
	NegativePrompt        string
}

var rulePacks = map[string]RulePack{
	"generic": {
		ID: "generic", Name: "通用电商主图",
		Description: "文字少而准、主次分明、产品严格保真，适用于通用品类。",
		BannedTerms: []string{"爆款", "神器", "必买", "必抢", "限时", "秒杀", "疯抢", "震惊", "史上最", "全网最", "独家", "第一", "最好", "最便宜"},
		CopyRules: []string{
			"成图上必须有卖点文字，只有场景和产品、没有文字的图是废品。",
			"图上文字要少而准。字少不等于不写——是把一个卖点说到位，不是什么都不说。",
			"文案只分三层：主标题 6-10 字（最大字号，视觉重心，围绕唯一卖点）；辅助标签 5-10 字（中号 badge，同一卖点的另一种说法）；支撑信息 1-2 行短句（小号，数据或社证）。",
			"主标题字号必须 ≥ 其它所有文字的 2 倍，绝不允许所有文字一样大。",
			"禁止 3 行以上的 ✓ 卖点列表，改用短句。",
			"禁止出现价格和促销信息（违反平台主图规则）。",
			"禁止商家视角句式（「我们的 XX」「采用 XX 技术」），改成用户视角或直接陈述场景。",
			"只打一个卖点，把它说透。不要在一张图里塞三个卖点——那是详情页的活，不是主图的活。",
		},
		MaxBlockChars: 14,
		VisualRules: []string{
			"产品占画面面积不低于 55%，是绝对视觉重心。",
			"画面干净，不堆砌与卖点无关的道具。",
			"产品必须有落地阴影或台面承托，不能漂浮。",
			"商业摄影级清晰度，不要塑料感、不要过曝、不要噪点。",
			"1:1 正方形构图，四角留出安全边距，主要信息不贴边。",
		},
		FidelityRules: []string{
			"产品外观必须与上传的产品白底图完全一致：形状、颜色、材质、Logo、包装文字、印花、比例、屏幕/面板内容一律不变。",
			"产品只允许等比例缩放、移动位置、旋转到合理角度、抠背景和必要光影融合。",
			"禁止重新设计包装、禁止改 Logo、禁止改产品名、禁止生成陌生产品、禁止把产品换成其它品牌。",
			"参考图提供构图、氛围、信息层级、文字层级和卖点表达路数——这些都要继承。但参考图里的品牌名、Logo、包装、产品本体、代言人和价格数字一律不得出现在成图里。文字的措辞要重新写，不能照抄原文。",
		},
		Directions: []FissionDirection{
			{ID: "swap_wording", Label: "换卖点表述（最常用）", Hint: "同一个痛点，N 种说法，A/B 测哪句更抓人", Brief: "人群、场景、痛点、文字层级全部照参考图继承，只换每一处文字的措辞。每个方案主打同一个痛点的不同说法角度：一个说痛点本身、一个说用完的结果、一个给数据、一个给社证。视觉可以微调以配合文字，但不要换场景。"},
			{ID: "swap_need_form", Label: "换需求表达形式", Hint: "痛点不变，换证明方式", Brief: "人群、场景、痛点不变，换需求的表现形式和手法：从痛点可视化换成效果承诺 / 功能演示 / 数据标注 / 社会认同，对应手法从文字标注换成前后对比 / 放大细节 / 数据可视化 / 图标。文字措辞随之改写，但打的还是同一个痛点。"},
			{ID: "swap_scene", Label: "换场景（谨慎用）", Hint: "人群和痛点不变，只换环境", Brief: "人群和痛点严格不变，只替换场景的表现形式和手法——同一个痛点放到另一个会发生它的环境里。文字层级和卖点任务保留，措辞随场景调整。注意这一轴改动最大，方案之间容易跑偏成不同产品定位，每个方案都要回头检查打的还是不是同一群人。"},
		},
		NegativePrompt: "不改变产品的形状、颜色、材质、Logo、包装文字和比例；不多出第二个主体；不出现参考图里的原品牌、原 Logo、原产品和原文案；不出现错字、乱码、英文占位字和空白文字框；不模糊、不畸变、不低质感、不塑料感；不生成拼图、九宫格、多格合集和 mood board。",
	},
	"buv-xiaolvni": {
		ID: "buv-xiaolvni", Name: "BUV 小绿泥参考图裂变",
		Description:  "以参考图的构图、场景、材质、卖点逻辑和文字层级为创作依据，保持上传商品保真。",
		ProductFacts: "产品是 BUV 笔薇小绿泥洁面（浅绿色软管、BUV 叶形 Logo、小绿泥 / Green Clay 字样、100g）。核心卖点方向是控油、清黑头、净毛孔、泥膜级洁面和洗卸合一；它是普通化妆品。",
		BannedTerms:  []string{"祛痘", "去痘", "治痘", "痘痘肌可用", "治疗", "疗效", "药用", "医用", "敏感肌可用", "孕妇可用", "14岁以下", "儿童可用", "黄子韬", "美白", "淡斑", "抗衰", "修复屏障", "无副作用", "百分百", "100%有效"},
		CopyRules: []string{
			"成图必须有具体卖点文字：继承参考图的人群、核心痛点、卖点角度、说服方式和每处文字承担的任务，结合产品已确认事实重新措辞。",
			"保持参考图的文字分区、层级、标题行数、对齐和字形气质，在文字不压商品和信息完整的前提下保留模块，允许为消除空标签合并底栏色块；原图没有底部信息条时不新增底栏，有两行标题时允许两行。",
			"标题位置、长短与换行参照原图可读性，不固定顶部单句，不统一套用描边、立体或渐变艺术字。",
			"利益点按参考图对应区域表达，不强制放底部，不把所有痛点、卖点和结果压成一个固定句式。",
			"价格、买赠、资质、检测数据和店铺身份仅使用用户已明确提供的信息；未确认的内容不复制；原促销区改用已确认的具体卖点，确无独立内容时合并色块，不允许保留空标签或使用泛化选购套话。",
			"用户明确选择的标题、利益点、价格或背景颜色优先于自动拟定；选项留空时沿用参考图逻辑，不默认绿色、不自动添加促销。",
			"文案应具体、自然、有购买理由；避免日常洁面认真洗、选购洁面等泛化口号，不能用套话替代原图的核心卖点。不要把包装原生文字当成可改写的叠加文案。",
		},
		MaxBlockChars: 16,
		VisualRules: []string{
			"参考图优先：继承主体数量、相对位置、大小关系、角度、遮叠与留白，保留原图视觉动线；不因无代言人就改单支居中，也不因有代言人就固定双支。",
			"场景、背景色系、前中后景、承托材质、植物、木材、石材、水感、膏体、纹理和环境光均按参考图真实可见内容继承；不统一替换为单色渐变、摄影棚或空白背景。",
			"保留参考图中帮助表达卖点的场景和材质关系，允许自然环境与真实生活场景；细节变化应服务同一人群、痛点和卖点，不堆砌无关装饰。",
			"标题、品牌区、标签与底栏的有无、位置、字形和对比关系来自参考图，不给所有方案套相同广告字或固定图标位置。",
			"产品与环境的透视、光向、景深和接触阴影协调；按原参考承托关系融入场景，不把商品机械贴在渐变底板上。",
			"在1024x1024正方形内适配参考图的相对布局，商品本身保持比例，文字清楚可读。画幅适配不等于重新设计另一套模板。",
		},
		FidelityRules: []string{
			"产品必须以上传的产品白底图为唯一素材参考，保持包装、BUV 叶形 Logo、浅绿色瓶身、瓶盖结构、瓶身比例、产品名称和文字位置完全不变；只允许等比例缩放、摆放、抠背景和必要光影融合。",
			"禁止重新设计包装、禁止改 Logo、禁止改产品名、禁止生成陌生包装、禁止把产品变成其它品牌；产品正面尽量朝向用户，包装清晰。",
			"如启用代言人素材组，人物画像与签名必须同时使用：必须作为上传原图的高清人物图层贴入，只允许等比例缩放与移动，不裁切、不调色、不重绘、不改变原素材内容；不能改变脸型、五官、发型、表情、服装、姿势、手势、肤色和整体气质，不能换脸、不能生成相似人物、不能参考后重画。",
			"代言人脸部尤其眼睛、眉毛、鼻子、嘴唇和脸型边缘必须保持原图清晰度与锐度；禁止磨皮、柔焦、虚化、补脸、改眼睛、改瞳孔或用背景融合算法模糊脸部；人物面积小也要保持眼睛清晰。",
			"如有背书图标素材（美修全绿 / 泥膜级洁面 / 屈臣氏同款 / BUV 笔薇品牌图标）：必须使用上传素材，抠白底后等比例缩放贴入；图标的文字、颜色、样式、内部排版和全部可见内容一律不变，不能重绘、改字、改色、拆分、裁切、拉伸变形或重新设计。",
			"如启用代言人素材组，签名素材：必须作为完整高清图片图层与人物按原参考格式成组放入对应背书区域，保留图内全部可见内容和原始排版；不能只提取名字、不能只截取局部、不能 OCR 后重写、不能裁剪、重绘、仿写、矢量化或重新排版。",
			"仅有真实授权素材和事实依据时保留背书图标；位置与面积关系继承参考图，不强制侧边纵排、底部条上方或顶部居中。",
			"参考图提供构图、信息层级、留白位置、促销条结构、徽章位置、氛围光线和卖点表达路数——这些都要继承。同款 BUV 参考图已有的完整代言组合按原位置锁定保留；另行上传的产品、人物和姓名签名优先且每张必用。禁止迁移异品牌包装、未经确认的数据、资质编号和价格。文字的措辞要重新写，不能照抄原文。",
		},
		Directions: []FissionDirection{
			{ID: "buv_reference", Label: "参考图裂变（推荐）", Hint: "构图、场景、卖点都参考原图", Brief: "保持参考图的主体数量和布局、场景材质与纵深、文字层级、受众和核心痛点。围绕同一卖点产生不同措辞或表达角度，允许与原图一致的光线与细节微调；不改造成固定商品模板。"},
			{ID: "buv_product_hero", Label: "产品表现加强", Hint: "在参考图布局内突出商品", Brief: "在保留参考图主体数量、相对位置、场景和文字分区的前提下，提高商品清晰度与视觉识别；不强制居中、不改成单支或双支，卖点围绕原图核心购买理由展开。"},
			{ID: "buv_price", Label: "转化表达加强", Hint: "沿用参考图的购买理由", Brief: "继承参考图的卖点与转化表达位置；仅在用户提供真实价格或买赠时加强对应信息，未提供时围绕已有产品事实表达购买理由。不虚构促销、不强制增加底栏、不改变商品数量和场景。"},
			{ID: "buv_trust", Label: "信任表达加强", Hint: "沿用原图的说服方式", Brief: "继承参考图的信任建立方式与信息层级，只使用已确认事实和授权素材，不编造资质、检测数据或图标。保留参考图构图、场景和商品数量，不套固定背书模板。"},
			{ID: "buv_minimal", Label: "信息表达精简", Hint: "保留原图特点，减少冗余", Brief: "在保留参考图的场景、材质、主体数量、布局和每区文字任务的前提下精简重复措辞和无关细节，不删除支撑卖点的自然背景，不把原图改成单色极简模板。"},
			{ID: "buv_texture", Label: "场景质感加强", Hint: "加强参考图的材质与层次", Brief: "沿用参考图的场景、承托、前后景和卖点逻辑，加强已有材质、膏体或环境光的真实感。没有依据时不凭空加膏体或道具，不改变原图商品数量、相对布局和文字分区。"},
		},
		OptionMenus: OptionMenus{
			Titles: []string{"强控油 清黑头", "油皮专研 净毛孔", "洗走油光黑头", "毛孔人的白月光", "天天用 出油少反复", "控油洁面 就选 BUV 小绿泥", "温和清洁 自信素颜", "洗卸合一 男女通用"},
			Benefits: []BenefitOption{
				{Code: "A", Combo: "出油快 → 控油 → 洗后清爽不油光", Bottom: "控油清爽 不泛油光"},
				{Code: "B", Combo: "鼻翼黑头明显 → 去黑头 → 毛孔看起来更干净", Bottom: "黑头清洁 毛孔更干净"},
				{Code: "C", Combo: "毛孔脏洗不净 → 泥膜级洁面 → 洗出净透感", Bottom: "泥膜级洁面 洗出净透感"},
				{Code: "D", Combo: "熬夜后脸油 → 控油急救 → 第二天脸不油腻", Bottom: "熬夜脸油 清爽急救"},
				{Code: "E", Combo: "学生党预算有限 → 性价比 → 几十块囤到爽", Bottom: "平价囤货 清爽到位"},
				{Code: "F", Combo: "卸防晒/淡妆麻烦 → 洗卸 2 合 1 → 少一步更省事", Bottom: "洗卸 2 合 1 少一步更省事"},
				{Code: "G", Combo: "油光显脏 → 净澈毛孔 → 看起来更清爽", Bottom: "净澈毛孔 看起来更清爽"},
			},
			Prices:  []string{"到手 33.3/支", "低至 33.3/支", "拍 2 发 6", "买 2 发 6", "官方正品 次日达", "买正装送正装"},
			Layouts: []string{"左代言人右产品（1 代言人 + 右侧 2 个等大产品）", "左产品右代言人（左侧 2 个等大产品 + 1 代言人）", "产品居中，代言人小面积辅助", "无代言人单品居中（1 个更大的产品）", "无代言人双支/三支阵列", "纯产品层级版（顶部品牌 + 主标题 + 产品 + 两个金色标签 + 底部信息条）"},
		},
		BannedBackgroundTerms: []string{},
		NegativePrompt:        "禁止改变产品包装、Logo、瓶身比例和产品名；禁止改变代言人脸型、五官、发型、表情、服装、姿势、手势和肤色；禁止代言人糊脸、磨皮、重绘五官或生成新人物；禁止凭空生成未上传的背书图标或签名；禁止只放签名名字或截取签名局部；禁止迁移参考图里的异品牌、陌生产品和未经确认的价格、资质、检测数据；禁止拼图、九宫格、多格合集、空白文字框、英文占位字和乱码；禁止用无信息套话替代具体卖点；禁止祛痘、去痘、治疗、敏感肌可用、孕妇可用、14 岁以下可用、黄子韬等违规内容。",
	},
}

func getRulePack(id string) (*RulePack, error) {
	pack, ok := rulePacks[id]
	if !ok {
		return nil, fmt.Errorf("未知规则包: %s", id)
	}
	return &pack, nil
}

func listRulePacks() []modelResponse.RulePack {
	ids := make([]string, 0, len(rulePacks))
	for id := range rulePacks {
		if id != "buv-xiaolvni" {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]modelResponse.RulePack, 0, len(ids))
	for _, id := range ids {
		pack := rulePacks[id]
		directions := make([]modelResponse.Direction, 0, len(pack.Directions))
		for _, direction := range pack.Directions {
			directions = append(directions, modelResponse.Direction{ID: direction.ID, Label: direction.Label, Hint: direction.Hint})
		}
		benefits := make([]modelResponse.BenefitOption, 0, len(pack.OptionMenus.Benefits))
		for _, benefit := range pack.OptionMenus.Benefits {
			benefits = append(benefits, modelResponse.BenefitOption{Code: benefit.Code, Combo: benefit.Combo, Bottom: benefit.Bottom})
		}
		out = append(out, modelResponse.RulePack{
			ID: pack.ID, Name: pack.Name, Description: pack.Description, MaxBlockChars: pack.MaxBlockChars,
			Directions: directions, CopyRules: append([]string{}, pack.CopyRules...), VisualRules: append([]string{}, pack.VisualRules...),
			FidelityRules: append([]string{}, pack.FidelityRules...), BannedTerms: append([]string{}, pack.BannedTerms...),
			BannedBackgroundTerms: append([]string{}, pack.BannedBackgroundTerms...),
			OptionMenus:           modelResponse.OptionMenus{Titles: append([]string{}, pack.OptionMenus.Titles...), Benefits: benefits, Prices: append([]string{}, pack.OptionMenus.Prices...), Layouts: []string{}},
		})
	}
	return out
}

func validatePlanRequest(packID, direction string, count int) error {
	pack, err := getRulePack(packID)
	if err != nil {
		return err
	}
	if count != 3 && count != 4 && count != 5 {
		return fmt.Errorf("方案数量必须为 3、4 或 5 个")
	}
	for _, candidate := range pack.Directions {
		if candidate.ID == direction {
			return nil
		}
	}
	return fmt.Errorf("规则包 %s 不允许裂变方向: %s", packID, direction)
}
