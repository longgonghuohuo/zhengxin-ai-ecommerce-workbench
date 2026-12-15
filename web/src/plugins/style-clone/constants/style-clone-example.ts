import type { FeatureExample } from '@/plugins/visual-showcase/types'

const assetRoot = `${import.meta.env.BASE_URL}feature-examples/style-clone`
const referenceRoot = assetRoot

export const styleCloneExample: FeatureExample = {
  id: 'style-clone-cafe-bag-demo-v1',
  title: '一张产品图，变成有氛围的场景图',
  provenance: 'AI 演示素材 · 非实际任务结果',
  description: '参考这组图片的暖色、窗边光线与咖啡馆氛围，为产品制作同风格场景图。',
  before: {
    src: `${assetRoot}/before.jpg`,
    alt: '浅灰背景上的棕色双提手手提包，演示产品图',
    label: '输入 · 产品原图',
    caption: '提供清晰的产品照片，展示外形、颜色与细节。',
  },
  after: {
    src: `${assetRoot}/after.jpg`,
    alt: '同款棕色手提包置于咖啡馆木桌和窗边暖光中，AI 演示效果图',
    label: '输出 · 风格效果图',
    caption: '展示参考风格应用后的场景效果，实际成图需核对产品细节。',
  },
  references: [
    {
      src: `${referenceRoot}/reference-1.jpg`,
      alt: '咖啡馆窗边的柔和侧光参考',
      label: '参考图 1',
      caption: '窗边侧光与自然阴影',
    },
    {
      src: `${referenceRoot}/reference-2.jpg`,
      alt: '咖啡馆木质门廊与低饱和色调参考',
      label: '参考图 2',
      caption: '木质环境与低饱和配色',
    },
    {
      src: `${referenceRoot}/reference-3.jpg`,
      alt: '咖啡馆暖色木质背景和生活氛围参考',
      label: '参考图 3',
      caption: '暖色背景与生活氛围',
    },
  ],
  steps: [
    {
      title: '选择参考风格',
      description: '从风格库选择，或上传 3–8 张风格一致的参考图，联合拆解配色、光线与构图。',
    },
    {
      title: '上传自己的产品',
      description:
        '上传清晰的产品图，补充产品信息，并识别产品与展示方式。本范例演示无人物静物场景。',
    },
    {
      title: '生成并检查结果',
      description:
        '选择模型、比例和数量后生成，再核对外形、颜色、材质及结构细节。此处图片仅用于说明使用方式。',
    },
  ],
}
