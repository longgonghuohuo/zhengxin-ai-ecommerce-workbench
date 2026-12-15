// 图标注册表类型声明文件

export interface IconInfo {
  content: string
  pluginName?: string
}

export declare const iconRegistry: Record<string, IconInfo>
export declare const iconNames: string[]
export declare const iconsByPlugin: {
  system: string[]
  [pluginName: string]: string[]
}
