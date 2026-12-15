import type { AgentMessage } from "../types/message";

// SessionContentItem 一条会话内上传的内容(图片/音频/视频/文件)，从消息 multi_content 抽出。
export interface SessionContentItem {
  kind: "image" | "audio" | "video" | "file";
  url: string;
  name: string;
  messageID?: string;
}

// 嵌套 URL 对象大小写不统一：前端类型/发送端用 URL，但后端(eino schema)落库/回读是小写 url。两者都兜。
interface UrlObj {
  URL?: string;
  url?: string;
}

interface ContentPart {
  type?: string;
  name?: string;
  url?: string;
  URL?: string;
  image_url?: UrlObj;
  audio_url?: UrlObj;
  video_url?: UrlObj;
  file_url?: UrlObj;
  [key: string]: unknown;
}

function nestedUrl(o?: UrlObj): string {
  return o?.URL || o?.url || "";
}

function partUrl(p: ContentPart): string {
  return (
    nestedUrl(p.image_url) ||
    nestedUrl(p.audio_url) ||
    nestedUrl(p.video_url) ||
    nestedUrl(p.file_url) ||
    p.URL ||
    p.url ||
    ""
  );
}

// extractSessionContent 遍历会话消息，按出现顺序收集用户上传的内容(去重 URL)。
export function extractSessionContent(
  messages: AgentMessage[] | undefined | null
): SessionContentItem[] {
  const out: SessionContentItem[] = [];
  const seen = new Set<string>();
  if (!messages || !Array.isArray(messages)) return out;

  for (const m of messages) {
    const parts = m.multi_content;
    if (!parts || !Array.isArray(parts)) continue;
    for (const p of parts) {
      let kind: SessionContentItem["kind"] | null = null;
      if (p.type === "image_url") kind = "image";
      else if (p.type === "audio_url") kind = "audio";
      else if (p.type === "video_url") kind = "video";
      else if (p.type === "file_url") kind = "file";
      if (!kind) continue;

      const url = partUrl(p as unknown as ContentPart);
      if (!url || seen.has(url)) continue;
      seen.add(url);
      out.push({
        kind,
        url,
        name: p.name || url.split("/").pop()?.split("?")[0] || "文件",
        messageID: m.messageID,
      });
    }
  }
  return out;
}
