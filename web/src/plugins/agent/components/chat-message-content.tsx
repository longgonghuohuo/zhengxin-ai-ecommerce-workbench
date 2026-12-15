import {
  Loader2,
  AlertCircle,
  Library,
  Check,
  ChevronRight,
  FileText,
  Clipboard,
  Download,
} from "lucide-react";
import {
  useState,
  useRef,
  useEffect,
  useCallback,
  createContext,
  useContext,
} from "react";
import ReactMarkdown from "react-markdown";
import rehypeHighlight from "rehype-highlight";
import rehypeKatex from "rehype-katex";
import rehypeRaw from "rehype-raw";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";
import { visit } from "unist-util-visit";
import { Artifact } from "../types/artifacts";
// Remove JsonData import as we no longer need it
import useArtifactStore from "../store/use-artifact-store";
import { cn } from "@/lib/utils";
import { copyText } from "@/lib/clipboard";
import { parseArtifacts } from "../utils/artifacts";

interface PreviewContextType {
  previewedBlockIds: Set<string>;
  registerPreviewedBlock: (blockId: string) => void;
}

const PreviewContext = createContext<PreviewContextType>({
  previewedBlockIds: new Set(),
  registerPreviewedBlock: () => {},
});

// Define a UI-specific message type extending AgentMessage
// Adjust based on actual AgentMessage definition and UI needs
interface UIAgentMessage {
  ID: number | string; // Allow string IDs for placeholders/temporary keys
  ChatSessionID: number; // Keep consistent naming in UI type, map from session_id
  UserID: number;
  AgentID: number;
  ParentMessageID: number | null;
  role: "user" | "assistant" | "system" | "tool" | "summary";
  content: string;
  multi_content?: {
    type: string;
    text?: string;
    image_url?: {
      url: string;
    };
    audio_url?: {
      url: string;
    };
    file_url?: {
      url: string;
    };
    [key: string]: any;
  }[];
  tokens: number | null;
  model_name: string | null;
  finish_reason: string | null;
  extra: any | null;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt?: string | null;
  // UI specific fields
  isUser: boolean; // Ensure this is always boolean
  timestamp: Date;
  isToolLoadingPlaceholder: boolean;
  toolInvocations?: { name: string }[]; // Add this to hold invoked tool names
  isSearchingDocument?: boolean; // Flag for active search UI
  searchedDocumentNames?: string[] | null; // Names of the completed searches
  isLoading?: boolean;
  isStreaming?: boolean;
}

// Define a type for the expected structure within tool message content/extra
// Allow name for the placeholder
interface ToolDocument {
  role?: "document"; // Role might not always be present in extra.tools
  content: string;
  name?: string; // Name from extra.tools
  extra?: Record<string, any>; // Allow flexible extra data
}

// 添加一个自定义的 remark 插件用于处理代码块
const remarkCodeArtifacts = (options: {
  artifacts: Artifact[];
  messageId: string;
}) => {
  let artifactCounter = 0;
  let codeBlockLineCounter = 0; // 用于追踪代码块的起始行

  return (tree: any) => {
    // 首先计算每个节点的起始行
    let currentLine = 1;

    // 递归遍历所有节点，计算行号
    const calculateLineNumbers = (node: any) => {
      if (node.position) {
        node.startLine = currentLine;
        const content = node.value || "";
        const lines = content.split("\n");
        currentLine += lines.length - 1;
        node.endLine = currentLine;
      }

      if (node.children) {
        node.children.forEach(calculateLineNumbers);
      }
    };

    calculateLineNumbers(tree);

    // 然后处理代码块
    visit(tree, "code", (node: any) => {
      // 获取当前代码块的起始行和结束行
      const startLine = node.startLine || codeBlockLineCounter + 1;
      codeBlockLineCounter =
        startLine + (node.value?.split("\n").length || 1) - 1;
      const endLine = node.endLine || codeBlockLineCounter;

      // 如果是代码块，处理它
      if (
        node.lang &&
        ["html", "markdown", "md", "json", "txt", "mermaid"].includes(node.lang)
      ) {
        // 为代码块添加 meta 数据，包含 artifactId 和 artifactNumber
        const artifactId = `${node.lang}-block-${options.messageId}-${startLine}`;
        const artifactNumber = artifactCounter + 1;

        // 在代码内容前添加特殊注释行，包含行号和 artifact 信息
        // 使用一个特殊的格式，确保在显示时可以被识别和提取
        const artifactInfoComment = `ARTIFACT_INFO:${artifactId}:${artifactNumber}:${startLine}:${endLine}\n`;
        node.value = artifactInfoComment + (node.value || "");

        // 设置 meta 数据用于后续处理
        node.meta = node.meta || "";
        node.meta += ` data-artifact-id="${artifactId}" data-artifact-number="${artifactNumber}" data-start-line="${startLine}" data-end-line="${endLine}"`;

        // 检查代码块内容是否与现有 artifact 匹配
        const originalContent = node.value.replace(artifactInfoComment, "");
        const existingArtifact = options.artifacts.find(
          (artifact) => artifact.content === originalContent
        );

        if (existingArtifact) {
          // 如果找到匹配的 artifact，使用它的 ID 和编号
          // 重新生成注释行
          const updatedArtifactInfoComment = `ARTIFACT_INFO:${existingArtifact.id}:${(existingArtifact.index || 0) + 1}:${existingArtifact.startLine || startLine}:${existingArtifact.endLine || endLine}\n`;
          node.value = updatedArtifactInfoComment + originalContent;

          node.meta = node.meta.replace(
            `data-artifact-id="${artifactId}"`,
            `data-artifact-id="${existingArtifact.id}"`
          );
          node.meta = node.meta.replace(
            `data-artifact-number="${artifactNumber}"`,
            `data-artifact-number="${(existingArtifact.index || 0) + 1}"`
          );
          node.meta = node.meta.replace(
            `data-start-line="${startLine}"`,
            `data-start-line="${existingArtifact.startLine}"`
          );
          node.meta = node.meta.replace(
            `data-end-line="${endLine}"`,
            `data-end-line="${existingArtifact.endLine}"`
          );
        } else {
          // 更新计数器
          artifactCounter++;
        }
      }
    });
  };
};

// Extended MessageContent component to handle artifact auto-preview
const MessageContent = ({
  message,
  sessionId,
  setArtifactsVisible,
  setCurrentArtifact,
}: {
  message: UIAgentMessage;
  sessionId: string;
  setArtifactsVisible: (visible: boolean) => void;
  setCurrentArtifact: (artifact: Artifact) => void;
}) => {
  const [copied, setCopied] = useState(false);

  // State for parsed content based on role
  const [parsedText, setParsedText] = useState<string | null>(null);
  const [localArtifacts, setLocalArtifacts] = useState<Artifact[]>([]);
  const [toolDocuments, setToolDocuments] = useState<ToolDocument[] | null>(
    null
  );
  const [parseError, setParseError] = useState<string | null>(null);
  const [qaQuestion, setQaQuestion] = useState<string | null>(null); // State for QA question
  const [qaAnswer, setQaAnswer] = useState<string | null>(null); // State for QA answer

  const isMessageOutputting = message.isStreaming;
  // New state for tracking auto-preview behavior
  const lastRenderedHtmlBlockIdRef = useRef<string | null>(null);
  const renderedContentHashesRef = useRef<Set<string>>(new Set());
  const previewedStartLinesRef = useRef<Set<number>>(new Set());
  // Add a ref for tracking previewed block IDs to avoid duplicate previews
  const previewedBlockIdsRef = useRef<Set<string>>(new Set());

  // Create preview context value with registration function
  const previewContextValue = {
    previewedBlockIds: previewedBlockIdsRef.current,
    registerPreviewedBlock: (blockId: string) => {
      previewedBlockIdsRef.current.add(blockId);
    },
  };

  // Reset tracking refs when message ID changes
  useEffect(() => {
    if (message.ID) {
      previewedBlockIdsRef.current = new Set();
      lastRenderedHtmlBlockIdRef.current = null;
      renderedContentHashesRef.current = new Set();
      previewedStartLinesRef.current = new Set();
    }
  }, [message.ID]);

  // Handle opening artifacts (used by artifact buttons and preview code blocks)
  const openArtifact = (artifactId: string) => {
    if (!sessionId) return;

    // Find the artifact with the given ID
    const foundArtifact = localArtifacts.find(
      (artifact) => artifact.id === artifactId
    );

    // Set the current artifact but don't automatically show it
    if (foundArtifact) {
      setCurrentArtifact(foundArtifact);
      // Now explicitly set artifacts visible to true to show the preview
      setArtifactsVisible(true);
    }
  };

  // Handle code copy (used by markdown renderer)
  const copyCode = async (code: string) => {
    if (await copyText(code)) {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  // Parse content based on message role when message changes
  useEffect(() => {
    // Reset state
    setParseError(null);
    setParsedText(null);
    setLocalArtifacts([]);
    setToolDocuments(null);
    setQaQuestion(null);
    setQaAnswer(null);

    // Reset auto-preview tracking
    lastRenderedHtmlBlockIdRef.current = null;
    renderedContentHashesRef.current = new Set();
    previewedStartLinesRef.current = new Set();

    const content = message.content || "";
    let isQaContent = false;
    let isImageGenerationResult = false;

    // 1. Check for QA type first
    if (message.extra?.type === "qa") {
      setQaQuestion(content);
      setQaAnswer(message.extra.answer || null);
      isQaContent = true;
    }

    // 2. Check if this is an image generation result (direct return from tool)
    if (!isQaContent && message.role === "assistant" && content) {
      try {
        const parsedContent = JSON.parse(content);

        if (parsedContent && parsedContent.success && (parsedContent.image_url || parsedContent.image_data)) {
          // This is an image generation result
          isImageGenerationResult = true;
          // Don't set parsedText, we'll handle this specially
        }
      } catch (e) {
        // Not JSON, continue with normal processing
      }
    }

    // 3. Check if tool documents exist in extra
    const tools = message.extra?.tools;
    if (!isQaContent && !isImageGenerationResult && tools && Array.isArray(tools) && tools.length > 0) {
      // Process tools, ensuring uniqueness based on tool ID
      let toolInvocations: { name: string }[] | undefined = undefined;
      const uniqueToolNames = new Map<string | number, string>();
      tools.forEach((tool: any) => {
        const toolId = tool?.id; // Get the ID
        const toolName = tool?.name; // Get the name

        // Only process if ID exists, name exists, and ID hasn't been seen
        if (
          toolId != null &&
          toolName &&
          typeof toolName === "string" &&
          !uniqueToolNames.has(toolId)
        ) {
          const cleanedName = toolName
            .split("\n")[0] // Take first line
            .replace(/^[#\s]+/, "") // Remove leading markdown/whitespace
            .trim(); // Trim whitespace

          if (cleanedName.length > 0) {
            uniqueToolNames.set(toolId, cleanedName);
          }
        }
      });

      // Convert map values (unique names) to the required format if any exist
      if (uniqueToolNames.size > 0) {
        toolInvocations = Array.from(uniqueToolNames.values()).map((name) => ({
          name,
        }));
      }
    }

    // 4. Parse main content, unless QA, image generation result, raw tool JSON, or actively searching
    if (
      !isQaContent &&
      !isImageGenerationResult &&
      !message.isSearchingDocument &&
      (content || message.multi_content?.length)
    ) {
      try {
        // Handle multi_content format if available
        if (message.multi_content && message.multi_content.length > 0) {
          // Extract text content from multi_content
          const textContent = message.multi_content
            .filter((item) => item.type === "text" && item.text)
            .map((item) => item.text)
            .join("\n");

          // Use the combined text content for artifact parsing
          // but also keep the original multi_content for rendering later
          const contentStr = textContent || content;

          if (contentStr) {
            // 只从parseArtifacts获取artifacts，但直接使用原始内容作为text
            const { artifacts } = parseArtifacts(contentStr, () => {});
            setParsedText(contentStr); // 直接使用原始内容
            setLocalArtifacts(artifacts);
          } else {
            setParsedText("");
            setLocalArtifacts([]);
          }
        } else {
          // Ensure content is a string before parsing artifacts
          const contentStr =
            typeof content === "string"
              ? content
              : content && typeof content === "object" && content !== null
                ? JSON.stringify(content)
                : String(content);

          // 只从parseArtifacts获取artifacts，但直接使用原始内容作为text
          const { artifacts } = parseArtifacts(contentStr, () => {});
          setParsedText(contentStr); // 直接使用原始内容
          setLocalArtifacts(artifacts);
        }
      } catch (err) {
        console.error("Error parsing artifacts:", err);
        // Fallback to treating content as plain text
        setParsedText(
          typeof content === "string"
            ? content
            : JSON.stringify(content, null, 2)
        );
        setLocalArtifacts([]);
      }
    } else if (
      !isQaContent &&
      !isImageGenerationResult &&
      !message.isSearchingDocument &&
      !content &&
      message.role === "assistant" &&
      (message.toolInvocations || message.searchedDocumentNames)
    ) {
      // Handle case where assistant has only tool invocations/search complete and no text content yet/ever
      setParsedText(""); // Set to empty string
    }
  }, [
    message.role,
    message.content,
    message.multi_content,
    message.extra,
    message.toolInvocations,
    message.isToolLoadingPlaceholder,
    message.isSearchingDocument,
    message.searchedDocumentNames,
  ]);

  // Handle "Searching..." state separately
  if (message.isSearchingDocument) {
    return (
      <div className="flex items-center gap-2 text-sm text-muted-foreground italic">
        <Loader2 className="w-4 h-4 animate-spin" />
        <span>{message.content || "正在搜索..."}</span>{" "}
        {/* Shows "正在搜索 [Doc Name]..." */}
      </div>
    );
  }

  // Handle errors
  if (parseError) {
    return (
      <div className="text-destructive text-sm flex items-center gap-2">
        <AlertCircle className="w-4 h-4" />
        <span>{parseError}</span>
      </div>
    );
  }

  // Render QA content
  if (qaQuestion) {
    return (
      <div className="space-y-2 mt-1">
        <p className="font-medium">{qaQuestion}</p>
        {qaAnswer && (
          <div className="border-l-2 border-border pl-3 text-muted-foreground">
            {/* Can use ReactMarkdown here if answers can contain markdown */}
            <ReactMarkdown
              remarkPlugins={[remarkGfm]}
              rehypePlugins={[rehypeRaw]} // Basic rendering for answer
              components={{
                p: ({ children }: { children?: React.ReactNode }) => (
                  <p className="mb-1 last:mb-0 text-sm">{children}</p>
                ),
              }}
            >
              {qaAnswer}
            </ReactMarkdown>
            {/* Or just render as plain text: <p className="text-sm">{qaAnswer}</p> */}
          </div>
        )}
        {!qaAnswer && (
          <p className="text-sm text-muted-foreground italic">
            (No answer provided)
          </p>
        )}
      </div>
    );
  }

  // Render image generation result (direct return from tool)
  // 新流程下生图结果已由 ThoughtTimeline 的 image_generator 工具步图卡内联展示；
  // 若本条消息已带生图工具步，则跳过这段旧内联渲染，避免与工具步图卡双重渲染。
  // steps 在流式时挂 extra.steps，历史回看时后端也放 extra；本地 message 类型无顶层 steps 字段。
  const imageStepSteps = (message.extra?.steps ??
    message.extra?.tools) as Array<{ type?: string; name?: string }> | undefined;
  const hasImageToolStep = Array.isArray(imageStepSteps)
    ? imageStepSteps.some(
        (s) =>
          (s?.type === "tool" || s?.type === undefined) &&
          /image|generate/i.test(String(s?.name || ""))
      )
    : false;

  if (
    !hasImageToolStep &&
    (message.role === "assistant" || message.role === "tool") &&
    message.content
  ) {
    try {
      const parsedContent = JSON.parse(message.content);

      if (parsedContent && parsedContent.success && (parsedContent.image_url || parsedContent.image_data)) {

        // 确定图像URL：优先使用新的image_url，然后是旧的data_url，最后构建base64 URL
        let imageUrl = '';
        if (parsedContent.image_url) {
          imageUrl = parsedContent.image_url;
        } else if (parsedContent.data_url) {
          imageUrl = parsedContent.data_url;
        } else if (parsedContent.image_data) {
          imageUrl = `data:image/${parsedContent.format || 'png'};base64,${parsedContent.image_data}`;
        }


        // 生成下载文件名，使用提示词的前30个字符
        const generateFileName = (prompt: string) => {
          if (!prompt) return `generated-image-${Date.now()}.png`;

          // 清理提示词，移除特殊字符，保留中英文、数字、空格
          const cleanPrompt = prompt
            .replace(/[^\u4e00-\u9fa5a-zA-Z0-9\s]/g, '') // 只保留中文、英文、数字、空格
            .replace(/\s+/g, '-') // 空格替换为连字符
            .substring(0, 30) // 限制长度
            .trim();

          return cleanPrompt ? `${cleanPrompt}-${Date.now()}.png` : `generated-image-${Date.now()}.png`;
        };

        // 下载图片函数
        const downloadImage = async () => {
          try {
            const fileName = generateFileName(parsedContent.prompt);

            if (imageUrl.startsWith('data:')) {
              // Base64图片直接下载
              const link = document.createElement('a');
              link.href = imageUrl;
              link.download = fileName;
              document.body.appendChild(link);
              link.click();
              document.body.removeChild(link);
            } else {
              // 网络图片需要先获取blob
              const response = await fetch(imageUrl);
              const blob = await response.blob();
              const url = window.URL.createObjectURL(blob);

              const link = document.createElement('a');
              link.href = url;
              link.download = fileName;
              document.body.appendChild(link);
              link.click();
              document.body.removeChild(link);

              // 清理临时URL
              window.URL.revokeObjectURL(url);
            }
          } catch (error) {
            console.error('下载失败:', error);
            // 降级到简单下载
            const link = document.createElement('a');
            link.href = imageUrl;
            link.download = generateFileName(parsedContent.prompt);
            link.target = '_blank';
            document.body.appendChild(link);
            link.click();
            document.body.removeChild(link);
          }
        };

        return (
          <div className="mb-4">
            <div className="border border-border rounded-lg p-4 bg-muted/20">
              <div className="flex items-center gap-2 mb-3">
                <div className="w-2 h-2 bg-green-500 rounded-full"></div>
                <span className="text-sm font-medium text-foreground">图像生成完成</span>
              </div>

              {/* 生成的图像 */}
              <div className="mb-3">
                <img
                  src={imageUrl}
                  alt={parsedContent.prompt || "生成的图像"}
                  className="rounded-md max-w-full h-auto border border-border shadow-sm cursor-pointer hover:opacity-90 transition-opacity"
                  style={{ maxHeight: "400px" }}
                  onClick={() => window.open(imageUrl, '_blank')}
                  onError={(e) => {
                    console.error("图像加载失败:", imageUrl);
                    // 如果图片加载失败，显示错误信息
                    e.currentTarget.style.display = 'none';
                    const errorDiv = document.createElement('div');
                    errorDiv.className = 'text-destructive text-sm p-2 border border-destructive/20 rounded';
                    errorDiv.textContent = '图像加载失败，请稍后重试';
                    e.currentTarget.parentNode?.appendChild(errorDiv);
                  }}
                />
              </div>

              {/* 图像信息 */}
              <div className="space-y-2 text-sm text-muted-foreground">
                {parsedContent.prompt && (
                  <div>
                    <span className="font-medium">提示词:</span> {parsedContent.prompt}
                  </div>
                )}
                {parsedContent.revised_prompt && (
                  <div>
                    <span className="font-medium">优化提示词:</span> {parsedContent.revised_prompt}
                  </div>
                )}
                <div className="flex gap-4">
                  {parsedContent.size && (
                    <span><span className="font-medium">尺寸:</span> {parsedContent.size}</span>
                  )}
                  {parsedContent.quality && (
                    <span><span className="font-medium">质量:</span> {parsedContent.quality}</span>
                  )}
                  {parsedContent.usage_info?.model && (
                    <span><span className="font-medium">模型:</span> {parsedContent.usage_info.model}</span>
                  )}
                </div>
                {parsedContent.created_at && (
                  <div>
                    <span className="font-medium">生成时间:</span> {new Date(parsedContent.created_at).toLocaleString('zh-CN')}
                  </div>
                )}
              </div>

              {/* 操作按钮 */}
              <div className="mt-3 flex gap-2">
                <button
                  onClick={downloadImage}
                  className="px-3 py-1.5 text-xs bg-primary text-primary-foreground rounded-md hover:bg-primary/90 transition-colors"
                >
                  下载图像
                </button>
                <button
                  onClick={async () => {
                    if (await copyText(imageUrl)) {
                      setCopied(true);
                      setTimeout(() => setCopied(false), 2000);
                    }
                  }}
                  className="px-3 py-1.5 text-xs bg-secondary text-secondary-foreground rounded-md hover:bg-secondary/90 transition-colors"
                >
                  {copied ? "已复制" : "复制链接"}
                </button>
                <button
                  onClick={() => window.open(imageUrl, '_blank')}
                  className="px-3 py-1.5 text-xs bg-accent text-accent-foreground rounded-md hover:bg-accent/90 transition-colors"
                >
                  新窗口打开
                </button>
              </div>
            </div>
          </div>
        );
      }
    } catch (e) {
      // Not a valid image generation result, continue with normal rendering
    }
  }

  // Render Tool Documents if available (sourced from extra.tools)
  // Render regular messages
  return (
    <PreviewContext.Provider value={previewContextValue}>
      {/* Render main text content (parsedText will be null/empty if content was raw JSON) */}
      {parsedText !== null && parsedText.trim() !== "" && (
        <div
          className={cn("break-words", {
            "mt-2":
              (message.searchedDocumentNames &&
                message.searchedDocumentNames.length > 0) ||
              message.toolInvocations?.length,
          })}
        >
          {/* ReactMarkdown component with its props */}
          <ReactMarkdown
            remarkPlugins={[
              remarkGfm,
              remarkMath,
              // 添加自定义 remark 插件，传递本地 artifacts 列表
              [
                remarkCodeArtifacts,
                { messageId: message.ID, artifacts: localArtifacts },
              ],
            ]}
            rehypePlugins={[
              rehypeRaw,
              [rehypeKatex, { output: "mathml" }],
              [rehypeHighlight, { detect: true, ignoreMissing: true }],
            ]}
            components={{
              p: ({ children }) => (
                // 注意别写裸 prose-invert(反白样式)：typography 插件生效后浅色底会整段发虚
                <p className="max-w-none mb-2 last:mb-0 leading-7">
                  {children}
                </p>
              ),
              h1: ({ children }) => (
                <h1 className="text-2xl font-bold mt-4 mb-2">{children}</h1>
              ),
              h2: ({ children }) => (
                <h2 className="text-xl font-bold mt-3 mb-2">{children}</h2>
              ),
              h3: ({ children }) => (
                <h3 className="text-lg font-bold mt-2 mb-1">{children}</h3>
              ),
              ol: ({ children }) => (
                <ol className="list-decimal pl-6 my-2">{children}</ol>
              ),
              ul: ({ children }) => (
                <ul className="list-disc pl-6 my-2">{children}</ul>
              ),
              li: ({ children }) => <li className="mb-1">{children}</li>,
              blockquote: ({ children }) => (
                <blockquote className="border-l-4 border-border-heavy pl-4 my-2 italic">
                  {children}
                </blockquote>
              ),
              a: ({ href, children }) => {
                // 交付文件下载链接(七牛 ?attname= 或沙箱产物)：渲染成带下载图标的胶囊，标识更清晰
                const isDownload =
                  !!href && (/[?&]attname=/.test(href) || /\/agent-sandbox\//.test(href))
                if (isDownload) {
                  return (
                    <a
                      href={href}
                      target="_blank"
                      rel="noopener noreferrer"
                      download
                      className="mx-0.5 inline-flex items-center gap-1 rounded-md bg-primary/10 px-2 py-0.5 align-middle text-sm font-medium text-primary no-underline hover:bg-primary/20"
                    >
                      <Download className="h-3.5 w-3.5" />
                      {children}
                    </a>
                  )
                }
                return (
                  <a
                    href={href}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-chart-2 hover:underline break-all"
                  >
                    {children}
                  </a>
                )
              },
              table: ({ children }) => (
                <div className="overflow-x-auto my-3">
                  <table className="min-w-full divide-y divide-border">
                    {children}
                  </table>
                </div>
              ),
              thead: ({ children }) => (
                <thead className="bg-secondary">{children}</thead>
              ),
              tbody: ({ children }) => (
                <tbody className="divide-y divide-border">{children}</tbody>
              ),
              tr: ({ children }) => (
                <tr className="hover:bg-accent/50">{children}</tr>
              ),
              th: ({ children }) => (
                <th className="px-4 py-2 text-left font-medium text-muted-foreground">
                  {children}
                </th>
              ),
              td: ({ children }) => <td className="px-4 py-2">{children}</td>,
              // CodeBlock 自带 <pre>，这里把 markdown 默认的 <pre> 透传掉，避免 pre 套 pre 的非法嵌套
              pre: ({ children }) => <>{children}</>,
              code: ({ node, inline, className, children, ...props }: any) => {
                // Extract language from className
                const match = /language-(\w+)/.exec(className || "");
                const detectedLanguage = match ? match[1] : undefined;

                // 从meta数据中提取artifactId和artifactNumber
                let artifactId, artifactNumber, startLine, endLine;

                startLine = node.position?.start?.line;
                endLine = node.position?.end?.line;

                // 区分行内代码与围栏代码块。
                // react-markdown v9 不再下发 inline，只靠 className 判断会把「没写语言的 ``` 代码块」
                // 误判成行内代码 —— 于是那类代码块既没有复制按钮也没有块级样式。
                // 这里回源到原文首行是否为 ``` / ~~~ 围栏来判定。
                const fenceLine =
                  typeof startLine === "number"
                    ? ((parsedText ?? "").split("\n")[startLine - 1] ?? "")
                    : "";
                const isFenced =
                  !!detectedLanguage || /^\s*(```|~~~)/.test(fenceLine);

                if (inline || !isFenced) {
                  return (
                    <code
                      className="px-1 py-0.5 rounded bg-muted text-sm font-mono"
                      {...props}
                    >
                      {children}
                    </code>
                  );
                }

                if (node.meta) {
                  const idMatch = /data-artifact-id="([^"]+)"/.exec(node.meta);
                  if (idMatch && idMatch[1]) {
                    artifactId = idMatch[1];
                  }

                  const numMatch = /data-artifact-number="([^"]+)"/.exec(
                    node.meta
                  );
                  if (numMatch && numMatch[1]) {
                    artifactNumber = parseInt(numMatch[1], 10);
                  }

                  // 提取起始行和结束行
                  const startLineMatch = /data-start-line="([^"]+)"/.exec(
                    node.meta
                  );
                  if (startLineMatch && startLineMatch[1]) {
                    startLine = parseInt(startLineMatch[1], 10);
                  }

                  const endLineMatch = /data-end-line="([^"]+)"/.exec(
                    node.meta
                  );
                  if (endLineMatch && endLineMatch[1]) {
                    endLine = parseInt(endLineMatch[1], 10);
                  }
                }

                // Simple extraction from children (for most cases)
                let codeContent = "";
                try {
                  if (typeof children === "string") {
                    codeContent = children;
                  } else if (Array.isArray(children)) {
                    codeContent = children
                      .map((child) => (typeof child === "string" ? child : ""))
                      .join("");
                  } else if (node && node.children) {
                    // More robust extraction of code content that preserves HTML formatting
                    // This uses the raw value from the AST node rather than just text content
                    if (node.value) {
                      codeContent = node.value;
                    } else if (node.children) {
                      // Recursively extract content from the AST
                      const extractContent = (nodes: any[]): string => {
                        return nodes
                          .map((child) => {
                            if (child.type === "text") {
                              return child.value;
                            } else if (child.value) {
                              return child.value;
                            } else if (child.children) {
                              return extractContent(child.children);
                            }
                            return "";
                          })
                          .join("");
                      };

                      codeContent = extractContent(node.children);
                    } else {
                      // Fallback to the original method
                      codeContent = node.children
                        .map((child: any) =>
                          child.type === "text" ? child.value : ""
                        )
                        .join("");
                    }
                  }
                } catch (err) {
                  console.error("Error extracting code content:", err);
                }

                codeContent = parsedText
                  .split("\n")
                  .slice(startLine, endLine - 1)
                  .join("\n")
                  .trim();

                // 检查代码内容中是否有 ARTIFACT_INFO 特殊注释
                const artifactInfoRegex =
                  /^ARTIFACT_INFO:([^:]+):(\d+):(\d+):(\d+)\n/;
                const artifactInfoMatch = artifactInfoRegex.exec(codeContent);

                // 如果找到了特殊注释，提取信息并移除注释行
                if (artifactInfoMatch) {
                  artifactId = artifactInfoMatch[1];
                  artifactNumber = parseInt(artifactInfoMatch[2], 10);
                }

                // Clean up the code content
                const code = codeContent.replace(/\n$/, "");

                // Check if this code block is previewable
                const isPreviewable =
                  detectedLanguage &&
                  ["html", "markdown", "md", "json", "txt", "mermaid"].includes(
                    detectedLanguage
                  );
                const displayType =
                  detectedLanguage === "md" ? "markdown" : detectedLanguage;

                // 使用插件生成的artifactId或生成一个新的
                const blockId =
                  artifactId ||
                  (isPreviewable
                    ? `${displayType}-block-${message.ID}-${props.position?.start?.line}`
                    : undefined);

                // 使用插件提供的artifactNumber或找到匹配的artifact
                let actualArtifactNumber = artifactNumber;
                if (!actualArtifactNumber) {
                  // Find matching artifact from local artifacts to get its index/number
                  const matchingArtifact = localArtifacts.find(
                    (artifact) => artifact.content === code
                  );

                  // Get the artifact number (1-based index)
                  actualArtifactNumber = matchingArtifact
                    ? (matchingArtifact.index ?? 0) + 1
                    : localArtifacts.length + 1;
                }

                return (
                  <CodeBlock
                    code={code}
                    className={className}
                    props={props}
                    children={children}
                    blockId={blockId}
                    actualArtifactNumber={actualArtifactNumber}
                    detectedLanguage={detectedLanguage}
                    isPreviewable={!!isPreviewable}
                    displayType={displayType}
                    startLine={startLine}
                    endLine={endLine}
                    copyCode={copyCode}
                    sessionId={sessionId}
                    messageId={String(message.ID)}
                    setCurrentArtifact={setCurrentArtifact}
                    setArtifactsVisible={setArtifactsVisible}
                    localArtifacts={localArtifacts}
                    isMessageOutputting={isMessageOutputting || false}
                  />
                );
              },
            }}
          >
            {message.role === "user"
              ? displaySubjectMarkers(parsedText)
              : parsedText}
          </ReactMarkdown>
        </div>
      )}
    </PreviewContext.Provider>
  );
};

// displaySubjectMarkers 用户气泡展示还原：把内部 @主体 标记「[主体#id 名称]」显示为「@名称」。
// 标记是发给模型的工具契约(subject_ids 来源)，持久化保留原文，仅展示层还原，避免内部 ID 泄露到 UI。
function displaySubjectMarkers(s: string): string {
  return s.replace(/\[主体#\d+\s+([^\]]+)\]/g, "@$1");
}

// Create a dedicated component for code blocks
const CodeBlock = ({
  code,
  className,
  props,
  children,
  blockId,
  actualArtifactNumber,
  detectedLanguage,
  isPreviewable,
  displayType,
  startLine,
  endLine,
  copyCode,
  sessionId,
  messageId,
  setCurrentArtifact,
  setArtifactsVisible,
  localArtifacts,
  isMessageOutputting,
}: {
  code: string;
  className: string;
  props: any;
  children: React.ReactNode;
  blockId?: string;
  actualArtifactNumber: number;
  detectedLanguage?: string;
  isPreviewable: boolean;
  displayType?: string;
  startLine?: number;
  endLine?: number;
  copyCode: (code: string) => void;
  sessionId: string;
  messageId: string;
  setCurrentArtifact: (artifact: Artifact) => void;
  setArtifactsVisible: (visible: boolean) => void;
  localArtifacts: Artifact[];
  isMessageOutputting: boolean;
}) => {
  // 可预览的(html/mermaid…)默认收起，走右侧「查看」面板；普通代码块默认展开——收起等于看不见代码
  const [isCollapsed, setIsCollapsed] = useState(isPreviewable);
  const [copied, setCopied] = useState(false);
  const previewedRef = useRef(false);

  // Use the preview context to access shared previewed block IDs
  const { previewedBlockIds, registerPreviewedBlock } =
    useContext(PreviewContext);

  // Find or create artifact helper function to avoid code duplication
  const findOrCreateArtifact = useCallback(() => {
    if (isPreviewable && blockId && displayType && sessionId) {
      // Check if we already have an artifact created for this code
      // by the parseArtifacts function to avoid duplication
      const existingArtifact = localArtifacts.find((artifact) => {
        // First try to match by ID to avoid content duplication
        if (blockId && artifact.id === blockId) {
          return true;
        }

        // Then check if the content matches or starts with the same code
        return (
          artifact.content === code ||
          (artifact.content &&
            code &&
            artifact.content.startsWith(
              code.substring(0, Math.min(100, code.length))
            ))
        );
      });

      if (existingArtifact) {
        // Check if content needs to be updated
        if (existingArtifact.content !== code) {
          // Update the existing artifact with new content
          const updatedArtifact = {
            ...existingArtifact,
            content: code,
            lastUpdateTime: Date.now(),
            messageId,
          };

          // Update artifact in store
          setCurrentArtifact(updatedArtifact);
          return updatedArtifact;
        }

        // Use existing artifact
        return existingArtifact;
      }

      // Create new artifact only if we don't already have one
      const artifact: Artifact & {
        startLine?: number;
        endLine?: number;
      } = {
        id: blockId,
        title: `${displayType?.charAt(0).toUpperCase()}${displayType?.slice(1) || ""} 预览 #${actualArtifactNumber}`,
        type:
          detectedLanguage === "html"
            ? "text/html"
            : detectedLanguage === "markdown" || detectedLanguage === "md"
              ? "text/markdown"
              : detectedLanguage === "mermaid"
                ? "application/vnd.mermaid"
                : "code",
        content: code,
        language: detectedLanguage,
        lastUpdateTime: Date.now(),
        renderMethod: "iframe" as const,
        contentType: displayType as any,
        index: actualArtifactNumber - 1, // Store 0-based index
        startLine: startLine!,
        endLine: endLine!,
        messageId,
      };

      return artifact;
    }
    return null;
  }, [
    blockId,
    code,
    detectedLanguage,
    displayType,
    actualArtifactNumber,
    messageId,
    localArtifacts,
    sessionId,
    startLine,
    endLine,
  ]);

  // Handle previewing the code block
  const handlePreview = () => {
    const artifact = findOrCreateArtifact();
    if (artifact) {
      setCurrentArtifact(artifact);
      setArtifactsVisible(true); // Always make artifact visible when preview is clicked
    }
  };

  // Auto-preview effect for streaming
  useEffect(() => {
    // Only auto-preview if:
    // 1. We're in streaming mode
    // 2. This is a previewable block
    // 3. We haven't already previewed this block (prevents constant re-rendering)
    // 4. We have a valid blockId
    if (
      isMessageOutputting &&
      isPreviewable &&
      !previewedRef.current &&
      blockId
    ) {
      // Check if this block ID has already been previewed
      const alreadyPreviewed = blockId && previewedBlockIds.has(blockId);

      if (!alreadyPreviewed) {
        const artifact = findOrCreateArtifact();
        if (artifact) {
          // Mark as previewed to avoid re-processing
          previewedRef.current = true;

          // Register this block ID as previewed in the shared context
          if (blockId) {
            registerPreviewedBlock(blockId);
          }

          // Show the artifact
          setCurrentArtifact(artifact);
          setArtifactsVisible(true);
        }
      } else {
        // Already previewed in a previous render, mark locally too
        previewedRef.current = true;
      }
    }
  }, [
    isMessageOutputting,
    isPreviewable,
    blockId,
    code,
    findOrCreateArtifact,
    setCurrentArtifact,
    setArtifactsVisible,
    previewedBlockIds,
    registerPreviewedBlock,
  ]);

  // Copy code to clipboard
  const handleCopy = () => {
    copyCode(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="relative my-3 border border-border rounded-md overflow-hidden">
      <div className={cn("flex items-center justify-between px-4 py-1.5")}>
        <div className="flex items-center gap-2">
          {!isPreviewable && (
            <button
              onClick={() => setIsCollapsed(!isCollapsed)}
              className="text-muted-foreground hover:text-foreground"
              aria-label={isCollapsed ? "Expand code" : "Collapse code"}
            >
              <ChevronRight
                className={cn(
                  "h-4 w-4 transition-transform",
                  !isCollapsed && "rotate-90"
                )}
              />
            </button>
          )}
          <div className="text-xs text-muted-foreground font-mono flex items-center gap-2">
            {detectedLanguage ? (
              <>
                <span>{detectedLanguage}</span>
              </>
            ) : (
              <span>code</span>
            )}
          </div>
        </div>
        <div className="flex items-center gap-2">
          {isPreviewable && (
            <button
              onClick={handlePreview}
              className="text-muted-foreground hover:text-foreground flex items-center gap-1 text-xs px-2 py-1 rounded border border-border hover:bg-accent"
              aria-label="Preview code"
            >
              <span>查看</span>
              <FileText className="h-3.5 w-3.5" />
            </button>
          )}
          <button
            onClick={handleCopy}
            className="text-muted-foreground hover:text-foreground flex items-center gap-1 text-xs px-2 py-1 rounded border border-border hover:bg-accent"
            aria-label="复制代码"
            title="复制代码"
          >
            {copied ? (
              <>
                <Check size={14} />
                <span>已复制</span>
              </>
            ) : (
              <>
                <Clipboard size={14} />
                <span>复制</span>
              </>
            )}
          </button>
        </div>
      </div>
      <div className={cn(isCollapsed && "hidden")}>
        <pre
          className={cn(
            "p-4 overflow-x-auto border-t border-border",
            detectedLanguage && `language-${detectedLanguage}`
          )}
        >
          <code className={cn(className)} {...props}>
            {children}
          </code>
          {/* Hidden textarea with original content for artifact parsing */}
          <textarea
            className="hidden"
            data-artifact-id={blockId}
            data-artifact-number={actualArtifactNumber}
            data-artifact-language={detectedLanguage}
            data-start-line={startLine}
            data-end-line={endLine}
            readOnly
            value={code}
          />
        </pre>
      </div>
    </div>
  );
};

export default MessageContent;
