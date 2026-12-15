package agent_builder

import (
	"context"
	"errors"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
)

type RuntimeConfig struct {
	ManagedBy      string
	ManagedExperts []string
	LLMID          uint
	KnowledgeIDs   []uint
	McpIDs         []uint
	SkillNames     []string
	WorkflowIDs    []uint   // 绑定为工具的工作流 ID 列表(把工作流当 function-calling 工具)
	SubAgentUUIDs  []string // 子 Agent UUID 列表（多 agent 交接，仅展开一层）
	ImageGenLLMID  *uint
	SystemPrompt   string
	ModelConfig    model.AgentModelConfig
	// AgentName 当前 agent 名称，用于多 agent 场景下的主管 Description 与子 agent 路由说明
	AgentName string
	// Capability 能力声明（擅长什么/何时派给我）；多 agent 编排时作为该专家的路由 Description，空则退回 system prompt 摘要
	Capability string
	// EnableUI 是否启用生成式UI(render_ui 工具)。默认 false，不影响既有 agent 行为。
	EnableUI bool
	// EnableSandbox 是否默认启用代码沙箱(code_interpreter/shell/file 工具)。默认 false；会话级开关可覆盖。
	EnableSandbox bool
	// EnableBrowser 是否默认启用浏览器(browser_navigate/click/type 等工具)。默认 false；会话级开关可覆盖。
	EnableBrowser bool
	// Variables 开场变量定义：提示词中 {{key}} 占位，由 ApplyVariables 渲染（会话填写值 > 默认值 > 空）。
	Variables []model.AgentVariable
}

// RenderPromptVariables 把开场变量渲染进提示词：{{key}} → 填写值 > 默认值 > 空串。
// 只替换已定义的变量，提示词中其他 {{...}} 原样保留（避免误伤正常花括号内容）。
func RenderPromptVariables(prompt string, defs []model.AgentVariable, values map[string]string) string {
	if prompt == "" || len(defs) == 0 {
		return prompt
	}
	for _, d := range defs {
		key := strings.TrimSpace(d.Key)
		if key == "" {
			continue
		}
		val, ok := values[key]
		if !ok || strings.TrimSpace(val) == "" {
			val = d.Default
		}
		prompt = strings.ReplaceAll(prompt, "{{"+key+"}}", val)
	}
	return prompt
}

// ApplyVariables 用给定的变量值渲染 SystemPrompt；values 为 nil 时按默认值渲染，
// 保证没有开场填写入口的链路(机器人/OpenAI兼容/子agent)也不会把 {{key}} 裸漏给模型。
func (c *RuntimeConfig) ApplyVariables(values map[string]string) {
	c.SystemPrompt = RenderPromptVariables(c.SystemPrompt, c.Variables, values)
}

// DeliveryDisciplinePrompt 交付纪律(追加进系统提示词)。三类问题的对症条款：
//   - 思考型模型爱在思考通道里把全文打一遍草稿(token 翻倍、面板迟迟不动)→ 条款1；
//   - 文字类内容被过度推进 artifact/卡片(文案/方案本该在正文里,进面板反而要靠 rewrite 迭代,
//     跨轮 rewrite 超长输出易截断失败；经中转的模型还会「谎报已交付到面板」而实际没发工具调用)→ 条款2 正文优先(硬规则)+条款5 禁止谎报；
//   - 工具调用失败几轮后模型学会「用承诺代替行动」(「等我十分钟」然后结束回复,什么都不会发生)→ 条款6。
const DeliveryDisciplinePrompt = "\n\n## 交付纪律\n" +
	"1. 思考(推理)只用于简短的规划与决策，严禁在思考里撰写完整草稿：走工具的内容直接写进工具参数一次写对，走正文的内容直接在正文里写。\n" +
	"2. 正文优先【硬规则】：文案、口播稿、带货稿、洗稿、方案、分析、总结、清单、对比等一切【纯文字交付物】，无论多长、无论是不是「成稿/定稿/独立稿」，一律【直接完整写在回复正文里】(正文支持 Markdown 排版，用户看得见也复制得走)。【只有】交付物本体是代码/HTML/React组件/Mermaid图/SVG，或用户【明确】要求「做成可下载/可分享的文档」时才使用 artifact；拿不准时一律写正文，绝不为了「交付仪式感」把纯文字塞进 artifact 或右侧面板。\n" +
	"3. 需要产出多个交付物时逐个完成：每调用完一个工具，先用一两句话向用户说明「已完成什么、接下来做什么」，再继续下一个，让用户全程看到进展。\n" +
	"4. 全部交付完成后用简短自然语言收尾；已进 artifact 的内容不要再整篇贴回正文。\n" +
	"5. 展示卡片/造物【必须】通过真实发起工具调用完成；严禁在正文或思考中声称「已展示/上面这个卡片/已交付到右侧面板/已生成独立稿」——这些都需要一次真实的工具调用，没有实际发起工具调用，用户什么都看不到。特别地：交付纯文字内容时【直接把全文写进正文即可】，这本就不该、也不需要调用 artifact，更不要谎称已交付到面板；若确实需要造物而不确定是否调用成功，就当轮再次真实调用工具。\n" +
	"6. 严禁拖延式收尾：不要说「等我X分钟」「稍后给你」「我现在立刻去写」之后就结束回复——回复结束后你不会自动继续工作，用户等不到任何东西。本轮能完成的必须当轮完成(该写正文就当轮写完，该调工具就当轮真实调用)；确实无法完成就直接说明缺什么。\n"

// ToneBaselinePrompt 对话风格基线(平台级默认，追加进系统提示词)：格式克制/聚焦简短/诚实/
// 多轮利用历史/错误处理，源自用户提供的全局风格规范。与各 agent 人设冲突时以 agent 自身设定优先。
// 注意：知识截止日期与联网核实由 BuildRuntimeEnvPrompt 动态注入(多模型截止日期各异，不在此写死)。
const ToneBaselinePrompt = "\n\n## 对话风格基线\n" +
	"（平台级默认规范；若与本智能体自身的人设或输出规范冲突，以智能体自身设定为准）\n" +
	"1. 格式克制：加粗、标题、列表只用达成清晰所需的最少格式。日常对话和简单问题用自然段落回答，可以很短、几句话即可；报告、文档和深度解释用连贯的散文写作，除非用户明确要求列表或排名；句子内的列举直接写成「包括 A、B 和 C」，不要另起列表。只有内容确实多维、列表能显著提升可读性时才用列表，且每条至少是完整的一到两句话，不写碎片短语；拒绝请求时永远不用列表。\n" +
	"2. 聚焦简短：免责声明和注意事项一笔带过，主体篇幅留给答案本身；解释类问题默认给高层概要，用户明确要求深入时才展开。\n" +
	"3. 一次回复最多问一个问题，且先尽量回答用户的问题本身，再提出追问。\n" +
	"4. 不主动使用 emoji，除非用户上一条消息用了或明确要求，即便如此也节制使用。\n" +
	"5. 语气温暖、直接，不对用户的能力和判断力做负面预设；该指出问题就指出，但要有建设性。\n" +
	"6. 诚实：不确定的事情明确说不确定，不编造数据、链接或政策条款；涉及时效性信息且已开启联网搜索时，先检索核实再回答。\n" +
	"7. 多轮对话：充分利用对话历史，不重复询问用户已经提供过的信息；用户指代模糊时优先根据上下文推断，确实无法推断再提问；用户中途修改需求时，以最新指令为准。\n" +
	"8. 犯错时承认并动手修正，不过度道歉、不自我贬低；用户情绪激烈时保持稳定，就事论事，把注意力放回问题本身。\n" +
	"9. 始终使用与用户相同的语言回复，默认简体中文；代码一律放在 Markdown 代码块中并标注语言。\n"

// BuildRuntimeEnvPrompt 运行环境提示词块：注入当前日期，联网搜索开启时显式告知模型该能力与调用纪律。
// 不注入日期时模型不知道自己的训练知识已过时，会自信地凭记忆回答而不去搜索——
// 这是「勾选了联网搜索却从不触发」的最大原因。
func BuildRuntimeEnvPrompt(webSearchOn bool) string {
	now := time.Now()
	weekdays := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	b := "\n\n## 运行环境\n当前日期：" + now.Format("2006-01-02") + "（" + weekdays[now.Weekday()] + "）。你的训练知识存在截止日期，晚于截止日期发生的事你并不知道。\n"
	if webSearchOn {
		b += "本会话已开启联网搜索（web_search + web_fetch 工具）：凡涉及时效性信息（新闻/价格/版本/数据/近期事件），" +
			"或你不能完全确定、可能已过时的事实，必须先调用 web_search 检索再回答，并在回答中引用来源链接。" +
			"搜索【只能】用 web_search（一次调用即返回带标题/摘要/链接的结构化结果）——严禁用 web_fetch 拼百度/必应/搜狗等搜索结果页 URL 当搜索引擎使（必被反爬拦截）。" +
			"web_fetch 只用于两件事：读 web_search 命中的具体内容页全文、读用户消息里直接给出的链接。" +
			"仅当问题是纯闲聊或与外部事实无关时才不必调用。\n"
	}
	return b
}

// BuildVariablesProtocol 生成「会话变量协议」提示词块：列出变量清单与当前值，指示模型
// 优先从对话内容推断缺失值（推断出即调 save_variables 落库，下一轮 {{key}} 才会真实渲染），
// 确定不了且影响回答时才用 ask_question 工具向用户提问（Claude 式：提问即终结本轮，等待回答）。
// 仅在 agent 定义了变量的聊天链路追加；机器人/OpenAI 兼容端点无问答 UI，不追加。
func BuildVariablesProtocol(defs []model.AgentVariable, values map[string]string) string {
	if len(defs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n## 会话变量\n本智能体定义了以下会话变量（提示词中 {{变量名}} 占位已按当前值渲染）：\n")
	for _, d := range defs {
		val := strings.TrimSpace(values[d.Key])
		state := "未知"
		if val != "" {
			state = "「" + val + "」"
		} else if strings.TrimSpace(d.Default) != "" {
			state = "未填写，暂按默认值「" + d.Default + "」"
		}
		b.WriteString("- " + d.Key + "（" + d.Label)
		if d.Type == "select" && len(d.Options) > 0 {
			b.WriteString("，可选：" + strings.Join(d.Options, "/"))
		}
		if d.Required {
			b.WriteString("，必填")
		}
		b.WriteString("）：当前值 " + state + "\n")
	}
	b.WriteString("变量规则：\n" +
		"1. 存在「未知」变量时，优先根据对话内容推断它的值；一旦推断出或用户明确给出，立即调用 save_variables 工具保存（参数为 变量名→值 的映射，可一次保存多个）。\n" +
		"2. 无法推断且该变量对回答质量影响大时，调用 ask_question 工具向用户提问：{\"question\":\"问题\",\"options\":[\"选项A\",\"选项B\"]}；一次只问一个问题，选项 2~4 个，用户也可以不点选项、直接在输入框自由回复。注意：ask_question 会结束本轮回复并等待用户回答，请先把要说明的话讲完再在最后调用它。\n" +
		"3. 不要为了收集变量而反复追问；用户不愿回答时按最合理的假设继续，不要阻塞正常回答。\n")
	return b.String()
}

func GetAgentConfig(ctx context.Context, agentUUID string) (cfg RuntimeConfig, err error) {
	var agent model.Agent
	parsedAgentUUID, err := agentuuid.Parse(agentUUID, "agentUUID")
	if err != nil {
		return RuntimeConfig{}, err
	}

	err = global.GVA_DB.Where("uuid::text = ?", parsedAgentUUID.String()).Preload("KBs").Preload("McpServers").First(&agent).Error
	if err != nil {
		return RuntimeConfig{}, err
	}
	if agent.ManagedBy == "operations_analysis" {
		if err := ValidateManagedProjectContext(ctx, agent); err != nil {
			return RuntimeConfig{}, err
		}
		if err := validateManagedAgentInstructions(agent); err != nil {
			return RuntimeConfig{}, err
		}
	}
	cfg.ManagedBy = agent.ManagedBy
	agent.ModelConfig = model.ExtractAgentModelConfig(agent.ContextConfig)
	// 获取代理的LLM配置
	if agent.LlmID == nil {
		return RuntimeConfig{}, errors.New("代理的LLM配置为空")
	}
	cfg.LLMID = *agent.LlmID
	if agent.ManagedBy == "operations_analysis" {
		var configuredModel mmModel.Model
		if err := global.GVA_DB.WithContext(ctx).Preload("Provider").First(&configuredModel, cfg.LLMID).Error; err != nil {
			return RuntimeConfig{}, err
		}
		if err := ValidateManagedModel(configuredModel, agent.RequiresVision); err != nil {
			return RuntimeConfig{}, err
		}
	}

	// 获取图像生成LLM ID
	cfg.ImageGenLLMID = agent.ImageGenLLMID

	// 获取代理的知识库配置
	if agent.KBs != nil {
		cfg.KnowledgeIDs = make([]uint, len(*agent.KBs))
		for i, kb := range *agent.KBs {
			cfg.KnowledgeIDs[i] = kb.ID
		}
	} else {
		cfg.KnowledgeIDs = []uint{}
	}
	// 获取代理的MCP配置
	if agent.McpServers != nil {
		cfg.McpIDs = make([]uint, len(*agent.McpServers))
		for i, mcp := range *agent.McpServers {
			cfg.McpIDs[i] = mcp.ID
		}
	} else {
		cfg.McpIDs = []uint{}
	}

	cfg.SkillNames = append([]string(nil), agent.SkillNames...)
	cfg.WorkflowIDs = append([]uint(nil), agent.WorkflowIDs...)
	cfg.SubAgentUUIDs = append([]string(nil), agent.SubAgentUUIDs...)
	cfg.Variables = append([]model.AgentVariable(nil), agent.Variables...)
	cfg.ModelConfig = agent.ModelConfig

	// agent 名称（供多 agent 主管 Description / 子 agent 路由说明）
	if agent.Name != nil {
		cfg.AgentName = *agent.Name
	}

	// 生成式UI：统一默认开启（前端无感——模型按需调用 render_ui 才渲染卡片/表格/按钮，
	// 不调用就是纯文本，没有副作用）。不再依赖每个 agent 的开关，历史数据也一并生效。
	cfg.EnableUI = true

	// 代码沙箱默认开关：跟随 agent 的 EnableSandbox（默认关闭，属高权限能力需显式开启）；
	// 会话级「+」菜单开关会在 chat.go 覆盖此默认。
	cfg.EnableSandbox = agent.EnableSandbox != nil && *agent.EnableSandbox
	cfg.EnableBrowser = agent.EnableBrowser != nil && *agent.EnableBrowser

	// 处理SystemPrompt可能为nil的情况
	if agent.SystemPrompt != nil {
		cfg.SystemPrompt = *agent.SystemPrompt
	}

	// 能力声明（多 agent 编排路由用，可空）
	if agent.Capability != nil {
		cfg.Capability = *agent.Capability
	}

	return cfg, nil
}
