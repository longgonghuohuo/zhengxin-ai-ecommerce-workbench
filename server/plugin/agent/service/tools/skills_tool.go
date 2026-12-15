package tools

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/skills"
)

type skillToolInput struct {
	Name string `json:"name"`
	Task string `json:"task,omitempty"`
}

// CreateSkillsTool 创建 Skills 调度工具。
func CreateSkillsTool(ctx context.Context, skillNames []string) (tool.BaseTool, error) {
	uniqueNames := uniqueSkillNames(skillNames)
	if len(uniqueNames) == 0 {
		return nil, nil
	}

	loadedSkills := make(map[string]skills.SkillDetail, len(uniqueNames))
	availableNames := make([]string, 0, len(uniqueNames))
	for _, name := range uniqueNames {
		skillDetail, err := skills.GetSkill(ctx, name)
		if err != nil {
			continue
		}
		normalizedName := strings.TrimSpace(skillDetail.Name)
		if normalizedName == "" {
			normalizedName = name
		}
		loadedSkills[strings.ToLower(normalizedName)] = skillDetail
		availableNames = append(availableNames, normalizedName)
	}

	if len(loadedSkills) == 0 {
		return nil, fmt.Errorf("未找到可用技能，配置项: %s", strings.Join(uniqueNames, ", "))
	}

	sort.Strings(availableNames)
	availableNames = compactOrdered(availableNames)

	// 沙箱是否启用(会话级)在构建时从 ctx 读定，供决定是否追加“自带文件已就绪”清单。
	sandboxOn := SandboxEnabledFromCtx(ctx)

	desc := buildSkillToolDescription(availableNames, loadedSkills)
	toolInfo := &schema.ToolInfo{
		Name: sanitizeToolName("skill_executor"),
		Desc: desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"name": {
				Type:     "string",
				Desc:     "技能名称，必须是可用技能列表中的一个名称。",
				Required: true,
			},
			"task": {
				Type:     "string",
				Desc:     "当前要执行的具体任务，可选。",
				Required: false,
			},
		}),
	}

	return toolutils.NewTool(toolInfo, func(ctx context.Context, input *skillToolInput) (string, error) {
		if input == nil {
			return "", errors.New("技能参数不能为空")
		}

		targetName := strings.TrimSpace(input.Name)
		if targetName == "" {
			return "", errors.New("技能名不能为空")
		}

		skillDetail, exists := loadedSkills[strings.ToLower(targetName)]
		if !exists {
			return "", fmt.Errorf("技能 %q 不可用，可选技能：%s", targetName, strings.Join(availableNames, ", "))
		}

		var builder strings.Builder
		builder.WriteString(fmt.Sprintf("【Skill】%s\n", skillDetail.Name))
		if skillDetail.Description != "" {
			builder.WriteString(fmt.Sprintf("【描述】%s\n", skillDetail.Description))
		}
		if strings.TrimSpace(input.Task) != "" {
			builder.WriteString(fmt.Sprintf("【任务】%s\n", strings.TrimSpace(input.Task)))
		}
		builder.WriteString("【Skill 内容】\n")
		builder.WriteString(skillDetail.Content)

		// 技能自带文件：沙箱开启时已写入 /skills/<slug>/，告知模型路径与运行方式。
		if sandboxOn && len(skillDetail.Files) > 0 {
			dir := sandbox.SkillDir(skillDetail.Name)
			builder.WriteString("\n\n【自带文件】本技能附带以下文件，已就绪于沙箱目录 " + dir + "/：\n")
			for _, f := range skillDetail.Files {
				if rel, ok := sandboxSafeRel(f.Path); ok {
					builder.WriteString("- " + rel + "\n")
				}
			}
			builder.WriteString("需要时用 code_interpreter 或 shell 运行，例如：!python " + dir + "/<上面的脚本路径>")
		}

		builder.WriteString("\n\n请严格按以上技能说明执行，并返回最终结果。")

		return builder.String(), nil
	}), nil
}

// sandboxSafeRel 复用 sandbox 的路径校验(拒绝绝对路径/穿越)，用于清单展示。
func sandboxSafeRel(p string) (string, bool) {
	rel := sandbox.CleanRelPath(p)
	return rel, rel != ""
}

func buildSkillToolDescription(names []string, loaded map[string]skills.SkillDetail) string {
	lines := make([]string, 0, len(names))
	for _, name := range names {
		line := name
		if detail, ok := loaded[strings.ToLower(name)]; ok && detail.Description != "" {
			line = fmt.Sprintf("%s：%s", name, detail.Description)
		}
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		return "技能调度工具。"
	}

	return "用于按名称加载并执行本 Agent 已授权的技能。可用技能：" + strings.Join(lines, "；")
}

func uniqueSkillNames(skillNames []string) []string {
	result := make([]string, 0, len(skillNames))
	exists := make(map[string]struct{}, len(skillNames))
	for _, name := range skillNames {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		if _, ok := exists[trimmed]; ok {
			continue
		}
		exists[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}

func compactOrdered(items []string) []string {
	if len(items) == 0 {
		return items
	}

	result := make([]string, 0, len(items))
	last := ""
	for _, item := range items {
		if item == last {
			continue
		}
		result = append(result, item)
		last = item
	}
	return result
}
