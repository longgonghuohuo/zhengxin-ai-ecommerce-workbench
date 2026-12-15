import * as React from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { Runner } from "react-runner";
import mermaid from "mermaid";
import type { Artifact } from "../types/artifacts";
import { repairPartialJson, resolveArtifactRender } from "../utils/artifacts";
import { getArtifactRenderer } from "../utils/artifact-renderer-registry";
import { ChatUIView } from "./chat-ui-view";
import { Light as SyntaxHighlighter } from "react-syntax-highlighter";
import { atomOneLight } from "react-syntax-highlighter/dist/esm/styles/hljs";
import hljsJson from "react-syntax-highlighter/dist/esm/languages/hljs/json";
import hljsXml from "react-syntax-highlighter/dist/esm/languages/hljs/xml";
import hljsMarkdown from "react-syntax-highlighter/dist/esm/languages/hljs/markdown";
import hljsTypescript from "react-syntax-highlighter/dist/esm/languages/hljs/typescript";
import hljsJavascript from "react-syntax-highlighter/dist/esm/languages/hljs/javascript";
import hljsCss from "react-syntax-highlighter/dist/esm/languages/hljs/css";
import hljsPython from "react-syntax-highlighter/dist/esm/languages/hljs/python";
import hljsGo from "react-syntax-highlighter/dist/esm/languages/hljs/go";

SyntaxHighlighter.registerLanguage("json", hljsJson);
SyntaxHighlighter.registerLanguage("xml", hljsXml);
SyntaxHighlighter.registerLanguage("markdown", hljsMarkdown);
SyntaxHighlighter.registerLanguage("typescript", hljsTypescript);
SyntaxHighlighter.registerLanguage("javascript", hljsJavascript);
SyntaxHighlighter.registerLanguage("css", hljsCss);
SyntaxHighlighter.registerLanguage("python", hljsPython);
SyntaxHighlighter.registerLanguage("go", hljsGo);

// 源码视图语言归一化：映射到已注册的 hljs 语言，未知语言退回纯文本(仍自动换行)
const normalizeSourceLanguage = (language?: string): string | undefined => {
  const l = (language || "").toLowerCase();
  if (["json"].includes(l)) return "json";
  if (["html", "svg", "xml"].includes(l)) return "xml";
  if (["md", "markdown"].includes(l)) return "markdown";
  if (["ts", "tsx", "typescript"].includes(l)) return "typescript";
  if (["js", "jsx", "javascript", "react"].includes(l)) return "javascript";
  if (["css", "scss", "less"].includes(l)) return "css";
  if (["py", "python"].includes(l)) return "python";
  if (["go", "golang"].includes(l)) return "go";
  return undefined;
};

interface ArtifactRendererProps {
  artifact: Artifact;
  viewMode: "preview" | "code";
}

let mermaidInited = false;
function ensureMermaid() {
  if (!mermaidInited) {
    mermaid.initialize({ startOnLoad: false, securityLevel: "strict", theme: "default" });
    mermaidInited = true;
  }
}

// ErrorBoundary：react-runner 渲染用户代码可能抛错，隔离避免整页崩。
class RenderErrorBoundary extends React.Component<
  { children: React.ReactNode; fallback: (msg: string) => React.ReactNode },
  { error: string | null }
> {
  constructor(props: {
    children: React.ReactNode;
    fallback: (msg: string) => React.ReactNode;
  }) {
    super(props);
    this.state = { error: null };
  }
  static getDerivedStateFromError(err: Error) {
    return { error: err?.message || "渲染出错" };
  }
  render() {
    if (this.state.error) return this.props.fallback(this.state.error);
    return this.props.children;
  }
}

// SVG 居中包裹(模块级常量引用，避免每次渲染新建函数触发 effect 重跑)
const svgWrap = (c: string) =>
  `<!DOCTYPE html><html><head><style>html,body{margin:0;height:100%;display:flex;align-items:center;justify-content:center}svg{max-width:100%;max-height:100%}</style></head><body>${c}</body></html>`

// svg 流式渲染的固定文档前缀(增量 write 场景不能把内容嵌在包装中间，前缀一次写入+内容追加)
const svgStreamPrefix = svgWrap("").replace("</body></html>", "")

// LiveHtmlFrame —— 边生成边展示、零白闪：双缓冲两个 iframe，新内容先在隐藏的那个里加载完成，
// 再瞬时切换显示(旧的一直显示到新的 ready)，所以可见区永不变白。流式更新自然按「加载完成」节流。
const HTML_SANDBOX = 'allow-scripts allow-forms allow-popups allow-modals'
function LiveHtmlFrame({
  html,
  wrap,
  title,
}: {
  html: string
  wrap?: (c: string) => string
  title?: string
}) {
  const f1 = useRef<HTMLIFrameElement>(null)
  const f2 = useRef<HTMLIFrameElement>(null)
  const frontRef = useRef<1 | 2>(1)
  const lastRef = useRef<string | null>(null)
  const pendRef = useRef<string | null>(null)
  const busyRef = useRef(false)

  useEffect(() => {
    const doc = (c: string) => (wrap ? wrap(c) : c)
    const apply = (content: string) => {
      const front = frontRef.current === 1 ? f1.current : f2.current
      const back = frontRef.current === 1 ? f2.current : f1.current
      if (!back || !front) return
      busyRef.current = true
      const onload = () => {
        back.removeEventListener('load', onload)
        back.style.opacity = '1'
        back.style.zIndex = '1'
        front.style.opacity = '0'
        front.style.zIndex = '0'
        frontRef.current = frontRef.current === 1 ? 2 : 1
        busyRef.current = false
        if (pendRef.current != null && pendRef.current !== lastRef.current) {
          const c = pendRef.current
          pendRef.current = null
          lastRef.current = c
          apply(c)
        }
      }
      back.addEventListener('load', onload)
      back.srcdoc = doc(content)
    }

    if (html === lastRef.current) return
    if (busyRef.current) {
      pendRef.current = html // 加载中：存最新，加载完再追
      return
    }
    lastRef.current = html
    apply(html)
  }, [html, wrap])

  return (
    <div className="relative h-full w-full bg-white">
      <iframe
        ref={f1}
        className="absolute inset-0 h-full w-full border-0"
        style={{ opacity: 1, zIndex: 1, transition: 'opacity 120ms' }}
        title={title || '预览'}
        sandbox={HTML_SANDBOX}
      />
      <iframe
        ref={f2}
        className="absolute inset-0 h-full w-full border-0"
        style={{ opacity: 0, zIndex: 0, transition: 'opacity 120ms' }}
        title={title || '预览'}
        sandbox={HTML_SANDBOX}
      />
    </div>
  )
}

// StreamingHtmlFrame —— 流式渲染 HTML 的正解：复刻浏览器加载网页的原生行为。
// iframe 文档流只 open 一次，每帧把【新增的增量】document.write 进去——HTML 流式解析器
// 天然支持渐进渲染(半截标签会等后续字节)。对比旧方案(每帧重载整个 srcdoc)：
// 脚本只执行一次、动画不重跑、外部资源只请求一次，内容平滑往下长，不闪不卡。
// content 是累积快照且 create 场景 append-only → delta = 新快照去掉已写前缀；
// 前缀不匹配(理论不发生)时兜底重开文档一次。
// 注：写入需要访问 contentDocument → 流式期间 sandbox 含 allow-same-origin；
// 生成完成后调用方切回严格沙箱的 LiveHtmlFrame(srcdoc)，安全边界恢复。
function StreamingHtmlFrame({
  html,
  prefix,
  title,
}: {
  html: string;
  prefix?: string; // 固定文档前缀(如 svg 的包装 head)，首帧写入一次
  title?: string;
}) {
  const frameRef = useRef<HTMLIFrameElement>(null);
  const writtenRef = useRef("");
  const openedRef = useRef(false);

  useEffect(() => {
    const doc = frameRef.current?.contentDocument;
    if (!doc) return;
    const written = writtenRef.current;
    if (html === written) return;
    if (openedRef.current && html.startsWith(written)) {
      doc.write(html.slice(written.length));
      writtenRef.current = html;
      return;
    }
    // 首帧或前缀不匹配：重开文档流(仅此一次)
    doc.open();
    if (prefix) doc.write(prefix);
    doc.write(html);
    writtenRef.current = html;
    openedRef.current = true;
  }, [html, prefix]);

  return (
    <iframe
      ref={frameRef}
      className="h-full w-full border-0 bg-white"
      title={title || "预览"}
      sandbox="allow-scripts allow-forms allow-modals allow-same-origin"
    />
  );
}

// StreamingCodeView —— 流式生成期间的代码流(用于半截内容无法渲染的类型：mermaid/react)：
// 纯文本 <pre>（零高亮零解析，任意大小都不卡）+ rAF 自动滚动到底 + 尾部光标。
// 生成完成后由调用方切换到真正的渲染预览，一次性加载无闪烁。
function StreamingCodeView({ content }: { content: string }) {
  const boxRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = boxRef.current;
    if (!el) return;
    const raf = requestAnimationFrame(() => {
      el.scrollTop = el.scrollHeight;
    });
    return () => cancelAnimationFrame(raf);
  }, [content]);
  return (
    <div ref={boxRef} className="h-full w-full overflow-y-auto overflow-x-hidden bg-muted/30">
      <pre className="m-0 whitespace-pre-wrap break-all px-4 py-3 font-mono text-xs leading-relaxed text-foreground/75">
        {content}
        <span className="ml-0.5 inline-block h-3.5 w-1.5 animate-pulse rounded-[1px] bg-primary/60 align-middle" />
      </pre>
    </div>
  );
}

// SourceView 源码视图：语法高亮 + 长行自动换行(不再横向溢出)。
function SourceView({ content, language }: { content: string; language?: string }) {
  const lang = normalizeSourceLanguage(language);
  return (
    <div className="h-full w-full overflow-y-auto overflow-x-hidden bg-muted/30">
      <SyntaxHighlighter
        language={lang}
        style={atomOneLight}
        wrapLongLines
        customStyle={{
          margin: 0,
          padding: "1rem",
          background: "transparent",
          fontSize: "12px",
          lineHeight: 1.7,
          wordBreak: "break-all",
        }}
      >
        {content}
      </SyntaxHighlighter>
    </div>
  );
}

function MermaidView({ content }: { content: string }) {
  const [svg, setSvg] = useState<string>("");
  const [error, setError] = useState<string | null>(null);
  const idRef = useRef(`artifact-mermaid-${Math.floor(Math.random() * 1e9)}`);

  useEffect(() => {
    let cancelled = false;
    ensureMermaid();
    mermaid
      .render(idRef.current, content)
      .then(({ svg }) => {
        if (!cancelled) {
          setSvg(svg);
          setError(null);
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "图表渲染失败");
      });
    return () => {
      cancelled = true;
    };
  }, [content]);

  if (error) {
    return <div className="p-4 text-sm text-destructive">图表渲染失败：{error}</div>;
  }
  return (
    <div
      className="flex h-full w-full items-center justify-center overflow-auto p-4"
      // mermaid 输出的 svg，由其自身在 strict 模式下生成
      dangerouslySetInnerHTML={{ __html: svg }}
    />
  );
}

function ReactRunnerView({ content }: { content: string }) {
  const scope = useMemo(
    () => ({ React, import: { react: React } }),
    []
  );
  return (
    <div className="h-full w-full overflow-auto p-4">
      <RenderErrorBoundary
        fallback={(msg) => (
          <div className="text-sm text-destructive">组件渲染出错：{msg}</div>
        )}
      >
        <Runner code={content} scope={scope} />
      </RenderErrorBoundary>
    </div>
  );
}

// ArtifactRenderer 按 contentType 分发渲染。预览失败/不支持时退回源码视图。
export function ArtifactRenderer({ artifact, viewMode }: ArtifactRendererProps) {
  const content = artifact.content || "";
  const { contentType } = useMemo(
    () =>
      artifact.contentType
        ? { contentType: artifact.contentType }
        : resolveArtifactRender(artifact.type, artifact.language),
    [artifact.contentType, artifact.type, artifact.language]
  );

  if (viewMode === "code") {
    // a2ui/json 造物的源码是压成一行的 JSON：先美化再展示
    let source = content;
    let sourceLang = artifact.language;
    if (contentType === "a2ui" || contentType === "json") {
      try {
        source = JSON.stringify(JSON.parse(content), null, 2);
      } catch {
        /* 原样展示 */
      }
      sourceLang = "json";
    }
    return <SourceView content={source} language={sourceLang} />;
  }

  switch (contentType) {
    case "custom": {
      // 业务插件注册的自定义造物：组件自己按内容(通常是指针 JSON)去拉业务数据渲染。
      // 注册表查不到(如注册模块尚未加载)时退回源码视图，不白屏。
      const def = getArtifactRenderer(artifact.type);
      if (!def) return <SourceView content={content} language="json" />;
      const CustomView = def.Component;
      return (
        <RenderErrorBoundary
          fallback={(msg) => (
            <div className="p-4 text-sm text-destructive">内容渲染出错：{msg}</div>
          )}
        >
          <CustomView
            content={content}
            title={artifact.title}
            artifactId={artifact.artifactId || artifact.id}
            streaming={artifact.streaming}
          />
        </RenderErrorBoundary>
      );
    }
    case "html":
      // 流式期间：增量 document.write 渐进渲染(浏览器原生行为，页面平滑长出来，不闪不卡)；
      // 完成后切回严格沙箱的双缓冲 iframe。
      if (artifact.streaming)
        return <StreamingHtmlFrame html={content} title={artifact.title || "预览"} />;
      return <LiveHtmlFrame html={content} title={artifact.title || "预览"} />;
    case "svg":
      if (artifact.streaming)
        return (
          <StreamingHtmlFrame html={content} prefix={svgStreamPrefix} title={artifact.title || "SVG"} />
        );
      return <LiveHtmlFrame html={content} wrap={svgWrap} title={artifact.title || "SVG"} />;
    case "mermaid":
      // 生成中显示代码流：半截 mermaid 会渲染报错；语法高亮每帧全量重算大文件也卡
      if (artifact.streaming) return <StreamingCodeView content={content} />;
      return <MermaidView content={content} />;
    case "react":
      // 生成中显示代码流：半截 JSX 编译会报错
      if (artifact.streaming) return <StreamingCodeView content={content} />;
      return <ReactRunnerView content={content} />;
    case "markdown":
      // Markdown 造物按「文档」排版(类 Claude)：居中阅读列 + prose 层级(衬线标题/列表/表格)
      return (
        <div className="h-full overflow-y-auto overflow-x-hidden bg-background">
          <div className="prose prose-sm dark:prose-invert mx-auto max-w-[72ch] px-8 py-10 prose-headings:font-serif prose-h1:text-2xl prose-h2:text-xl prose-h3:text-lg prose-p:leading-7 prose-li:my-1">
            <ReactMarkdown remarkPlugins={[remarkGfm]}>{content}</ReactMarkdown>
          </div>
        </div>
      );
    case "a2ui": {
      // 生成式 UI 造物：UI-JSON 组件树用 ChatUIView 渲染(与消息流 A2UI 同一渲染器)。
      // 流式生成中 content 是半截 JSON：容错修复解析后渐进渲染(卡片边生成边长出来)；
      // 修复失败(刚开头几个字符)显示生成中占位。横向 overflow-hidden：宽表格走组件内部横滚。
      let uiData: unknown = content;
      if (artifact.streaming) {
        uiData = repairPartialJson(content);
        if (uiData == null) {
          return (
            <div className="flex h-full w-full items-center justify-center text-sm text-muted-foreground">
              卡片生成中…
            </div>
          );
        }
      }
      return (
        <div className="h-full w-full overflow-y-auto overflow-x-hidden p-4">
          <ChatUIView ui={uiData} className="min-w-0 max-w-none" />
        </div>
      );
    }
    case "json": {
      let pretty = content;
      try {
        pretty = JSON.stringify(JSON.parse(content), null, 2);
      } catch {
        /* 原样展示 */
      }
      return <SourceView content={pretty} language="json" />;
    }
    case "txt":
    case "code":
    default:
      return <SourceView content={content} language={artifact.language} />;
  }
}
