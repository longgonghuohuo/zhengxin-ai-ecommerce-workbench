/**
 * 拆解框架：11 大类 60 维度。移植自交付包 framework.js，维度、提示与示例逐条保持原样。
 *
 * 前端副本只驱动拆解表格 UI（分组、列名和占位示例）。模型指令与证据分类以服务端
 * canonicalAnalyzeFields 为权威，前端不能通过请求改写维度名称、类别或提示。
 *
 * cls 的含义（下游出图按它分流）：
 *  A = 版式类，每版随机组合求变化
 *  B = 风格类，锁定产品调性，提炼「视觉基因」时只取这一类
 *  C = 信息类，只用用户自己输入的产品信息，不得编造
 * 维度自带 cls 时覆盖所属大类的 cls。
 */

export type DimensionClass = 'A' | 'B' | 'C'

export interface FrameworkDimension {
  key: string
  name: string
  cls?: DimensionClass
  hint?: string
  samples?: string[]
}

export interface FrameworkCategory {
  name: string
  cls: DimensionClass
  dims: FrameworkDimension[]
}

export const DECOMPOSE_FRAMEWORK: FrameworkCategory[] = [
  { name: "风格定位", cls: "B", dims: [
    { key: "styleOverall", name: "整体风格", hint: "国风/轻奢/极简/INS/法式/中式复古/森系/国潮", samples: ["法式温柔轻婚礼风", "中式喜庆国风", "ins极简高级风", "轻奢香槟金风"] },
    { key: "styleTag", name: "风格标签", hint: "高级感/仪式感/浪漫感/氛围感/治愈感/复古感", samples: ["仪式感+浪漫感", "高级感+氛围感", "喜庆+珍藏感", "治愈+少女感"] },
    { key: "toneWord", name: "调性关键词", hint: "高端/平价/年轻化/复古/文艺/商务", samples: ["高端文艺", "年轻浪漫", "传统喜庆", "轻奢克制"] },
  ]},
  { name: "色彩系统", cls: "B", dims: [
    { key: "mainColor", name: "主色调", hint: "红/金/白/黑/莫兰迪/马卡龙/大地色，占比≥70%", samples: ["香槟金为主底", "正红+枣红主调", "奶油粉主底", "米白+浅木主调"] },
    { key: "assistColor", name: "辅助色", hint: "占比10%~30%，平衡画面", samples: ["暖白辅助", "金色辅助", "豆沙粉辅助", "浅灰辅助"] },
    { key: "accentColor", name: "点缀色", hint: "≤10%，突出卖点/按钮", samples: ["烫金点缀", "酒红点缀", "玫瑰金点缀", "墨绿点缀"] },
    { key: "colorCount", name: "色彩数量", hint: "1/2/3/3+色，高客单≤3色", samples: ["3色克制", "2色极简", "3色", "2色"] },
    { key: "saturation", name: "饱和度", hint: "高=抓眼促销，低=高级", samples: ["低饱和显高级", "中饱和", "高饱和抓眼", "低饱和"] },
    { key: "brightness", name: "明度", hint: "高亮/暗调/中调", samples: ["高亮通透", "中调", "暗调显质感", "高亮"] },
    { key: "warmth", name: "冷暖倾向", hint: "暖色温馨喜庆/冷色清爽高级", samples: ["暖色系喜庆", "暖金调", "中性偏暖", "冷调高级"] },
    { key: "colorLogic", name: "配色逻辑", hint: "同色系/撞色/邻近色/对比色", samples: ["同色系和谐", "红金撞色", "邻近色过渡", "低对比统一"] },
    { key: "colorEmotion", name: "色彩情绪", hint: "喜庆/浪漫/高级/治愈/活力/沉稳", samples: ["浪漫", "喜庆庄重", "高级沉稳", "治愈"] },
  ]},
  { name: "构图布局", cls: "A", dims: [
    { key: "subjectPos", name: "主体位置", hint: "居中/偏左/偏右/偏上/偏下", samples: ["居中稳定", "偏左留文案区", "居中略偏下", "黄金分割右"] },
    { key: "compose", name: "构图方式", hint: "三角/对角线/黄金分割/对称/放射/框架", samples: ["三角构图稳定", "对角线张力", "对称构图", "中心放射"] },
    { key: "layout", name: "版式布局", hint: "左文右图/上文下图/上文右图/纯图无文案", samples: ["上文下图", "左文右图", "上文右图", "纯图氛围"] },
    { key: "whitespace", name: "留白比例", hint: "10%~80%，越多越高级", samples: ["留白约50%高级", "留白35%", "留白60%极简", "留白25%信息密"] },
    { key: "focus", name: "视觉重心", hint: "产品/文案/场景/价格/卖点", samples: ["重心在产品", "重心产品+主标题", "重心场景氛围", "重心卖点"] },
    { key: "layer", name: "层级关系", hint: "前景/中景/背景，前虚-中实-后虚", samples: ["前虚中实后虚", "中景主体清晰", "三层空间分明", "扁平单层"] },
    { key: "sightFlow", name: "视线流向", hint: "Z型/F型/对角线/中心辐射", samples: ["中心辐射", "Z型浏览", "对角线引导", "F型从上到下"] },
    { key: "guide", name: "视觉引导", hint: "箭头/光束/线条/手势/光影", samples: ["光影聚焦引导", "丝带线条引导", "无强引导", "光束打向主体"] },
  ]},
  { name: "产品展示", cls: "A", dims: [
    { key: "ratio", name: "产品占比", hint: "建议≥50%，避免喧宾夺主", samples: ["占比60%", "占比55%", "占比70%特写", "占比45%场景化"] },
    { key: "state", name: "展示状态", hint: "静态/动态/悬浮/摆拍/手持", samples: ["桌面摆拍", "悬浮居中", "手持展示", "开合动态"] },
    { key: "complete", name: "展示完整度", hint: "全展示/局部特写/细节放大", samples: ["整体全展示", "整体+细节角", "局部特写工艺", "细节放大"] },
    { key: "angle", name: "产品角度", cls: "B", hint: "正面/45°/俯拍/仰拍/侧拍/微距", samples: ["45°俯拍显质感", "正面平视", "俯拍平铺", "侧45°立体"] },
    { key: "special", name: "特殊展示", hint: "开合/爆炸图/结构拆解/尺寸对比", samples: ["礼盒开合展示", "无", "结构拆解露工艺", "尺寸对比参照"] },
  ]},
  { name: "材质工艺", cls: "B", dims: [
    { key: "material", name: "材质表现", hint: "纸质/丝绸/金属/亚克力/布艺/木质", samples: ["哑光纸质", "丝绸缎面", "烫金卡纸", "亚克力通透"] },
    { key: "surface", name: "表面质感", hint: "哑光/亮光/磨砂/覆膜/烫金/UV/压纹/浮雕", samples: ["哑光+局部烫金", "压纹浮雕", "磨砂覆膜", "UV高光"] },
    { key: "craft", name: "工艺展示", hint: "烫金/UV/压纹/镂空/刺绣/印刷", samples: ["烫金工艺突出", "镂空雕花", "压纹细节", "刺绣纹样"] },
    { key: "detail", name: "细节清晰度", hint: "高/中/低，避免发虚", samples: ["细节高清可见", "中等清晰", "细节锐利", "高清纹理"] },
  ]},
  { name: "镜头语言", cls: "B", dims: [
    { key: "shotSize", name: "景别", hint: "大景/中景/特写/微距", samples: ["中景展整体", "特写显细节", "中景", "微距工艺"] },
    { key: "camera", name: "机位", hint: "平视/仰拍/俯拍/侧拍", samples: ["俯拍平铺类", "平视立体类", "侧俯45°", "平视"] },
    { key: "lens", name: "焦段感", hint: "广角/标准/长焦，标准无畸变", samples: ["标准焦段无畸变", "长焦显质感", "标准", "标准"] },
    { key: "dof", name: "景深", hint: "大景深背景清晰/小景深背景虚化", samples: ["小景深虚化背景", "中景深", "小景深突出主体", "大景深场景"] },
  ]},
  { name: "光影质感", cls: "B", dims: [
    { key: "lightDir", name: "光源方向", hint: "左/右/顶/侧/逆/顺光", samples: ["侧光勾质感", "逆光氛围", "柔顶光", "侧逆光"] },
    { key: "lightType", name: "光线类型", hint: "柔光/硬光/混合光", samples: ["柔光高级", "混合光", "硬光张力", "自然柔光"] },
    { key: "shadow", name: "阴影表现", hint: "无/自然/硬阴影", samples: ["自然阴影真实", "轻柔阴影", "硬阴影", "自然投影"] },
    { key: "highlight", name: "高光处理", hint: "强/弱/无高光", samples: ["弱高光哑面", "局部强高光", "弱高光", "金属强高光"] },
    { key: "contrast", name: "明暗对比", hint: "高对比抓眼/低对比高级", samples: ["低对比高级", "中对比", "高对比抓眼", "低对比"] },
  ]},
  { name: "背景场景", cls: "B", dims: [
    { key: "bgType", name: "背景类型", hint: "纯色/实景空间/搭景摄影/概念氛围/混合", samples: ["搭景棚拍桌面", "概念氛围光斑", "纯色渐变底", "实景婚礼场"] },
    { key: "tableLayer", name: "承载层(桌面)", hint: "布艺/木纹/亚克力/大理石/金属/皮革", samples: ["大理石桌面", "木纹温馨", "红丝绒布", "亚克力镜面"] },
    { key: "envLayer", name: "环境层(背景板)", hint: "棉布/纸背景/渐变板/柔焦布景", samples: ["柔焦渐变板", "纱幔柔焦", "纸纹背景", "无边界虚化"] },
    { key: "propLayer", name: "点缀层(道具)", cls: "A", hint: "花/丝带/光斑/喜字/蜡烛/礼盒堆叠", samples: ["满天星+丝带", "玫瑰花瓣+光斑", "喜字+金丝带", "蜡烛+花艺"] },
    { key: "spaceVF", name: "空间虚实", hint: "实焦=产品/虚焦=背景，对比越强主体越突出", samples: ["前景虚中景实", "背景大虚化", "整体实焦", "强虚实对比"] },
    { key: "density", name: "元素疏密", hint: "极简≤3个/场景≤5个/留白款无多余", samples: ["极简≤3元素", "场景≤5元素", "留白无多余", "适度4元素"] },
    { key: "atmosphere", name: "氛围特征", hint: "温暖/冷感/梦幻/高级/活泼/简约", samples: ["浪漫梦幻", "高级简约", "温暖喜庆", "梦幻光斑"] },
  ]},
  { name: "文案系统", cls: "A", dims: [
    { key: "title", name: "主标题", cls: "C", hint: "核心卖点≤10字，字体最大", samples: ["照用户卖点·烫金高级", "照用户卖点", "照用户卖点·礼盒装", "照用户卖点"] },
    { key: "subtitle", name: "副标题", cls: "C", hint: "辅助卖点/场景/利益点", samples: ["补充场景利益点", "可定制+送配套", "加厚材质", "礼盒包装"] },
    { key: "sellType", name: "卖点类型", hint: "功能/情感/差异化卖点", samples: ["情感卖点为主", "功能卖点", "差异化卖点", "情感+差异"] },
    { key: "wordCount", name: "字数", hint: "主图文案建议≤20字", samples: ["主标≤10字", "≤15字", "≤8字", "≤20字"] },
    { key: "fontStyle", name: "字体风格", hint: "黑体/宋体/书法体/圆体/手写体", samples: ["宋体显高级", "书法体喜庆", "无衬线ins", "手写体浪漫"] },
    { key: "fontColor", name: "字体颜色", hint: "金/红/黑/白/品牌色，对比够", samples: ["烫金字", "红金字", "白字描边", "黑字"] },
    { key: "fontLevel", name: "字体层级", hint: "一级主标/二级副标/三级利益点", samples: ["三级层级清晰", "主副两级", "三级", "两级"] },
  ]},
  { name: "场景营销", cls: "B", dims: [
    { key: "useScene", name: "使用场景", hint: "婚礼/订婚/回礼/生日/纪念日", samples: ["婚礼喜宴场景", "订婚回礼", "婚房布置", "接亲仪式"] },
    { key: "giftScene", name: "礼赠/节庆场景", hint: "伴手礼/回礼/商务礼/春节/情人节", samples: ["伴手礼回礼", "喜糖礼赠", "商务婚礼", "节日礼盒"] },
    { key: "sceneLevel", name: "场景等级", hint: "白底/半场景/全场景", samples: ["半场景桌面", "白底突出产品", "全场景氛围", "半场景"] },
  ]},
  { name: "转化与情绪", cls: "A", dims: [
    { key: "sellCount", name: "核心卖点数量", hint: "聚焦1~2个，避免过载", samples: ["聚焦2个卖点", "1个核心", "2个", "1个"] },
    { key: "priceAnchor", name: "价格锚点", cls: "C", hint: "原价→现价/划线价/到手价", samples: ["照用户价格", "划线价对比", "无价格", "到手价"] },
    { key: "trust", name: "信任背书", cls: "C", hint: "认证/质检/销量/评价，小图标不遮主体", samples: ["销量背书小图标", "无", "材质质检", "好评背书"] },
    { key: "cta", name: "行动引导", hint: "立即购买/加购，低客单适用", samples: ["无强CTA高客单", "立即抢购", "无", "加入购物车"] },
    { key: "emotion", name: "主打情绪", cls: "B", hint: "仪式感/高级感/浪漫感/珍藏感/幸福感/面子", samples: ["仪式感+珍藏感", "高级感", "浪漫感+幸福感", "面子感+体面"] },
  ]},
]

/** 展平成 key → 维度（cls 已按「维度自带优先，否则继承大类」解析完成），供查表与出图分流用。 */
export const DIMENSION_INDEX: Record<string, FrameworkDimension & { cls: DimensionClass; cat: string }> =
  Object.fromEntries(
    DECOMPOSE_FRAMEWORK.flatMap((cat) =>
      cat.dims.map((d) => [d.key, { ...d, cls: d.cls ?? cat.cls, cat: cat.name }] as const),
    ),
  )
