import type { AgentCard, HumanRole } from '../types'

/**
 * 智能体与碳基岗位。
 *
 * ⚠️ 虚构样板数据，不含人数与任何业绩数字。
 *
 * 每个智能体都要回答同一个问题：**它固化的是谁的判断？** —— 这是课件里 M2 的定义，
 * 「不是 AI 替人做事，而是把高手的判断变成普通人可稳定调用的能力」。
 * 答不上来的，就不是 M2，只是有人在用 AI。
 *
 * carrier 对齐课件的技术选型阶梯：Prompt → Skills / Agent → 工作流 → 定制开发 → 私有化平台。
 */
export const AGENTS: AgentCard[] = [
  {
    id: 'chip',
    name: '选品标准芯片',
    codename: 'Chip',
    stage: 'product',
    extracts:
      '老板的选品与审美判断 —— 从「认为会爆且爆了 / 认为会爆却没爆 / 没看好却爆了」三类历史案例里反推出来',
    carrier: 'Skill（一份可读可改的标准文档）+ 打分 Agent',
    boundary: '只做分级与风险提示。最终下注仍然是老板的动作，它不替任何人承担商业责任。',
  },
  {
    id: 'scout',
    name: '结构拆解手',
    codename: 'Scout',
    stage: 'product',
    extracts: '产品经理拆解爆款的方法：哪些要素在起作用，哪些只是装饰',
    carrier: 'Agent + 要素频次统计',
    boundary: '只给拆解结论，不判断这个结论适不适合自家品牌。',
  },
  {
    id: 'radar',
    name: '大盘雷达',
    codename: 'Radar',
    stage: 'operation',
    extracts: '运营看盘的口径：什么算异动、什么只是正常波动',
    carrier: 'Prompt + 定时任务',
    boundary: '只报异动，不解释异动的商业含义。',
  },
  {
    id: 'prism',
    name: '定价推演',
    codename: 'Prism',
    stage: 'operation',
    extracts: '运营主管算真实增量的方法 —— 剔除自然流量之后还剩多少',
    carrier: 'Skill + 模拟计算',
    boundary: '给方案和各自的代价，不替人定最终价格。',
  },
  {
    id: 'copy',
    name: '文案能力模块',
    codename: 'Copy',
    stage: 'operation',
    extracts: '写得最好的那个运营的表达标准',
    carrier: 'Skill',
    boundary: '不许编造产品事实，所有卖点必须可举证。',
  },
  {
    id: 'layout',
    name: '页面结构师',
    codename: 'Layout',
    stage: 'operation',
    extracts: '高转化详情页的说服顺序：痛点 → 卖点 → 场景 → 证明 → 对比 → 保障',
    carrier: 'Skill + 生成 Agent',
    boundary: '结构可以复用，产品事实与合规表述由人把关。',
  },
  {
    id: 'atelier',
    name: '视觉标准官',
    codename: 'Atelier',
    stage: 'design',
    extracts: '视觉负责人的筛选标准与禁区 —— 审美不是好看，是在无标准处建标准',
    carrier: 'Skill（风格与禁区文档）+ 评分 Agent',
    boundary: '打分与标红，不做最终上线决定。',
  },
  {
    id: 'loom',
    name: '批量出图',
    codename: 'Loom',
    stage: 'design',
    extracts: '成功结构的可复用部分 —— 固定什么、变什么',
    carrier: '工作流',
    boundary: '产品不可变形的位置、品牌色与禁区是硬约束，不许越过。',
  },
  {
    id: 'script',
    name: '内容编剧',
    codename: 'Script',
    stage: 'media',
    extracts: '编导拆爆款的方法：每一秒要证明什么',
    carrier: 'Skill + 分镜 Agent',
    boundary: '出结构与脚本，不判断这条选题值不值得投预算。',
  },
  {
    id: 'reel',
    name: '素材生产线',
    codename: 'Reel',
    stage: 'media',
    extracts: '从分镜到成片的稳定交接方式',
    carrier: '工作流（抽帧 → 风格分析 → 图片生成 → 视频生成）',
    boundary: '每个节点都有人工审核位，不是一键成片。',
  },
  {
    id: 'helm',
    name: '投放操盘',
    codename: 'Helm',
    stage: 'media',
    extracts: '投放判断：什么时候加、什么时候停',
    carrier: 'Agent + 护栏规则',
    boundary: '护栏之内自动执行，越界必须停下来等人。',
  },
  {
    id: 'echo',
    name: '客服前台',
    codename: 'Echo',
    stage: 'service',
    extracts: '优秀客服的应答与判定标准',
    carrier: 'Skill + 对话 Agent',
    boundary: '涉及金额的补偿、重大投诉一律转人工。',
  },
  {
    id: 'depot',
    name: '仓储调度',
    codename: 'Depot',
    stage: 'warehouse',
    extracts: '老仓管对货位、波次与备货节奏的那套熟悉度',
    carrier: 'Skill + 定时任务',
    boundary: '只排顺序与提预警，动多少货、跟哪家供应商谈，仍然是人的决定。',
  },
  {
    id: 'ledger',
    name: '账房',
    codename: 'Ledger',
    stage: 'finance',
    extracts: '财务的对账口径与摊销规则',
    carrier: 'Prompt + 定时任务',
    boundary: '只归集与标异常，不做任何需要签字的判断。',
  },
  {
    id: 'compass',
    name: '人事伙伴',
    codename: 'Compass',
    stage: 'people',
    extracts: '用人部门对能力项的定义',
    carrier: 'Skill',
    boundary: '只摆事实与排序，绝不生成建议评级或去留意见。',
  },
]

/**
 * 碳基岗位。刻意不写人数 —— 课件的立场是「关键不是省人，是部门指标有没有可证明的变化」。
 * 这里只描述同一个岗位在改造前后每天在做什么。
 */
export const HUMAN_ROLES: HumanRole[] = [
  {
    id: 'boss',
    stage: 'product',
    title: '老板 / 选品拍板人',
    before: '每一款都要亲自解释一遍判断标准，解释完团队还是复述不出来',
    after: '维护标准文档，只终审高等级候选，把时间留给品牌边界与最终下注',
  },
  {
    id: 'pm',
    stage: 'product',
    title: '产品经理',
    before: '手工翻榜单、拼材料，会上一半时间在对齐信息',
    after: '判断机器给的拆解结论适不适合自家，以及决定哪一条假设值得进测试',
  },
  {
    id: 'supply',
    stage: 'product',
    title: '供应链',
    before: '寻源、打样、跟单、催货',
    after: '到厂、上手、面谈 —— 全公司最线下的岗位，也最难被替代',
  },
  {
    id: 'ops',
    stage: 'operation',
    title: '运营',
    before: '自己写评价、自己做表、自己盯竞品',
    after: '从执行者变成否决者：判断哪条结论能用，哪条不能',
  },
  {
    id: 'ops-lead',
    stage: 'operation',
    title: '运营主管',
    before: '跟着竞品打折，打完不知道赚没赚',
    after: '定价格护栏与预算上限，并决定复盘结论要不要改写下一轮规则',
  },
  {
    id: 'design-lead',
    stage: 'design',
    title: '视觉负责人',
    before: '找参考、逐张审图、反复改稿',
    after: '定风格与禁区、复核被标红的、对输出标准和经营指标负责',
  },
  {
    id: 'designer',
    stage: 'design',
    title: '设计',
    before: '打磨一张图，反复改细节，等老板凭感觉判断',
    after: '提经营假设、控变量、把跑赢的结构回写进生成约束',
  },
  {
    id: 'editor',
    stage: 'media',
    title: '编导',
    before: '想选题、写脚本、等排期拍摄',
    after: '拆成功结构、定每一秒要证明什么，把拍摄任务变成生产线',
  },
  {
    id: 'bd',
    stage: 'media',
    title: '达人 BD',
    before: '找达人、谈条款、处理鸽档',
    after: '没有变化 —— 谈判是人和人之间的博弈，机器进不去这个场',
  },
  {
    id: 'cs-lead',
    stage: 'service',
    title: '客服主管',
    before: '排班、抽检、处理投诉',
    after: '审带补偿的话术、接重大投诉的电话、为赔付方案签字',
  },
  {
    id: 'cs',
    stage: 'service',
    title: '客服',
    before: '三班倒接咨询，重复回答同样的问题',
    after: '只处理转过来的复杂件：情绪激烈的、超出规则的、有争议的',
  },
  {
    id: 'wh',
    stage: 'warehouse',
    title: '仓管',
    before: '定期看表、人工盘点、凭熟悉度拣货，老师傅一请假就乱',
    after: '按系统排好的波次执行，把时间花在异常件和现场处置上',
  },
  {
    id: 'fin',
    stage: 'finance',
    title: '财务负责人',
    before: '月初几天陷在对账里',
    after: '每天看异常、判现金流缺口、在申报表上签自己的名字',
  },
  {
    id: 'hr',
    stage: 'people',
    title: '人事',
    before: '照模板改岗位说明书、扫简历关键词',
    after: '从场景反推岗位，把带教变成可反复练习的陪练',
  },
]
