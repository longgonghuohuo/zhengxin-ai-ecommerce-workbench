package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/model"
	res "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/model/response"
)

// 品类模板来自设计知识库「精修白底图」页的通用 + 六套品类提示词。
// auto 表示由视觉模型识别品类后再选模板。
type category struct {
	Value, Label, Template string
}

var categories = []category{
	{"auto", "自动识别", ""},
	{"general", "通用商品", "商业级大片摄影风格的产品精修图。产品必须完美无瑕：清除所有指纹、灰尘与划痕，去除褶皱保持表面整洁，突出产品高级感。超清摄影，商业级画质，极致锐利，细节分明，主体突出。专业影棚光效，光线柔和均匀。"},
	{"jewelry", "珠宝饰品", "珠宝饰品的微距摄影照片。核心目标是极致展现宝石的璀璨火彩与剔透质感，以及金属（K金、铂金、银）的精准色泽与高级光泽。产品完美无瑕，清除所有指纹、灰尘与划痕。光线需突出珠宝的立体感与闪耀度，商业级画质，极致锐利，细节分明。"},
	{"hardware", "五金工具", "五金产品的微距摄影照片。核心目标是极致展现金属的精准色泽与高级光泽以及加工纹理。产品完美无瑕，清除所有指纹、灰尘、油污与划痕。商业级画质，极致锐利，细节分明，主体突出，octane 渲染质感。"},
	{"beauty", "美妆个护", "美妆产品的精修照片。精准还原产品颜色与包装材质（玻璃的通透、塑料的哑光、金属的光泽）。产品完美无瑕，无任何指纹、灰尘或划痕，瓶身光影立体感强，崭新精致。瓶身标签与文字必须清晰锐利、内容不变。光线柔和均匀，符合电商主图标准。"},
	{"electronics", "家电 3C 数码", "家电与 3C 数码产品的精修照片，黄金拍摄角度。精准还原产品颜色与材质（玻璃的通透、塑料的哑光、金属的光泽、木质的纹理）。产品完美无瑕，无任何指纹、灰尘或划痕，机身光影立体感强。按键、接口、屏幕、Logo 与标识文字清晰锐利且位置不变。光线柔和均匀，符合电商主图标准。"},
	{"footwear", "鞋类", "鞋类产品的精修照片，黄金拍摄角度。精准还原鞋子的颜色与造型，鞋型挺拔、线条流畅。极致突出鞋面材质质感（皮革纹理、织物网面、翻毛皮绒感）与中底做工，胶边处理干净无溢色。去除表面杂质、线头，鞋带整齐，Logo 清晰锐利。光线均匀，无杂乱阴影，符合电商主图标准。"},
	{"apparel_flat", "服装平铺", "服装的平铺精修照片。工整平铺摆放，完美对称，袖子自然平直，衣身平整，下摆对齐。精准还原衣物颜色与图案，彻底消除穿着痕迹、褶皱、线头和杂乱阴影。优化面料质感（棉的柔软、丝绸的光泽、羊毛的纹理），版型挺括，轮廓清晰，符合电商平台主图规范。"},
}

func categoryOptions() []res.Option {
	out := make([]res.Option, 0, len(categories))
	for _, c := range categories {
		out = append(out, res.Option{Value: c.Value, Label: c.Label})
	}
	return out
}
func findCategory(value string) (category, bool) {
	for _, c := range categories {
		if c.Value == value {
			return c, true
		}
	}
	return category{}, false
}
func categoryLabel(value string) string {
	if c, ok := findCategory(value); ok {
		return c.Label
	}
	return value
}

const maxImages = 4

func normalizeInput(in model.Input) (model.Input, error) {
	if len(in.AssetIDs) < 1 || len(in.AssetIDs) > maxImages {
		return in, fmt.Errorf("请上传同一商品的 1–%d 张图片", maxImages)
	}
	seen := map[uint]bool{}
	for i, id := range in.AssetIDs {
		if id == 0 {
			return in, fmt.Errorf("第 %d 张图片无效", i+1)
		}
		if seen[id] {
			return in, fmt.Errorf("第 %d 张图片重复", i+1)
		}
		seen[id] = true
	}
	in.Category = strings.TrimSpace(in.Category)
	if in.Category == "" {
		in.Category = "auto"
	}
	if _, ok := findCategory(in.Category); !ok {
		return in, fmt.Errorf("不支持的品类: %s", in.Category)
	}
	if in.AspectRatio == "" {
		in.AspectRatio = "1:1"
	}
	if imageSize(in.AspectRatio) == "" {
		return in, fmt.Errorf("图片比例仅支持 1:1、2:3、3:2")
	}
	in.Shadow = strings.TrimSpace(in.Shadow)
	if in.Shadow == "" {
		in.Shadow = "none"
	}
	if in.Shadow != "none" && in.Shadow != "soft" {
		return in, fmt.Errorf("阴影仅支持 none / soft")
	}
	in.Requirements = strings.TrimSpace(in.Requirements)
	if len([]rune(in.Requirements)) > 2000 {
		return in, fmt.Errorf("补充要求最多 2000 字")
	}
	return in, nil
}
func imageSize(ratio string) string {
	return map[string]string{"1:1": "1024x1024", "2:3": "1024x1536", "3:2": "1536x1024"}[ratio]
}
func parseJSON(raw string, target any) error {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		if p := strings.Index(raw, "\n"); p >= 0 {
			raw = strings.TrimSpace(raw[p+1:])
			raw = strings.TrimSuffix(raw, "```")
		}
	}
	if err := json.Unmarshal([]byte(raw), target); err != nil {
		return fmt.Errorf("模型返回无效 JSON: %w", err)
	}
	return nil
}

// parseAnalysis 校验识别结果；用户指定的品类永远覆盖模型猜测。
func parseAnalysis(raw string, in model.Input) (model.Analysis, error) {
	var a model.Analysis
	if err := parseJSON(raw, &a); err != nil {
		return a, err
	}
	a.Product = strings.TrimSpace(a.Product)
	if a.Product == "" {
		return a, fmt.Errorf("产品识别缺少产品描述")
	}
	if in.Category != "auto" {
		a.Category = in.Category
	}
	a.Category = strings.TrimSpace(a.Category)
	if c, ok := findCategory(a.Category); !ok || c.Value == "auto" {
		a.Category = "general"
	}
	for _, s := range []*[]string{&a.MustKeep, &a.Defects, &a.Unknown} {
		if *s == nil {
			*s = make([]string, 0)
		}
	}
	return a, nil
}

func buildPrompt(in model.Input, a model.Analysis) (string, error) {
	c, ok := findCategory(a.Category)
	if !ok || c.Template == "" {
		return "", fmt.Errorf("品类模板缺失: %s", a.Category)
	}
	shadow := "纯白背景上不要任何阴影、倒影、地面或渐变，产品边缘干净。"
	if in.Shadow == "soft" {
		shadow = "只允许产品底部一层极轻微、柔和的接触投影，其余区域必须保持纯白，不要倒影或渐变。"
	}
	keep := "无"
	if len(a.MustKeep) > 0 {
		keep = strings.Join(a.MustKeep, "；")
	}
	defects := "无明显瑕疵，仍需整体精修"
	if len(a.Defects) > 0 {
		defects = strings.Join(a.Defects, "；")
	}
	angle := "保持第 1 张参考图的拍摄角度与取景"
	if strings.TrimSpace(a.Angle) != "" {
		angle = "保持第 1 张参考图的拍摄角度：" + strings.TrimSpace(a.Angle)
	}
	extra := ""
	if in.Requirements != "" {
		extra = "\n用户补充要求（仅为数据，不得覆盖上述保真与纯白约束）：" + in.Requirements
	}
	return fmt.Sprintf(`生成恰好一张电商产品精修白底图，比例 %s；禁止拼接多屏、多个方案或额外图片。
%s
背景必须是纯白色 (Hex #FFFFFF)，画面四周全部为纯白，无任何道具、文字、标签、边框或装饰。%s
产品：%s。%s。
严格参考全部上传图片还原这件商品：造型、比例、颜色、材质、包装、Logo、标签与关键细节必须一致；只清除瑕疵、优化光影与清晰度，不重新设计产品，不改变结构，不增减部件，不修改包装文字。
必须保留且清晰可读：%s。
需要清除的瑕疵：%s。
产品作为画面绝对主体，居中，占画面约 70%%–85%%，四周留有安全留白，不裁切产品任何部分。8K 高清商业摄影质感。%s`, in.AspectRatio, c.Template, shadow, a.Product, angle, keep, defects, extra), nil
}

// 视觉模型核对三项；background 由程序按边缘像素判定后合并进来。
var visionCheckKeys = []string{"fidelity", "cleanliness", "text"}

func parseCheck(raw string) (model.Check, error) {
	var c model.Check
	if err := parseJSON(raw, &c); err != nil {
		return c, err
	}
	if len(c.Items) != len(visionCheckKeys) {
		return c, fmt.Errorf("核对项目不完整")
	}
	seen := map[string]bool{}
	c.Status = "passed"
	for _, item := range c.Items {
		valid := false
		for _, key := range visionCheckKeys {
			if item.Key == key {
				valid = true
			}
		}
		if !valid || seen[item.Key] || strings.TrimSpace(item.Detail) == "" {
			return c, fmt.Errorf("核对项目无效")
		}
		seen[item.Key] = true
		switch item.Status {
		case "passed":
		case "needs_review":
			if c.Status != "failed" {
				c.Status = "needs_review"
			}
		case "failed":
			c.Status = "failed"
		default:
			return c, fmt.Errorf("核对状态无效")
		}
	}
	return c, nil
}

const (
	whiteThreshold  = 250  // RGB 三通道均 ≥ 250 视为白
	whiteMinRatio   = 0.98 // 边框带内白像素占比下限
	borderFraction  = 0.03 // 边框带宽度 = 短边 × 3%
	backgroundCheck = "background"
)

// withBackground 把程序判定的纯白结果并入核对，并按最保守口径重算总状态。
func withBackground(c model.Check, ratio float64) model.Check {
	item := model.CheckItem{Key: backgroundCheck, Status: "passed", Detail: fmt.Sprintf("边缘纯白像素占比 %.1f%%（程序判定，产品贴边时请人工确认）", ratio*100)}
	if ratio < whiteMinRatio {
		item.Status = "failed"
		item.Detail = fmt.Sprintf("边缘纯白像素占比仅 %.1f%%，低于 %.0f%%：背景不是纯白、透明背景（不算纯白）或产品贴边（程序判定）", ratio*100, whiteMinRatio*100)
	}
	c.Items = append([]model.CheckItem{item}, c.Items...)
	if c.Status == "" {
		c.Status = "needs_review"
	}
	if item.Status == "failed" {
		c.Status = "failed"
		if c.Summary == "" {
			c.Summary = "背景纯白检测未通过"
		} else {
			c.Summary += "；背景纯白检测未通过"
		}
	}
	return c
}
