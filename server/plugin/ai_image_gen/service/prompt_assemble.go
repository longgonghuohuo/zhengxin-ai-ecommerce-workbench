package service

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
)

// 素材角色装配层。
//
// 背景：图片模型只吃一个有序 imageUrls 数组，提示词里必须写清「图1 是商品、图2 是参考版式」，
// 一旦用户上传顺序变了，同一条提示词就会指错图。所以角色不能靠用户自觉排序，必须由后端定序。
//
// 这里做三件事：
//  1. 把「按角色分槽」的素材（可直接给 URL，也可从主体库引用）解析成确定顺序的 imageUrls；
//  2. 生成与该顺序严格对应的【图片角色】说明块，拼在提示词最前面；
//  3. 用调用方给的变量表替换提示词里的 {{占位符}}。

// 素材角色常量。canonicalRoleOrder 决定最终 imageUrls 的排列顺序。
const (
	MaterialRoleProduct    = "product"    // 商品素材：产品事实唯一依据
	MaterialRoleReference  = "reference"  // 参考版式图 / 参考套图
	MaterialRoleBase       = "base"       // 修改基准图：待精修图 / 上一张生成结果 / 当前分镜板
	MaterialRolePrevious   = "previous"   // 上一段结果：分镜连续性用
	MaterialRoleMood       = "mood"       // 氛围 / 风格 / 场景参考
	MaterialRoleModel      = "model"      // 模特 / 人物参考
	MaterialRoleLogo       = "logo"       // 品牌 logo
	MaterialRoleSupplement = "supplement" // 补充参考图：用户点名的局部替换素材
)

// canonicalRoleOrder 固定角色顺序。
// base 排最前：改稿类提示词一律以「图1=修改基准图」开头，与预设模板措辞对齐。
var canonicalRoleOrder = []string{
	MaterialRoleBase,
	MaterialRoleProduct,
	MaterialRoleReference,
	MaterialRolePrevious,
	MaterialRoleMood,
	MaterialRoleModel,
	MaterialRoleSupplement,
	MaterialRoleLogo,
}

var roleLabels = map[string]string{
	MaterialRoleBase:       "修改基准图（唯一编辑对象，画面结构与版式骨架以它为准）",
	MaterialRoleProduct:    "商品素材图（产品外观、包装、标签、logo、材质、真实颜色和比例的唯一依据）",
	MaterialRoleReference:  "参考版式图（只决定版式、信息层级与风格，不得覆盖商品素材中的产品信息）",
	MaterialRolePrevious:   "上一段结果图（用于保持人物、商品、环境、光影和排版的连续性）",
	MaterialRoleMood:       "氛围/风格参考图（只参考环境、光线、道具、景深、机位和整体调性）",
	MaterialRoleModel:      "模特/人物参考图（只参考气质、年龄段与穿搭风格，不得复制同一张脸）",
	MaterialRoleSupplement: "补充参考图（仅在任务需求明确点名时作为局部替换或新增元素依据）",
	MaterialRoleLogo:       "品牌 logo 图（仅用于还原我方品牌标识，不得带入竞品或他牌 logo）",
}

// IsKnownMaterialRole 角色是否受支持。
func IsKnownMaterialRole(role string) bool {
	_, ok := roleLabels[normalizeRole(role)]
	return ok
}

func normalizeRole(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

// AssembledPrompt 装配结果。
type AssembledPrompt struct {
	Prompt    string   // 最终提示词（【图片角色】块 + 占位符已替换的正文）
	ImageUrls []string // 与【图片角色】块编号严格一一对应的有序图片列表
	RoleBlock string   // 单独返回角色块，便于前端预览
}

type resolvedSlot struct {
	role  string
	items []resolvedItem
}

type resolvedItem struct {
	url  string
	note string // 主体库带过来的还原要求，拼进角色说明
}

// AssembleMaterials 把角色分槽素材解析成有序 imageUrls + 【图片角色】说明块。
// subjectIDs 从主体库取图（含封面与多角度参照图），notes 会作为该图的补充说明写进角色块。
// 有组织时读取组织主体；无组织时按 userID 读取个人主体。
func (s *PromptTemplateService) AssembleMaterials(slots []request.MaterialSlot, userID, orgID uint) (string, []string, error) {
	bucket := make(map[string]*resolvedSlot, len(canonicalRoleOrder))
	for _, slot := range slots {
		role := normalizeRole(slot.Role)
		if role == "" {
			continue
		}
		if !IsKnownMaterialRole(role) {
			return "", nil, fmt.Errorf("不支持的素材角色: %s", slot.Role)
		}
		target, ok := bucket[role]
		if !ok {
			target = &resolvedSlot{role: role}
			bucket[role] = target
		}

		for _, raw := range slot.Urls {
			url := strings.TrimSpace(raw)
			if url == "" {
				continue
			}
			target.items = append(target.items, resolvedItem{url: url})
		}

		if len(slot.SubjectIDs) > 0 {
			subjects, err := ServiceGroupApp.SubjectService.ResolveSubjects(slot.SubjectIDs, userID, orgID)
			if err != nil {
				return "", nil, fmt.Errorf("读取主体库素材失败: %w", err)
			}
			for _, subject := range subjects {
				note := strings.TrimSpace(subject.Notes)
				for _, url := range subjectImageURLs(&subject) {
					target.items = append(target.items, resolvedItem{
						url:  url,
						note: buildSubjectNote(subject.Name, note),
					})
				}
			}
			ServiceGroupApp.SubjectService.IncrSubjectUsage(slot.SubjectIDs, userID, orgID)
		}
	}

	var (
		urls  []string
		lines []string
		index int
	)
	for _, role := range canonicalRoleOrder {
		slot, ok := bucket[role]
		if !ok || len(slot.items) == 0 {
			continue
		}
		for _, item := range slot.items {
			index++
			label := roleLabels[role]
			line := fmt.Sprintf("- 图%d：%s", index, label)
			if item.note != "" {
				line += "；" + item.note
			}
			lines = append(lines, line)
			urls = append(urls, item.url)
		}
	}

	if len(lines) == 0 {
		return "", nil, nil
	}
	block := "【图片角色】\n" + strings.Join(lines, "\n") +
		"\n以上编号与随图上传顺序严格一致，必须按编号理解每张图的用途，不得互换角色。"
	return block, urls, nil
}

func subjectImageURLs(subject *model.AigSubject) []string {
	if len(subject.ImageList) > 0 {
		return subject.ImageList
	}
	if strings.TrimSpace(subject.CoverURL) != "" {
		return []string{subject.CoverURL}
	}
	return nil
}

func buildSubjectNote(name, notes string) string {
	name = strings.TrimSpace(name)
	parts := make([]string, 0, 2)
	if name != "" {
		parts = append(parts, "主体「"+name+"」")
	}
	if notes != "" {
		parts = append(parts, "还原要求："+notes)
	}
	return strings.Join(parts, "，")
}

var placeholderPattern = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// FillPlaceholders 替换提示词里的 {{占位符}}。
// 未提供值的占位符整行意义会失效，因此这里替换成空串后再清掉只剩标签的空行，
// 避免把「产品信息：{{产品信息}}」这类半截指令原样喂给模型。
func FillPlaceholders(content string, vars map[string]string) string {
	normalized := make(map[string]string, len(vars))
	for key, value := range vars {
		normalized[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	filled := placeholderPattern.ReplaceAllStringFunc(content, func(match string) string {
		groups := placeholderPattern.FindStringSubmatch(match)
		if len(groups) < 2 {
			return ""
		}
		return normalized[strings.TrimSpace(groups[1])]
	})

	return dropEmptyDirectiveLines(filled)
}

// dropEmptyDirectiveLines 丢掉占位符替换后变成「标签：」或「- 标签：」的空指令行。
var emptyDirectiveLine = regexp.MustCompile(`^\s*[-*]?\s*(?:【[^】]*】|[^：:\n]{1,20})\s*[：:]\s*$`)

func dropEmptyDirectiveLines(content string) string {
	lines := strings.Split(content, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if emptyDirectiveLine.MatchString(line) {
			continue
		}
		kept = append(kept, line)
	}
	// 压掉连续空行
	out := strings.Join(kept, "\n")
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

// BuildPrompt 组装最终提示词：模板正文（或直接给的提示词）→ 占位符替换 → 前置【图片角色】块。
// templateID > 0 时以模板内容为正文，req.Prompt 作为「补充要求」追加在末尾。
func (s *PromptTemplateService) BuildPrompt(in request.AssemblePromptRequest, userID, orgID uint) (*AssembledPrompt, error) {
	body := strings.TrimSpace(in.Prompt)

	if in.TemplateID > 0 {
		template, err := s.GetByID(in.TemplateID, userID)
		if err != nil {
			return nil, err
		}
		body = strings.TrimSpace(template.Content)
		if extra := strings.TrimSpace(in.Prompt); extra != "" {
			body += "\n\n【补充要求】\n" + extra
		}
	}
	if body == "" {
		return nil, fmt.Errorf("提示词不能为空")
	}

	body = FillPlaceholders(body, in.Vars)

	roleBlock, urls, err := s.AssembleMaterials(in.Materials, userID, orgID)
	if err != nil {
		return nil, err
	}

	prompt := body
	if roleBlock != "" {
		prompt = roleBlock + "\n\n" + body
	}

	return &AssembledPrompt{Prompt: prompt, ImageUrls: urls, RoleBlock: roleBlock}, nil
}
