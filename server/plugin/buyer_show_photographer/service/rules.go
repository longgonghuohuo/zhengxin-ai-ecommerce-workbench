package service

import (
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model/response"
)

// scene 描述用户唯一可选的拍摄语境；guidance 会原样进入生图提示词，
// 因此必须只描述环境与光线，不得引入品牌、人物身份或商品参数。
type scene struct {
	value       string
	label       string
	description string
	guidance    string
}

var scenes = []scene{
	{
		value: model.SceneHomeLifestyle, label: "居家使用",
		description: "客厅、卧室或餐桌等真实家居环境里的日常使用状态",
		guidance:    "真实家居环境，客厅沙发、卧室床头或餐桌一角，有生活痕迹但整洁，室内自然光或暖色灯光",
	},
	{
		value: model.SceneCommute, label: "通勤随拍",
		description: "地铁、公交、写字楼或街边等通勤动线上的随手记录",
		guidance:    "通勤动线上的真实场景，地铁车厢、公交站台、写字楼大堂或街边人行道，环境光偏冷，有轻微运动感",
	},
	{
		value: model.SceneUnboxing, label: "桌面开箱",
		description: "书桌或餐桌俯拍，刚拆封的包装与配件自然摆放",
		guidance:    "书桌或餐桌俯拍视角，刚拆封的包装、内衬与配件自然散落，桌面材质可见，顶部漫射光",
	},
	{
		value: model.SceneHandheldDetail, label: "手持细节",
		description: "手部持握或贴近展示，突出材质、做工与真实尺寸",
		guidance:    "手部持握或贴近展示商品，突出材质、做工与真实尺寸参照，背景虚化为普通室内环境",
	},
	{
		value: model.SceneOutdoorLifestyle, label: "户外生活",
		description: "公园、露营、街道或海边等户外真实光线下的使用状态",
		guidance:    "户外真实场景，公园、露营地、街道或海边，自然日光或黄昏光，背景有真实环境细节",
	},
}

// visualRoles 是固定的四个镜头角色，保证一次任务的四张图不同构图。
var visualRoles = []string{"自然生活方式全景", "主体手持展示", "近景使用细节", "自然UGC随拍"}

var roleGuidance = map[string]string{
	"自然生活方式全景": "中远景，商品处于完整生活场景中，人物或环境交代使用语境，商品占画面主体但不占满",
	"主体手持展示":   "中景，人物手持或穿戴商品，仅出现手部、身体局部或背影，不出现可识别的完整面部",
	"近景使用细节":   "近景特写，聚焦商品正在被使用的局部与材质纹理，浅景深",
	"自然UGC随拍":  "随手拍视角，构图略不完美、轻微手抖感和真实环境杂物，像买家自己用手机拍的",
}

func sceneByValue(value string) (scene, error) {
	for _, item := range scenes {
		if item.value == value {
			return item, nil
		}
	}
	return scene{}, fmt.Errorf("拍摄场景无效: %s", value)
}

// SceneOptions 供 getConfig 下发给前端渲染场景选择器。
func SceneOptions() []modelResponse.SceneOption {
	options := make([]modelResponse.SceneOption, 0, len(scenes))
	for _, item := range scenes {
		options = append(options, modelResponse.SceneOption{
			Value: item.value, Label: item.label, Description: item.description,
		})
	}
	return options
}

func VisualRoles() []string {
	roles := make([]string, len(visualRoles))
	copy(roles, visualRoles)
	return roles
}

func aggregateResultStatuses(statuses []string) (string, int, bool, error) {
	if len(statuses) == 0 {
		return "", 0, false, fmt.Errorf("结果状态不能为空")
	}
	succeeded := 0
	failed := 0
	for _, status := range statuses {
		switch status {
		case model.ResultStatusQueued, model.ResultStatusProcessing:
		case model.ResultStatusSucceeded:
			succeeded++
		case model.ResultStatusFailed:
			failed++
		default:
			return "", 0, false, fmt.Errorf("未知结果状态: %s", status)
		}
	}
	if succeeded == len(statuses) {
		return model.TaskStatusSucceeded, succeeded, true, nil
	}
	if failed == len(statuses) {
		return model.TaskStatusFailed, 0, true, nil
	}
	if succeeded+failed == len(statuses) {
		return model.TaskStatusPartialSucceeded, succeeded, true, nil
	}
	return model.TaskStatusGenerating, succeeded, false, nil
}

func validateTaskInput(productIDs []uint) error {
	if len(productIDs) == 0 || len(productIDs) > model.MaxProductImages {
		return fmt.Errorf("商品图数量必须为 1-%d 张", model.MaxProductImages)
	}
	seen := make(map[uint]struct{}, len(productIDs))
	for _, id := range productIDs {
		if id == 0 {
			return fmt.Errorf("商品图素材ID无效")
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("商品图包含重复素材: assetId=%d", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func fallbackText(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func defaultVisualRole(slot int) string {
	if slot < 1 || slot > len(visualRoles) {
		return fmt.Sprintf("买家秀 %d", slot)
	}
	return visualRoles[slot-1]
}

// buildDirectBuyerShowPrompt 直接由「场景 + 镜头角色」构造提示词，
// 不经过任何中间规划模型，保证同一输入的四张图构图稳定可预期。
func buildDirectBuyerShowPrompt(task model.Task, role string) (string, error) {
	shooting, err := sceneByValue(task.Scene)
	if err != nil {
		return "", err
	}
	prompt := fmt.Sprintf(`你是电商真实买家秀摄影师。输入图片是商品真实性的唯一来源，严格保持商品品类、外形、结构、材质观感、主色和关键细节，不得改变或虚构。
拍摄场景：%s。%s。
本张镜头角色：%s。%s。
商品真实信息：%s。
补充拍摄要求：%s。
输出单张 %dx%d 竖版买家秀，自然手机随拍质感，生活场景可信，商品主体完整。
禁止：生成可识别真实人物身份、儿童或敏感人群；出现品牌 Logo、价格、参数、功效、任何文字；仿造具体人物；给出未经输入验证的承诺。`,
		shooting.label, shooting.guidance,
		role, fallbackText(roleGuidance[role], "自然真实的买家视角"),
		fallbackText(task.ProductDescription, "仅依据商品图可见信息"),
		fallbackText(task.StyleInstruction, "无"),
		model.OutputWidth, model.OutputHeight)
	return trimText(prompt, 7000), nil
}

func sceneLabel(value string) string {
	if item, err := sceneByValue(value); err == nil {
		return item.label
	}
	return "买家秀"
}
