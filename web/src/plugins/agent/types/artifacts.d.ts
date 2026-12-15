export interface CodeBlock {
  id: string;
  language: string;
  content: string;
}

// ArtifactContentType 渲染用内容类型(由后端 MIME 风格 type 或代码块语言归一化而来)。
export type ArtifactContentType =
  | "html"
  | "markdown"
  | "react"
  | "mermaid"
  | "svg"
  | "json"
  | "txt"
  | "code"
  | "a2ui"
  // custom: 业务插件通过 registerArtifactRenderer 注册的自定义造物类型
  // (真正的渲染组件按 artifact.type 从注册表取)
  | "custom";

export type ArtifactRenderMethod =
  | "iframe"
  | "simple"
  | "sandpack"
  | "react-runner";

// ArtifactVersion 版本栈中的一个版本(append-only)。
export interface ArtifactVersion {
  version: number;
  content: string;
  command?: string; // create | update | rewrite
  createdAt?: string;
}

export interface Artifact {
  id: string; // 稳定标识：DB artifact 用 artifactId；临时代码块预览用自生成 id
  lastUpdateTime: number;
  // DB 版本栈相关
  artifactId?: string; // DB 业务标识(= id for DB artifacts)
  version?: number; // 当前展示的版本号
  versions?: ArtifactVersion[]; // 全部版本(升序)；临时代码块为单版本/缺省
  // 内容
  content?: string; // 当前展示版本的内容(= versions[version-1].content)
  title?: string;
  type?: string; // MIME 风格：text/html、application/vnd.react 等
  language?: string;
  contentType?: ArtifactContentType;
  renderMethod?: ArtifactRenderMethod;
  // 流式生成中(占位 slot)：react/mermaid 这类需完整代码才能渲染的类型在此期间显示源码，避免半截报错
  streaming?: boolean;
  // 杂项/历史兼容
  index?: number;
  messageId?: string;
  identifier?: string;
  startLine?: number;
  endLine?: number;
}

export type ArtifactFiles =
  | {
      "App.tsx": string;
      "index.tsx": string;
      "/components/Artifacts/Mermaid.tsx": string;
    }
  | Partial<{
      [x: string]: string | undefined;
    }>;
