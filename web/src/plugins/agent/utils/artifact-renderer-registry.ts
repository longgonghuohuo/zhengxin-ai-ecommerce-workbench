import type { ComponentType } from "react";

/**
 * 自定义造物渲染器注册表。
 *
 * 背景：造物的渲染分发原本是一条写死的 switch，业务插件想让 agent 产出「自己的一种造物」
 * （业务插件的自定义产出物）就必须去改 agent 插件的 switch —— 与后端
 * RegisterAgentToolProvider / RegisterArtifactEmittingTool 的可注册范式不对称。
 *
 * 本模块是【叶子模块】：只依赖 React 类型，不 import agent 的任何组件，
 * 业务插件在自己的入口 import 它做注册不会成环。
 *
 * 用法（业务插件入口）：
 *   registerArtifactRenderer("application/vnd.myplugin.report", {
 *     label: "拆解", ext: "json", Component: lazy(() => import("./xxx-view")),
 *   })
 */

/** 自定义渲染组件收到的 props。content 是造物正文（通常是一段指针 JSON）。 */
export interface CustomArtifactViewProps {
  content: string;
  title?: string;
  /** 造物业务标识（同一造物的多版本共享） */
  artifactId?: string;
  /** 流式生成中：内容可能是半截的，渲染方需自行容错 */
  streaming?: boolean;
}

export interface ArtifactRendererDef {
  /** 造物卡片/目录上的类型标签，如「拆解」 */
  label: string;
  /** 下载文件扩展名 */
  ext: string;
  /**
   * 是否允许在面板里直接编辑源码并存为新版本。
   * 指针型造物（内容是 ID 引用、真身在业务库里）一律留 false —— 手改指针没有意义。
   */
  editable?: boolean;
  Component: ComponentType<CustomArtifactViewProps>;
}

const registry = new Map<string, ArtifactRendererDef>();

/** 注册一种自定义造物类型的渲染器。重复注册以最后一次为准。 */
export function registerArtifactRenderer(
  type: string,
  def: ArtifactRendererDef
): void {
  const key = (type || "").trim().toLowerCase();
  if (!key) return;
  registry.set(key, def);
}

/** 取某造物类型的自定义渲染器（未注册返回 undefined，调用方回落内置分支）。 */
export function getArtifactRenderer(
  type?: string
): ArtifactRendererDef | undefined {
  const key = (type || "").trim().toLowerCase();
  if (!key) return undefined;
  return registry.get(key);
}
