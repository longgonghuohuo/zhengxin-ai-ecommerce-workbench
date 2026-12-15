import type {
  PrototypeCandidate,
  PrototypeCriterion,
  PrototypeJob,
  PrototypeMember,
  PrototypeStage,
} from './prototype-types'

export const prototypeMembers: PrototypeMember[] = [
  { id: 'member-panrui', name: '潘瑞', role: '招聘负责人', department: '人力资源部' },
  { id: 'member-chuanxin', name: '传忻', role: 'HRBP', department: '人力资源部' },
  { id: 'member-linran', name: '林然', role: 'FDE 负责人', department: '解决方案部' },
  { id: 'member-zhoujia', name: '周嘉', role: '业务负责人', department: '解决方案部' },
  { id: 'member-xuting', name: '徐婷', role: '招聘运营', department: '人力资源部' },
]

export const prototypeStages: Array<{ id: PrototypeStage; label: string; shortLabel: string }> = [
  { id: 'resume', label: '简历初筛', shortLabel: '简历' },
  { id: 'hr', label: 'HR 一面', shortLabel: '一面' },
  { id: 'business', label: '业务二面', shortLabel: '二面' },
  { id: 'final', label: '终面', shortLabel: '终面' },
  { id: 'hired', label: '已录取', shortLabel: '录取' },
]

export const criterionTypeLabels: Record<PrototypeCriterion['type'], string> = {
  required: '必须项',
  preferred: '加分项',
  trainable: '可培养',
  disqualifier: '否决项',
}

const fdeCriteria: PrototypeCriterion[] = [
  {
    id: 'criterion-problem-solving',
    label: '复杂问题拆解',
    type: 'required',
    weight: 30,
    description: '能把模糊业务问题拆成可验证的技术路径，并说明取舍。',
    verificationQuestion: '请用一个真实案例说明：问题如何拆解、哪些假设被验证、最后如何取舍？',
    anchors: {
      low: '只描述结果，无法还原过程',
      medium: '能说明步骤，但缺少验证和取舍',
      high: '问题、假设、验证、取舍和复盘完整',
    },
  },
  {
    id: 'criterion-delivery',
    label: '端到端交付能力',
    type: 'required',
    weight: 30,
    description: '能从需求澄清推进到上线、回读和结果复盘。',
    verificationQuestion: '最近一次端到端交付中，你如何确认上线后的真实结果？',
    anchors: {
      low: '只负责局部编码或演示',
      medium: '完成上线，但缺少结果回读',
      high: '能证明上线、回读、业务效果与复盘闭环',
    },
  },
  {
    id: 'criterion-customer',
    label: '客户沟通与边界感',
    type: 'preferred',
    weight: 25,
    description: '能把技术判断翻译成客户可理解的选择，并守住风险边界。',
    verificationQuestion: '当客户坚持一个高风险方案时，你如何沟通并推动替代方案？',
    anchors: {
      low: '迎合或直接否定客户',
      medium: '能解释风险，但缺少可执行替代',
      high: '给出证据、替代路径和清晰的决策边界',
    },
  },
  {
    id: 'criterion-learning',
    label: '学习与复盘速度',
    type: 'trainable',
    weight: 15,
    description: '能在陌生领域快速形成可复用的方法，而不是只完成一次任务。',
    verificationQuestion: '举例说明一次你如何把失败经验沉淀成后续团队可复用的方法。',
    anchors: {
      low: '停留在“以后注意”',
      medium: '形成个人清单或经验',
      high: '落成规则、工具或自动门禁并被团队采用',
    },
  },
]

const productCriteria: PrototypeCriterion[] = [
  {
    id: 'criterion-product-outcome',
    label: '结果定义能力',
    type: 'required',
    weight: 40,
    description: '能区分功能交付、用户采用与业务结果。',
    verificationQuestion: '请说明一个项目中你如何定义并验证最终结果。',
    anchors: { low: '只描述功能', medium: '包含使用指标', high: '结果、证据与停止规则完整' },
  },
  {
    id: 'criterion-product-research',
    label: '用户研究',
    type: 'required',
    weight: 35,
    description: '能从真实行为和证据中发现关键障碍。',
    verificationQuestion: '最近一次用户研究如何改变了你的产品判断？',
    anchors: { low: '以个人感觉为主', medium: '有访谈和数据', high: '证据改变决策并完成回测' },
  },
  {
    id: 'criterion-product-ai',
    label: 'AI 产品实践',
    type: 'preferred',
    weight: 25,
    description: '理解模型能力边界，并能设计人机协作闭环。',
    verificationQuestion: '请说明一个 AI 判断必须交回给人的场景。',
    anchors: {
      low: '把 AI 当自动化按钮',
      medium: '知道保留人工确认',
      high: '有证据分层、回读与纠错闭环',
    },
  },
]

export const initialPrototypeJobs: PrototypeJob[] = [
  {
    id: 'job-fde',
    code: 'JOB-EB-C93065',
    title: 'FDE 工程师',
    department: '解决方案部',
    targetHeadcount: 2,
    status: 'recruiting',
    ownerId: 'member-panrui',
    rawJd:
      '负责企业级 AI 项目的需求澄清、方案设计、驻场协作与端到端交付；能把模糊业务问题拆成可验证路径，并推动上线和结果回读。',
    criteriaVersion: 3,
    criteria: fdeCriteria,
    stageOwners: {
      hr: 'member-chuanxin',
      business: 'member-linran',
      final: 'member-zhoujia',
      hired: 'member-xuting',
    },
    funnel: {
      resumes: 28,
      hrScheduled: 12,
      hrPassed: 7,
      secondEntered: 7,
      secondPassed: 3,
      finalEntered: 3,
      hired: 1,
    },
  },
  {
    id: 'job-ai-product',
    code: 'JOB-AI-P02814',
    title: 'AI 产品经理',
    department: '产品中心',
    targetHeadcount: 1,
    status: 'recruiting',
    ownerId: 'member-panrui',
    rawJd:
      '负责企业 AI 产品的用户研究、需求定义、方案验证与上线复盘，建立模型能力和人工决策之间的清晰边界。',
    criteriaVersion: 2,
    criteria: productCriteria,
    stageOwners: {
      hr: 'member-chuanxin',
      business: 'member-zhoujia',
      final: 'member-zhoujia',
      hired: 'member-xuting',
    },
    funnel: {
      resumes: 19,
      hrScheduled: 8,
      hrPassed: 4,
      secondEntered: 4,
      secondPassed: 2,
      finalEntered: 2,
      hired: 0,
    },
  },
]

const resumeText = `林晓\n前端 / 全栈工程师\n\n工作经历\n2022.06—至今  某科技公司  高级前端工程师\n负责企业级 AI 应用工作台，主导从需求澄清、技术方案、上线到效果回读的完整交付。\n\n代表项目\n客户服务智能体工作台：拆解 12 类业务场景，建立评测集和人工复核流程，上线后把平均处理时间降低 37%。\n\n技能\nReact、TypeScript、Node.js、Go、LLM 应用、可观测性、客户沟通。`

const makeResume = (name: string, company: string, title: string) => ({
  name: `${name}-${title}-简历.pdf`,
  mimeType: 'application/pdf',
  sizeLabel: '1.8 MB',
  parsedText: resumeText
    .replace('林晓', name)
    .replace('某科技公司', company)
    .replace('高级前端工程师', title),
  parsedSummary: [
    `现任${company}${title}`,
    '有端到端交付与客户沟通经验',
    '需要进一步核验复杂项目中的个人贡献',
  ],
})

const emptyScores = (criteria: PrototypeCriterion[]) =>
  Object.fromEntries(criteria.map((criterion) => [criterion.id, { score: 0, note: '' }]))

export const initialPrototypeCandidates: PrototypeCandidate[] = [
  {
    id: 'candidate-linxiao',
    jobId: 'job-fde',
    name: '林晓',
    currentCompany: '云杉科技',
    currentTitle: '高级前端工程师',
    source: 'HR 推荐',
    stage: 'hr',
    ownerId: 'member-chuanxin',
    dueAt: '2026-08-26',
    score: 4.1,
    aiScreening: {
      overallScore: 4.2,
      summary: '端到端交付和客户沟通经历较匹配，后端排障深度仍需在一面核验。',
      greeting:
        '你好林晓，我是正心 AI 的招聘负责人。看过你负责企业级 AI 工作台完整交付的经历，与我们正在招聘的 FDE 工程师很契合，想邀请你聊聊项目交付和客户协作，不知近期是否方便沟通？',
      criteriaNotes: [
        {
          criterionId: 'criterion-problem-solving',
          score: 4,
          note: '简历有问题拆解与评测流程证据。',
        },
        {
          criterionId: 'criterion-delivery',
          score: 5,
          note: '覆盖需求、上线和效果回读。',
        },
        {
          criterionId: 'criterion-customer',
          score: 4,
          note: '有客户服务场景经历。',
        },
        {
          criterionId: 'criterion-learning',
          score: 3,
          note: '团队复用证据需要补充。',
        },
      ],
    },
    scores: {
      'criterion-problem-solving': { score: 4, note: '能还原一次线上性能问题的拆解、验证和取舍。' },
      'criterion-delivery': { score: 4, note: '有上线与指标回读，需继续核验其个人主导范围。' },
      'criterion-customer': { score: 5, note: '能把高风险方案转成客户可理解的选择题。' },
      'criterion-learning': { score: 3, note: '有复盘习惯，但团队复用证据还不充分。' },
    },
    resume: makeResume('林晓', '云杉科技', '高级前端工程师'),
    risk: '需要核验后端排障深度',
    history: [
      {
        id: 'history-1',
        title: '进入 HR 一面',
        detail: '简历初筛通过，由传忻负责',
        at: '8 月 25 日 10:20',
      },
      {
        id: 'history-2',
        title: '简历解析完成',
        detail: '原文件与解析文字均已保存',
        at: '8 月 25 日 09:58',
      },
    ],
    stageRecords: [
      {
        id: 'record-linxiao-resume',
        stage: 'resume',
        title: '简历初筛通过',
        at: '8 月 25 日 10:20',
        ownerName: '传忻',
        score: 4.2,
        evaluation: '端到端交付和客户沟通经历较匹配，后端排障深度留到 HR 一面核验。',
        materials: [
          { type: 'resume', label: '林晓-高级前端工程师-简历.pdf' },
          { type: 'score', label: 'AI 初筛建议 4.2 分' },
          { type: 'decision', label: '进入 HR 一面' },
        ],
      },
    ],
  },
  {
    id: 'candidate-zhoukai',
    jobId: 'job-fde',
    name: '周凯',
    currentCompany: '北辰智能',
    currentTitle: '解决方案工程师',
    source: '员工内推',
    stage: 'business',
    ownerId: 'member-linran',
    dueAt: '2026-08-27',
    score: 4.4,
    scores: emptyScores(fdeCriteria),
    resume: makeResume('周凯', '北辰智能', '解决方案工程师'),
    recordingName: '周凯-HR一面.m4a',
    history: [
      { id: 'history-3', title: '进入业务二面', detail: 'HR 一面评分 4.4', at: '8 月 24 日 17:40' },
    ],
    stageRecords: [
      {
        id: 'record-zhoukai-hr',
        stage: 'hr',
        title: 'HR 一面通过',
        at: '8 月 24 日 17:40',
        ownerName: '传忻',
        score: 4.4,
        evaluation: '客户沟通成熟，能讲清技术方案的业务取舍；个人主导范围需在业务二面继续核验。',
        materials: [
          { type: 'recording', label: '周凯-HR一面.m4a' },
          { type: 'score', label: '岗位评分 4.4 分' },
          { type: 'decision', label: '进入业务二面' },
        ],
      },
      {
        id: 'record-zhoukai-resume',
        stage: 'resume',
        title: '简历初筛通过',
        at: '8 月 23 日 14:10',
        ownerName: '传忻',
        score: 4.1,
        evaluation: '解决方案经历与岗位匹配，建议进一步沟通驻场意愿。',
        materials: [{ type: 'resume', label: '周凯-解决方案工程师-简历.pdf' }],
      },
    ],
  },
  {
    id: 'candidate-chenning',
    jobId: 'job-fde',
    name: '陈宁',
    currentCompany: '远望数据',
    currentTitle: '全栈工程师',
    source: 'BOSS 直聘',
    stage: 'resume',
    ownerId: 'member-chuanxin',
    dueAt: '2026-08-26',
    score: 0,
    aiScreening: {
      overallScore: 3.9,
      summary: '全栈背景覆盖面合适，但客户现场交付和结果回读证据偏少。',
      greeting:
        '你好陈宁，我是正心 AI 的招聘负责人。看到你有全栈开发和企业 AI 项目经历，与我们 FDE 岗位的技术方向比较匹配，想进一步了解你在客户现场交付中的角色和成果，不知最近是否方便聊聊？',
      criteriaNotes: [
        {
          criterionId: 'criterion-problem-solving',
          score: 4,
          note: '有全栈问题处理经历。',
        },
        { criterionId: 'criterion-delivery', score: 4, note: '有项目交付，结果证据待核验。' },
        { criterionId: 'criterion-customer', score: 3, note: '客户协作描述较少。' },
        { criterionId: 'criterion-learning', score: 4, note: '技术覆盖面较完整。' },
      ],
    },
    scores: emptyScores(fdeCriteria),
    resume: makeResume('陈宁', '远望数据', '全栈工程师'),
    history: [
      { id: 'history-4', title: '导入简历', detail: '等待简历初筛', at: '8 月 25 日 13:12' },
    ],
    stageRecords: [
      {
        id: 'record-chenning-resume',
        stage: 'resume',
        title: 'AI 初筛完成，待 HR 确认',
        at: '8 月 25 日 13:12',
        ownerName: '传忻',
        score: 3.9,
        evaluation: '全栈背景覆盖面合适，但客户现场交付和结果回读证据偏少。',
        materials: [
          { type: 'resume', label: '陈宁-全栈工程师-简历.pdf' },
          { type: 'score', label: 'AI 初筛建议 3.9 分' },
        ],
      },
    ],
  },
  {
    id: 'candidate-wanglu',
    jobId: 'job-fde',
    name: '王璐',
    currentCompany: '光塔科技',
    currentTitle: '客户成功工程师',
    source: '猎头推荐',
    stage: 'final',
    ownerId: 'member-zhoujia',
    dueAt: '2026-08-28',
    score: 4.6,
    scores: emptyScores(fdeCriteria),
    resume: makeResume('王璐', '光塔科技', '客户成功工程师'),
    recordingName: '王璐-业务二面.mp3',
    history: [
      { id: 'history-5', title: '进入终面', detail: '业务二面通过', at: '8 月 23 日 16:05' },
    ],
  },
  {
    id: 'candidate-zhaojian',
    jobId: 'job-fde',
    name: '赵简',
    currentCompany: '深流网络',
    currentTitle: 'FDE',
    source: '人才库',
    stage: 'hired',
    ownerId: 'member-xuting',
    dueAt: '2026-09-02',
    score: 4.7,
    scores: emptyScores(fdeCriteria),
    resume: makeResume('赵简', '深流网络', 'FDE'),
    recordingName: '赵简-终面.mp3',
    history: [
      {
        id: 'history-6',
        title: '拟录用',
        detail: '终面通过，进入录用沟通',
        at: '8 月 22 日 18:30',
      },
    ],
  },
  {
    id: 'candidate-songyu',
    jobId: 'job-ai-product',
    name: '宋瑜',
    currentCompany: '墨方科技',
    currentTitle: 'AI 产品经理',
    source: '员工内推',
    stage: 'business',
    ownerId: 'member-zhoujia',
    dueAt: '2026-08-27',
    score: 4.3,
    scores: emptyScores(productCriteria),
    resume: makeResume('宋瑜', '墨方科技', 'AI 产品经理'),
    recordingName: '宋瑜-HR一面.m4a',
    history: [
      { id: 'history-7', title: '进入业务二面', detail: 'HR 一面通过', at: '8 月 25 日 11:15' },
    ],
  },
  {
    id: 'candidate-yangxi',
    jobId: 'job-ai-product',
    name: '杨希',
    currentCompany: '青果互动',
    currentTitle: '产品负责人',
    source: '招聘网站',
    stage: 'hr',
    ownerId: 'member-chuanxin',
    dueAt: '2026-08-26',
    score: 0,
    scores: emptyScores(productCriteria),
    resume: makeResume('杨希', '青果互动', '产品负责人'),
    history: [
      { id: 'history-8', title: '进入 HR 一面', detail: '简历初筛通过', at: '8 月 24 日 15:50' },
    ],
  },
]

export const nextPrototypeStage = (stage: PrototypeStage): PrototypeStage | null => {
  const index = prototypeStages.findIndex((item) => item.id === stage)
  return index >= 0 && index < prototypeStages.length - 1 ? prototypeStages[index + 1].id : null
}

export const prototypeMemberName = (memberId: string) =>
  prototypeMembers.find((member) => member.id === memberId)?.name ?? '待分配'
