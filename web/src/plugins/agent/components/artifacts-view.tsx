import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search, FileCode2, Globe, FileText, GitBranch, Code, Loader2 } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { getMyArtifacts } from "../api/artifact";

const TYPE_FILTERS: { key: string; label: string; match: (t?: string) => boolean }[] = [
  { key: "all", label: "全部", match: () => true },
  { key: "html", label: "网页", match: (t) => t === "text/html" },
  { key: "react", label: "React", match: (t) => t === "application/vnd.react" },
  { key: "mermaid", label: "图表", match: (t) => t === "application/vnd.mermaid" },
  { key: "markdown", label: "文档", match: (t) => t === "text/markdown" },
  {
    key: "code",
    label: "代码",
    match: (t) => t === "application/vnd.code" || t === "image/svg+xml",
  },
];

function typeMeta(type?: string): { label: string; Icon: typeof FileCode2 } {
  const t = (type || "").toLowerCase();
  if (t === "text/html") return { label: "网页", Icon: Globe };
  if (t === "application/vnd.react") return { label: "React", Icon: Code };
  if (t === "application/vnd.mermaid") return { label: "图表", Icon: GitBranch };
  if (t === "image/svg+xml") return { label: "SVG", Icon: FileCode2 };
  if (t === "text/markdown") return { label: "文档", Icon: FileText };
  return { label: "代码", Icon: FileCode2 };
}

function relTime(iso?: string): string {
  if (!iso) return "";
  const d = new Date(iso).getTime();
  if (!d) return "";
  const diff = Date.now() - d;
  const m = Math.floor(diff / 60000);
  if (m < 1) return "刚刚";
  if (m < 60) return `${m} 分钟前`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} 小时前`;
  const day = Math.floor(h / 24);
  if (day < 30) return `${day} 天前`;
  return new Date(iso).toLocaleDateString();
}

interface ArtifactsViewProps {
  onOpenInChat?: (sessionId: string, artifactId: string) => void;
}

export function ArtifactsView({ onOpenInChat }: ArtifactsViewProps) {
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState("all");

  const { data, isLoading } = useQuery({
    queryKey: ["myArtifacts"],
    queryFn: getMyArtifacts,
  });

  const items = useMemo(() => {
    const list = data ?? [];
    const f = TYPE_FILTERS.find((x) => x.key === filter) ?? TYPE_FILTERS[0];
    const kw = search.trim().toLowerCase();
    return list
      .filter((it) => f.match(it.type))
      .filter(
        (it) =>
          !kw ||
          (it.title || "").toLowerCase().includes(kw) ||
          (it.snippet || "").toLowerCase().includes(kw) ||
          (it.sessionTitle || "").toLowerCase().includes(kw)
      );
  }, [data, filter, search]);

  return (
    <div className="flex h-full flex-col overflow-hidden bg-background">
      <div className="mx-auto w-full max-w-5xl flex-1 overflow-y-auto px-6 py-8">
        {/* 头部 */}
        <div className="mb-6 flex items-center justify-between">
          <h1 className="font-serif text-3xl font-medium tracking-tight">造物</h1>
        </div>

        {/* 搜索 */}
        <div className="relative mb-4">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="搜索造物…"
            className="pl-9"
          />
        </div>

        {/* 类型筛选 */}
        <div className="mb-6 flex flex-wrap items-center gap-2">
          {TYPE_FILTERS.map((f) => (
            <button
              key={f.key}
              type="button"
              onClick={() => setFilter(f.key)}
              className={cn(
                "rounded-full border px-3 py-1 text-xs transition-colors",
                filter === f.key
                  ? "border-foreground/20 bg-foreground/5 font-medium text-foreground"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {f.label}
            </button>
          ))}
        </div>

        {/* 网格 */}
        {isLoading ? (
          <div className="flex items-center justify-center py-20 text-muted-foreground">
            <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            加载中…
          </div>
        ) : items.length === 0 ? (
          <div className="py-20 text-center text-sm text-muted-foreground">
            {search || filter !== "all"
              ? "没有匹配的造物"
              : "还没有造物 —— 在对话里让 AI 创建网页 / 组件 / 图表，会自动收集到这里"}
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((it) => {
              const { label, Icon } = typeMeta(it.type);
              return (
                <button
                  key={it.artifactId}
                  type="button"
                  onClick={() => {
                    if (it.sessionId) onOpenInChat?.(it.sessionId, it.artifactId);
                  }}
                  className="group flex h-44 flex-col overflow-hidden rounded-xl border bg-card text-left transition hover:border-primary/40 hover:shadow-sm"
                >
                  {/* 预览(内容截断) */}
                  <div className="relative min-h-0 flex-1 overflow-hidden px-4 pt-3">
                    <div className="mb-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                      <Icon className="h-3.5 w-3.5" />
                      <span>{label}</span>
                    </div>
                    <div className="line-clamp-4 whitespace-pre-wrap break-words text-xs leading-relaxed text-foreground/70">
                      {it.snippet || "(无预览)"}
                    </div>
                    <div className="pointer-events-none absolute inset-x-0 bottom-0 h-8 bg-gradient-to-t from-card to-transparent" />
                  </div>
                  {/* 底部信息 */}
                  <div className="border-t px-4 py-2.5">
                    <div className="truncate text-sm font-medium">
                      {it.title || "未命名"}
                    </div>
                    <div className="mt-0.5 flex items-center gap-1.5 text-[11px] text-muted-foreground">
                      <span>编辑于 {relTime(it.updatedAt)}</span>
                      <span>·</span>
                      {it.published ? (
                        <span className="text-emerald-600">已分享</span>
                      ) : (
                        <span>私有</span>
                      )}
                      {it.sessionTitle && (
                        <Badge variant="outline" className="ml-auto max-w-[40%] truncate font-normal">
                          {it.sessionTitle}
                        </Badge>
                      )}
                    </div>
                  </div>
                </button>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
