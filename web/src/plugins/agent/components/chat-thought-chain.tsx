import React, { useState, useEffect } from "react";
import { UIAgentMessage } from "./chat-message-list";
import {
  Brain,
  BookOpen,
  CheckCircle2,
  ChevronDown,
  Clapperboard,
  Loader2,
  Package,
  FileSearch,
  Wrench,
  Image,
  Music,
  AudioLines,
} from "lucide-react";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible";
import { cn } from "@/lib/utils";
import { Badge } from "@/components/ui/badge";

interface ChatThoughtChainProps {
  message: UIAgentMessage;
  startTime?: number;
}

interface ThoughtChainItem {
  key: string;
  title: string;
  description?: string;
  content: React.ReactNode;
  status: "pending" | "success" | string;
  icon?: React.ReactNode;
}

export type ToolType =
  | "knowledge_base"
  | "skill"
  | "mcp"
  | "image_generator"
  | "video_generator"
  | "music_generator"
  | "voice_generator"
  | "other";

export interface ToolVisualMeta {
  type: ToolType;
  title: string;
  description: string;
  skillName?: string;
}

const parseMaybeJSON = (value: any): any => {
  if (typeof value !== "string") return value;
  try {
    return JSON.parse(value);
  } catch {
    return value;
  }
};

const extractSkillName = (tool: any): string | undefined => {
  if (typeof tool?.skillName === "string" && tool.skillName.trim()) {
    return tool.skillName.trim();
  }

  const parsedArgs = parseMaybeJSON(tool?.arguments);
  const candidates = [
    parsedArgs?.name,
    parsedArgs?.skillName,
    parsedArgs?.arguments?.name,
    parsedArgs?.arguments?.skillName,
    parsedArgs?.input?.name,
    parsedArgs?.params?.name,
    parsedArgs?.args?.name,
  ];

  for (const candidate of candidates) {
    if (typeof candidate === "string" && candidate.trim()) {
      return candidate.trim();
    }
  }
  return undefined;
};

export const getToolVisualMeta = (tool: any): ToolVisualMeta => {
  const rawName = String(tool?.name || "").toLowerCase();
  const skillName = extractSkillName(tool);
  const displayName = typeof tool?.displayName === "string" ? tool.displayName : "";
  const toolType = typeof tool?.toolType === "string" ? tool.toolType : "";

  if (toolType === "skill" || rawName === "skill_executor" || rawName.startsWith("skill_")) {
    return {
      type: "skill",
      title: skillName ? `Skills · ${skillName}` : displayName || "Skills 工具",
      description: skillName ? `正在执行技能：${skillName}` : "正在执行技能流程",
      skillName,
    };
  }

  if (toolType === "knowledge_base" || rawName.includes("knowledge")) {
    return {
      type: "knowledge_base",
      title: displayName || "知识库工具",
      description: "检索业务知识",
    };
  }

  // 数字人：产出视频，复用视频卡渲染(放最前，避免被 image/video 的模糊匹配吞掉)。
  if (toolType === "digital_human_generator" || rawName === "digital_human_generator") {
    return {
      type: "video_generator",
      title: displayName || "数字人生成工具",
      description: "生成数字人口播视频",
    };
  }

  // 音乐生成
  if (toolType === "music_generator" || rawName === "music_generator") {
    return {
      type: "music_generator",
      title: displayName || "音乐生成工具",
      description: "生成音乐",
    };
  }

  // 配音生成(语音合成)
  if (toolType === "voice_generator" || rawName === "voice_generator") {
    return {
      type: "voice_generator",
      title: displayName || "配音生成工具",
      description: "合成配音",
    };
  }

  // 视频生成：精确判断名字(别只靠 includes('generate')，否则会被下面的图片分支吞掉)。
  if (toolType === "video_generator" || rawName === "video_generator" || rawName.includes("video")) {
    return {
      type: "video_generator",
      title: displayName || "视频生成工具",
      description: "生成视频素材",
    };
  }

  if (
    toolType === "image_generator" ||
    rawName === "image_generator" ||
    rawName.includes("image") ||
    rawName.includes("generate")
  ) {
    return {
      type: "image_generator",
      title: displayName || "图片生成工具",
      description: "生成图片素材",
    };
  }

  if (rawName === "web_search") {
    return {
      type: "other",
      title: "联网搜索",
      description: "全网检索最新信息",
    };
  }

  if (rawName === "web_fetch") {
    return {
      type: "other",
      title: "网页阅读",
      description: "读取网页正文",
    };
  }

  if (toolType === "mcp" || rawName.includes("mcp")) {
    return {
      type: "mcp",
      title: displayName || "MCP 工具",
      description: "调用外部资源工具",
    };
  }

  return {
    type: "other",
    title: displayName || tool?.name || "工具调用",
    description: "执行完成",
  };
};

// Format arguments for better display
const formatArguments = (args: any): string => {
  if (typeof args === "string") {
    try {
      // Handle strings that are already JSON but wrapped in quotes
      let stringToParse = String(args).trim();

      // Remove outer quotes if they exist
      if (stringToParse.startsWith('"') && stringToParse.endsWith('"')) {
        stringToParse = stringToParse.slice(1, -1);
      }

      // Try to parse the cleaned string
      const parsed = JSON.parse(stringToParse.replace(/\\"/g, '"'));
      return JSON.stringify(parsed, null, 2);
    } catch {
      return args;
    }
  }
  return JSON.stringify(args, null, 2);
}; // Format output content - parse arrays and join them

const formatOutput = (content: any): string => {
  if (typeof content === "string") {
    // First, try to detect if it's a JSON array string
    const trimmedContent = content.trim().replace(/^"|"$/g, "");
    if (trimmedContent.startsWith("[") && trimmedContent.endsWith("]")) {
      try {
        const parsed = JSON.parse(trimmedContent);
        if (Array.isArray(parsed)) {
          // Join array elements with double newlines for better readability
          return parsed.map((item) => String(item).trim()).join("\n\n");
        }
        return JSON.stringify(parsed, null, 2);
      } catch (error) {
        // If JSON parsing fails, try to extract content from array-like string
        const arrayMatch = trimmedContent.match(/^\[(.*)\]$/s);
        if (arrayMatch) {
          const innerContent = arrayMatch[1].trim(); // Remove quotes if the content is a single quoted string
          if (innerContent.startsWith('"') && innerContent.endsWith('"')) {
            return innerContent.slice(1, -1);
          }
          return innerContent;
        }
        return content;
      }
    } // Try to parse as regular JSON
    try {
      const parsed = JSON.parse(trimmedContent);
      if (Array.isArray(parsed)) {
        return parsed.map((item) => String(item).trim()).join("\n\n");
      }
      return JSON.stringify(parsed, null, 2);
    } catch {
      // If all JSON parsing fails, return as-is
      return content;
    }
  }
  if (Array.isArray(content)) {
    return content.map((item) => String(item).trim()).join("\n\n");
  }
  if (typeof content === "object" && content !== null) {
    return JSON.stringify(content, null, 2);
  }
  return String(content);
}; // Get status color classes
const getStatusColor = (status: string, key: string) => {
  return "text-muted-foreground border-border bg-muted";
};

// Get icon based on tool type and status
const getIcon = (status: string, key: string, toolName?: string, toolType?: ToolType) => {
  if (key === "thinking") {
    return <Brain className="w-4 h-4" />;
  }

  if (toolType === "skill") {
    return status === "pending" ? (
      <BookOpen className="w-4 h-4 animate-pulse" />
    ) : (
      <BookOpen className="w-4 h-4" />
    );
  }

  if (toolType === "mcp") {
    return status === "pending" ? (
      <Wrench className="w-4 h-4 animate-pulse" />
    ) : (
      <Wrench className="w-4 h-4" />
    );
  }

  if (toolType === "image_generator") {
    return status === "pending" ? (
      <Image className="w-4 h-4 animate-pulse" />
    ) : (
      <Image className="w-4 h-4" />
    );
  }

  if (toolType === "video_generator") {
    return status === "pending" ? (
      <Clapperboard className="w-4 h-4 animate-pulse" />
    ) : (
      <Clapperboard className="w-4 h-4" />
    );
  }

  if (toolType === "music_generator") {
    return status === "pending" ? (
      <Music className="w-4 h-4 animate-pulse" />
    ) : (
      <Music className="w-4 h-4" />
    );
  }

  if (toolType === "voice_generator") {
    return status === "pending" ? (
      <AudioLines className="w-4 h-4 animate-pulse" />
    ) : (
      <AudioLines className="w-4 h-4" />
    );
  }

  if (toolName?.includes("knowledge") || toolName?.includes("知识库")) {
    return status === "pending" ? (
      <FileSearch className="w-4 h-4 animate-pulse" />
    ) : (
      <FileSearch className="w-4 h-4" />
    );
  }

  if (status === "pending") {
    return <Loader2 className="w-4 h-4 animate-spin" />;
  }

  if (status === "success") {
    return <CheckCircle2 className="w-4 h-4" />;
  }

  return <Package className="w-4 h-4" />;
};

// Individual ThoughtChain item component
const ThoughtChainItem: React.FC<{
  item: ThoughtChainItem;
  isExpanded: boolean;
  onToggle: () => void;
}> = ({ item, isExpanded, onToggle }) => {
  const statusColors = getStatusColor(item.status, item.key);

  return (
    <Collapsible open={isExpanded}>
      <div
        className={cn(
          "rounded-lg border transition-all duration-200 overflow-hidden",
          statusColors,
          isExpanded && "shadow-sm"
        )}
      >
        <CollapsibleTrigger
          onClick={(e: React.MouseEvent) => {
            e.preventDefault();
            onToggle();
          }}
          className="w-full"
        >
          <div className="flex items-center gap-3 p-3 cursor-pointer hover:bg-black/5 dark:hover:bg-white/5 rounded-t-lg transition-colors">
            {/* Icon */}
            <div className="flex-shrink-0">{item.icon}</div>

            {/* Title and Description */}
            <div className="flex-1 text-left min-w-0">
              <div className="font-medium text-[13px] truncate">{item.title}</div>
              {item.description && (
                <div className="text-xs opacity-70 mt-0.5 truncate">
                  {item.description}
                </div>
              )}
            </div>

            {/* Status Badge for thinking */}
            {item.key === "thinking" && item.status === "pending" && (
              <Badge
                variant="secondary"
                className="text-xs animate-pulse flex-shrink-0"
              >
                处理中
              </Badge>
            )}

            {/* Expand Icon */}
            <ChevronDown
              className={cn(
                "w-4 h-4 transition-transform duration-200 flex-shrink-0 opacity-50",
                isExpanded && "rotate-180"
              )}
            />
          </div>
        </CollapsibleTrigger>

        <CollapsibleContent>
          {item.content && (
            <div className="px-3 pb-3">
              <div className="pt-2 border-t border-current/10">
                <div className="text-[13px] opacity-80 overflow-hidden">
                  {item.content}
                </div>
              </div>
            </div>
          )}
        </CollapsibleContent>
      </div>
    </Collapsible>
  );
};

export const ChatThoughtChain: React.FC<ChatThoughtChainProps> = ({
  message,
  startTime,
}) => {
  const [expandedKeys, setExpandedKeys] = useState<string[]>([]);
  const [items, setItems] = useState<ThoughtChainItem[]>([]);

  // Parse and format tool calls
  useEffect(() => {
    if (!message.extra) return;

    const newItems: ThoughtChainItem[] = [];

    // Handle current tool call
    if (message.extra.currentToolCall) {
      const tool = message.extra.currentToolCall;
      const meta = getToolVisualMeta(tool);

      newItems.push({
        key: `tool-call-${tool.id}`,
        title: meta.title,
        description: meta.description,
        content: tool.arguments && (
          <pre className="text-xs bg-black/5 dark:bg-white/5 p-2 rounded overflow-auto whitespace-pre-wrap break-words max-w-full">
            {formatArguments(tool.arguments)}
          </pre>
        ),
        status: "pending",
        icon: getIcon("pending", "", meta.title, meta.type),
      });
    }

    // Handle completed tool calls
    // 过滤 transfer_to_agent：交接机制由「↔ 已交接给 X」胶囊体现，不当普通工具展示。
    const tools = (message.extra.tools || []).filter(
      (tool: { name?: string }) => String(tool?.name || "") !== "transfer_to_agent"
    );

    tools.forEach((tool: any, index: number) => {
      const meta = getToolVisualMeta(tool);
      const isKnowledgeTool = meta.type === "knowledge_base";
      const description =
        isKnowledgeTool && tool.resultCount
          ? `检索到 ${tool.resultCount} 条结果`
          : meta.type === "skill"
            ? meta.skillName
              ? `技能执行完成：${meta.skillName}`
              : "技能执行完成"
            : "执行完成";

      // Add tool arguments if available
      if (tool.arguments) {
        newItems.push({
          key: `tool-${tool.id || index}-args`,
          title: `${meta.title} - 参数`,
          description: "查询参数",
          content: (
            <pre className="text-xs bg-black/5 dark:bg-white/5 p-2 rounded overflow-auto whitespace-pre-wrap break-words max-w-full">
              {formatArguments(tool.arguments)}
            </pre>
          ),
          status: "success",
          icon: getIcon("success", "", meta.title, meta.type),
        });
      }

      // Add tool results
      newItems.push({
        key: `tool-${tool.id || index}-result`,
        title: meta.title,
        description,
        content:
          tool.content || tool.output ? (
            <pre className="text-xs bg-black/5 dark:bg-white/5 p-2 rounded overflow-auto whitespace-pre-wrap break-words max-h-40 max-w-full">
              {formatOutput(tool.content || tool.output)}
            </pre>
          ) : null,
        status: "success",
        icon: getIcon("success", "", meta.title, meta.type),
      });
    });

    setItems(newItems);
  }, [message.extra]);

  // Toggle expanded state
  const toggleItemExpanded = (key: string) => {
    setExpandedKeys((prevKeys) =>
      prevKeys.includes(key)
        ? prevKeys.filter((k) => k !== key)
        : [...prevKeys, key]
    );
  };

  if (!items || items.length === 0) return null;

  return (
    <div className="space-y-2 mb-3">
      {items.map((item) => (
        <ThoughtChainItem
          key={item.key}
          item={item}
          isExpanded={expandedKeys.includes(item.key)}
          onToggle={() => toggleItemExpanded(item.key)}
        />
      ))}
    </div>
  );
};
