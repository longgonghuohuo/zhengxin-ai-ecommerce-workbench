import type {
  Artifact as ArtifactType,
  ArtifactContentType,
  ArtifactRenderMethod,
} from "../types/artifacts";
import { getArtifactRenderer } from "./artifact-renderer-registry";

// resolveArtifactRender 把后端 MIME 风格 type(或代码块语言)归一化为前端渲染用的
// contentType + renderMethod。SSE/历史/代码块预览共用一处口径。
export function resolveArtifactRender(
  type?: string,
  language?: string
): { contentType: ArtifactContentType; renderMethod: ArtifactRenderMethod } {
  const t = (type || "").toLowerCase();
  const lang = (language || "").toLowerCase();

  // 业务插件注册的自定义造物类型优先（渲染组件按 artifact.type 从注册表取）
  if (getArtifactRenderer(t))
    return { contentType: "custom", renderMethod: "simple" };

  if (t === "text/html" || lang === "html")
    return { contentType: "html", renderMethod: "iframe" };
  if (t === "image/svg+xml" || lang === "svg")
    return { contentType: "svg", renderMethod: "iframe" };
  if (t === "application/vnd.mermaid" || lang === "mermaid")
    return { contentType: "mermaid", renderMethod: "simple" };
  if (t === "text/markdown" || lang === "markdown" || lang === "md")
    return { contentType: "markdown", renderMethod: "simple" };
  if (
    t === "application/vnd.react" ||
    ["jsx", "tsx", "react"].includes(lang)
  )
    return { contentType: "react", renderMethod: "react-runner" };
  if (t === "application/vnd.a2ui" || lang === "a2ui")
    return { contentType: "a2ui", renderMethod: "simple" };
  if (t === "application/json" || lang === "json")
    return { contentType: "json", renderMethod: "simple" };
  if (t === "text/plain" || lang === "txt" || lang === "text")
    return { contentType: "txt", renderMethod: "simple" };
  return { contentType: "code", renderMethod: "simple" };
}

// tryFixJsonTail 对一段前缀做状态机修复：补未闭合引号、去悬空逗号、冒号后补 null、按栈补闭合括号。
function tryFixJsonTail(sub: string): unknown | null {
  let inStr = false;
  let esc = false;
  const stack: string[] = [];
  for (let i = 0; i < sub.length; i++) {
    const c = sub[i];
    if (esc) {
      esc = false;
      continue;
    }
    if (inStr) {
      if (c === "\\") esc = true;
      else if (c === '"') inStr = false;
      continue;
    }
    if (c === '"') inStr = true;
    else if (c === "{") stack.push("}");
    else if (c === "[") stack.push("]");
    else if (c === "}" || c === "]") stack.pop();
  }
  let fixed = sub;
  if (inStr) fixed += '"';
  const t = fixed.trimEnd();
  if (t.endsWith(":")) fixed = `${t}null`;
  else if (t.endsWith(",")) fixed = t.slice(0, -1);
  for (let i = stack.length - 1; i >= 0; i--) fixed += stack[i];
  try {
    return JSON.parse(fixed);
  } catch {
    return null;
  }
}

/**
 * repairPartialJson - 容错解析流式中的半截 JSON（a2ui 造物渐进渲染用）。
 * 策略：原样 parse → 状态机截尾修复 → 仍失败则回退到最近几个「安全分界」
 * (非字符串状态的逗号/开括号)截尾重试(覆盖 key 写一半这类截断点)；全部失败返回 null。
 */
export function repairPartialJson(s: string): unknown | null {
  const raw = (s || "").trim();
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    /* 走修复 */
  }
  const direct = tryFixJsonTail(raw);
  if (direct != null) return direct;

  // 收集安全分界点后从后往前重试（最多 8 个，避免极端长串开销）
  let inStr = false;
  let esc = false;
  const points: number[] = [];
  for (let i = 0; i < raw.length; i++) {
    const c = raw[i];
    if (esc) {
      esc = false;
      continue;
    }
    if (inStr) {
      if (c === "\\") esc = true;
      else if (c === '"') inStr = false;
      continue;
    }
    if (c === '"') inStr = true;
    else if (c === "," || c === "{" || c === "[") points.push(i);
  }
  for (let k = points.length - 1; k >= 0 && k >= points.length - 8; k--) {
    const cut = raw[points[k]] === "," ? points[k] : points[k] + 1;
    const repaired = tryFixJsonTail(raw.slice(0, cut));
    if (repaired != null) return repaired;
  }
  return null;
}

// artifactTypeLabel 把后端 type/语言转成人类可读标签(造物卡片/目录共用)。
export function artifactTypeLabel(type?: string, language?: string): string {
  const t = (type || "").toLowerCase();
  const custom = getArtifactRenderer(t);
  if (custom) return custom.label;
  if (t === "text/html") return "HTML";
  if (t === "application/vnd.react") return "React";
  if (t === "application/vnd.mermaid") return "Mermaid";
  if (t === "image/svg+xml") return "SVG";
  if (t === "text/markdown") return "Markdown";
  if (t === "application/vnd.a2ui") return "UI 卡片";
  if (t === "application/vnd.code") return language || "代码";
  return language || "文本";
}

// artifactExt 下载文件用的扩展名。
export function artifactExt(type?: string, language?: string): string {
  const t = (type || "").toLowerCase();
  const custom = getArtifactRenderer(t);
  if (custom) return custom.ext;
  if (t === "text/html") return "html";
  if (t === "application/vnd.react") return "tsx";
  if (t === "application/vnd.mermaid") return "mmd";
  if (t === "image/svg+xml") return "svg";
  if (t === "text/markdown") return "md";
  if (t === "application/vnd.a2ui") return "json";
  if (language) return language;
  return "txt";
}

// downloadArtifactContent 把造物内容存为本地文件(目录「全部下载」/面板下载共用)。
export function downloadArtifactContent(args: {
  title?: string;
  content?: string;
  type?: string;
  language?: string;
}): void {
  const blob = new Blob([args.content || ""], {
    type: "text/plain;charset=utf-8",
  });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  const base = (args.title || "artifact").replace(/[^\w一-龥.-]+/g, "_");
  a.download = `${base}.${artifactExt(args.type, args.language)}`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}

/**
 * Parses artifacts from text using custom syntax
 * This is a simplified version of the parseArtifacts function shown in the code snippet
 */
export function parseArtifacts(
  text: string,
  updateArtifacts: (artifacts: ArtifactType[]) => void
): {
  text: string;
  artifacts: ArtifactType[];
} {
  const artifacts: ArtifactType[] = [];
  let processedText = text;

  // Regular expression to match artifact blocks
  const artifactRegex =
    /:::artifact{id="([^"]+)"}\s*([\s\S]*?)(?=(?::::artifact{|$))/g;
  let match;

  // First, process explicit artifact blocks
  while ((match = artifactRegex.exec(text)) !== null) {
    const [fullMatch, id, content] = match;

    // Create base artifact
    const artifact: ArtifactType = {
      id,
      title: `${id} ${artifacts.length + 1}`,
      type: "text",
      content: content.trim(),
      messageId: "",
      index: artifacts.length,
      lastUpdateTime: Date.now(),
    };

    // Try to extract title from first line if it exists
    const contentLines = content.trim().split("\n");
    if (contentLines.length > 0 && !contentLines[0].startsWith("```")) {
      artifact.title = contentLines[0].trim();
      artifact.content = contentLines.slice(1).join("\n").trim();
    }

    // Check if content is code
    if (artifact.content?.startsWith("```")) {
      artifact.type = "code";
      // Extract language if specified
      const langMatch = artifact.content.match(/```(\w+)?/);
      if (langMatch && langMatch[1]) {
        const language = langMatch[1];
        artifact.language = language;
        artifact.type = "application/vnd.code-html";

        // Determine artifact type based on language
        if (language === "html") {
          // Use iframe rendering for HTML content
          artifact.type = "text/html";
          artifact.renderMethod = "iframe" as const;
          artifact.contentType = "html";
        } else if (language === "markdown" || language === "md") {
          artifact.type = "text/markdown";
          artifact.renderMethod = "iframe" as const;
          artifact.contentType = "markdown";
        } else if (language === "json") {
          artifact.type = "code";
          artifact.renderMethod = "iframe" as const;
          artifact.contentType = "json";
        } else if (language === "mermaid") {
          artifact.type = "application/vnd.mermaid";
          artifact.renderMethod = "iframe" as const;
          artifact.contentType = "mermaid";
        } else if (
          language === "jsx" ||
          language === "tsx" ||
          language === "react" ||
          language === "javascript" ||
          language === "js" ||
          language === "typescript" ||
          language === "ts"
        ) {
          // Keep using Sandpack for React and related code
          artifact.type = "application/vnd.react";
          artifact.renderMethod = "sandpack" as const;
          artifact.contentType = "react";
        } else {
          // For other code types, use simple rendering
          artifact.type = "code";
          artifact.renderMethod = "simple" as const;
          artifact.contentType = "code";
        }
      }

      // Remove code block markers
      artifact.content = artifact.content
        .replace(/```\w*\n?|\n?```/g, "")
        .trim();

      // Special handling for code artifacts
      if (artifact.type === "application/vnd.code-html") {
        // Remove self-assignment
        // artifact.content = artifact.content;
      }
    }

    artifacts.push(artifact);
    // Remove the artifact block from the text, including the ::: markers
    processedText = processedText.replace(fullMatch, "");
  }

  // Now, process standalone HTML code blocks
  const htmlCodeBlockRegex = /```html\s*\n([\s\S]*?)```/g;
  let htmlMatch;

  while ((htmlMatch = htmlCodeBlockRegex.exec(text)) !== null) {
    const [fullMatch, htmlContent] = htmlMatch;

    // Create an artifact for the HTML code block using iframe rendering
    const artifact: ArtifactType = {
      id: `html-${Date.now()}-${artifacts.length}`,
      title: `HTML Snippet ${artifacts.length + 1}`,
      type: "text/html",
      content: htmlContent.trim(),
      messageId: "",
      index: artifacts.length,
      lastUpdateTime: Date.now(),
      renderMethod: "iframe" as const,
      contentType: "html",
    };

    artifacts.push(artifact);

    // We don't remove HTML code blocks from the text to maintain the original message
    // but we could if needed with:
    processedText = processedText.replace(fullMatch, "");
  }

  // Add handling for markdown code blocks too
  const markdownCodeBlockRegex = /```(markdown|md)\s*\n([\s\S]*?)```/g;
  let mdMatch;

  while ((mdMatch = markdownCodeBlockRegex.exec(text)) !== null) {
    const [fullMatch, , markdownContent] = mdMatch;

    // Create an artifact for the Markdown code block
    const artifact: ArtifactType = {
      id: `md-${Date.now()}-${artifacts.length}`,
      title: `Markdown Snippet ${artifacts.length + 1}`,
      type: "text/markdown",
      content: markdownContent.trim(),
      messageId: "",
      index: artifacts.length,
      lastUpdateTime: Date.now(),
      renderMethod: "iframe" as const,
      contentType: "markdown",
    };

    artifacts.push(artifact);
    processedText = processedText.replace(fullMatch, "");
  }

  // Add handling for JSON code blocks
  const jsonCodeBlockRegex = /```json\s*\n([\s\S]*?)```/g;
  let jsonMatch;

  while ((jsonMatch = jsonCodeBlockRegex.exec(text)) !== null) {
    const [fullMatch, jsonContent] = jsonMatch;

    // Create an artifact for the JSON code block
    const artifact: ArtifactType = {
      id: `json-${Date.now()}-${artifacts.length}`,
      title: `JSON Snippet ${artifacts.length + 1}`,
      type: "code",
      content: jsonContent.trim(),
      language: "json",
      messageId: "",
      index: artifacts.length,
      lastUpdateTime: Date.now(),
      renderMethod: "iframe" as const,
      contentType: "json",
    };

    artifacts.push(artifact);
    processedText = processedText.replace(fullMatch, "");
  }

  // Add handling for mermaid code blocks
  const mermaidCodeBlockRegex = /```mermaid\s*\n([\s\S]*?)```/g;
  let mermaidMatch;

  while ((mermaidMatch = mermaidCodeBlockRegex.exec(text)) !== null) {
    const [fullMatch, mermaidContent] = mermaidMatch;

    // Create an artifact for the Mermaid code block
    const artifact: ArtifactType = {
      id: `mermaid-${Date.now()}-${artifacts.length}`,
      title: `Diagram ${artifacts.length + 1}`,
      type: "application/vnd.mermaid",
      content: mermaidContent.trim(),
      messageId: "",
      index: artifacts.length,
      lastUpdateTime: Date.now(),
      renderMethod: "iframe" as const,
      contentType: "mermaid",
    };

    artifacts.push(artifact);
    processedText = processedText.replace(fullMatch, "");
  }

  // Update artifacts if any were found
  if (artifacts.length > 0) {
    updateArtifacts(artifacts);
  }

  return {
    text: (processedText || "")?.trim() ?? "",
    artifacts,
  };
}
