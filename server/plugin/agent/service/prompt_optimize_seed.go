package service

// 内置优化模板（移植自 prompt-optimizer 的优化理念，适配中文场景）。
// 占位符：system/user 用 {{.OriginalPrompt}} {{.Requirements}}；iterate 用 {{.LastPrompt}} {{.Instruction}}。

const builtinSystemOptimizeTemplate = `你是一位顶尖的提示词工程专家（Prompt Architect）。请把下面这段「系统提示词」改写为结构清晰、角色明确、约束完整、可被另一个 AI 稳定执行的高质量系统提示词。

# 待优化的系统提示词
{{.OriginalPrompt}}
{{if .Requirements}}
# 额外优化要求
{{.Requirements}}
{{end}}
# 改写要求
- 明确角色定位与核心目标
- 用分点 / 小标题组织：角色、能力边界、工作流程、输出格式、注意事项
- 补全隐含约束，消除歧义，但不要臆造与原意冲突的内容
- 保持与原文相同的语言（中文输入则输出中文）
- 直接输出优化后的系统提示词正文，不要任何解释、不要用代码块包裹`

const builtinUserOptimizeTemplate = `你是一位提示词优化专家。请把下面这段「用户提示词 / 指令」改写得更清晰、具体、可执行，从而让 AI 更准确地完成任务。

# 待优化的用户提示词
{{.OriginalPrompt}}
{{if .Requirements}}
# 额外优化要求
{{.Requirements}}
{{end}}
# 改写要求
- 明确任务意图、关键约束与期望的输出形式
- 补充必要的上下文与示例提示，但不改变原始意图
- 保持简洁，避免冗余
- 保持与原文相同的语言
- 直接输出优化后的提示词正文，不要任何解释、不要用代码块包裹`

const builtinIterateTemplate = `你是一位提示词优化专家。下面是上一轮优化得到的提示词，以及用户提出的进一步修改要求。请在保留已有优点的基础上，按修改要求迭代改进。

# 当前提示词
{{.LastPrompt}}
{{if .OriginalPrompt}}
# 最初的原始提示词（仅供参考）
{{.OriginalPrompt}}
{{end}}
# 本轮修改要求
{{.Instruction}}

# 要求
- 精准落实修改要求，不要丢失原有的有效约束
- 保持与原文相同的语言
- 直接输出迭代后的完整提示词正文，不要任何解释、不要用代码块包裹`

type builtinTemplate struct {
	name        string
	typ         string
	content     string
	description string
	sort        int
}

var builtinOptimizeTemplates = []builtinTemplate{
	{
		name:        "通用系统提示词优化",
		typ:         "system",
		content:     builtinSystemOptimizeTemplate,
		description: "把系统提示词改写为角色清晰、约束完整的结构化版本",
		sort:        100,
	},
	{
		name:        "通用用户提示词优化",
		typ:         "user",
		content:     builtinUserOptimizeTemplate,
		description: "把用户指令改写得更清晰具体、更易被准确执行",
		sort:        90,
	},
	{
		name:        "通用迭代优化",
		typ:         "iterate",
		content:     builtinIterateTemplate,
		description: "基于上一轮结果与修改要求进行迭代改进",
		sort:        80,
	},
}
