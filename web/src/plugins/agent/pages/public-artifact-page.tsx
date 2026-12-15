import { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Code2, Copy, Download, Eye } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "sonner";
import { BRAND } from "@/config/brand";
import { copyText } from "@/lib/clipboard";
import type { Artifact } from "../types/artifacts";
import { ArtifactRenderer } from "../components/artifact-renderer";
import { resolveArtifactRender } from "../utils/artifacts";
import { getPublicArtifact } from "../api/artifact";

function typeLabel(type?: string, language?: string): string {
  const t = (type || "").toLowerCase();
  if (t === "text/html") return "网页";
  if (t === "application/vnd.react") return "React";
  if (t === "application/vnd.mermaid") return "图表";
  if (t === "image/svg+xml") return "SVG";
  if (t === "text/markdown") return "文档";
  if (t === "application/vnd.code") return language || "代码";
  return language || "内容";
}

// PublicArtifactPage 免登录的 artifact 公开分享页（/agent/artifact-share?token=）。
export default function PublicArtifactPage() {
  const [params] = useSearchParams();
  const token = params.get("token") || "";
  const [viewMode, setViewMode] = useState<"preview" | "code">("preview");

  const {
    data: row,
    isPending,
    isError,
  } = useQuery({
    queryKey: ["publicArtifact", token],
    queryFn: () => getPublicArtifact(token),
    enabled: !!token,
    retry: false,
  });
  const loading = !!token && isPending;
  const error = !token
    ? "缺少分享令牌"
    : isError || (!isPending && !row)
      ? "分享不存在或已取消"
      : "";

  const artifact: Artifact | null = useMemo(() => {
    if (!row) return null;
    return {
      id: row.artifactID,
      artifactId: row.artifactID,
      version: row.version,
      title: row.title,
      type: row.type,
      language: row.language,
      content: row.content || "",
      lastUpdateTime: Date.now(),
    };
  }, [row]);

  // 浏览器标签标题用造物自己的标题（加载完成前先用占位）
  useEffect(() => {
    document.title = artifact?.title
      ? `${artifact.title} · ${BRAND.name}`
      : `分享的造物 · ${BRAND.fullName}`;
  }, [artifact?.title]);

  const isPreviewable = useMemo(() => {
    if (!artifact) return false;
    const ct = resolveArtifactRender(artifact.type, artifact.language).contentType;
    return ["html", "svg", "mermaid", "react", "markdown", "a2ui"].includes(ct);
  }, [artifact]);

  useEffect(() => {
    setViewMode(isPreviewable ? "preview" : "code");
  }, [isPreviewable]);

  const handleCopy = async () => {
    const ok = await copyText(artifact?.content || "");
    if (ok) toast.success("已复制内容");
    else toast.error("复制失败");
  };

  return (
    <div className="flex h-[100dvh] flex-col bg-background">
      <header className="flex items-center justify-between gap-2 border-b px-4 py-3">
        <div className="flex min-w-0 items-center gap-2">
          <img src={BRAND.logo} alt={BRAND.name} className="h-6 w-6 rounded" />
          <span className="truncate font-medium">
            {artifact?.title || "分享的造物"}
          </span>
          {artifact && (
            <Badge variant="secondary" className="shrink-0">
              {typeLabel(artifact.type, artifact.language)}
            </Badge>
          )}
        </div>
        {artifact && (
          <div className="flex shrink-0 items-center gap-1">
            {isPreviewable && (
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8"
                title={viewMode === "preview" ? "查看源码" : "查看预览"}
                onClick={() =>
                  setViewMode((m) => (m === "preview" ? "code" : "preview"))
                }
              >
                {viewMode === "preview" ? (
                  <Code2 className="h-4 w-4" />
                ) : (
                  <Eye className="h-4 w-4" />
                )}
              </Button>
            )}
            <Button variant="ghost" size="icon" className="h-8 w-8" title="复制" onClick={handleCopy}>
              <Copy className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              title="下载"
              onClick={() => {
                if (!artifact) return;
                const blob = new Blob([artifact.content || ""], {
                  type: "text/plain;charset=utf-8",
                });
                const url = URL.createObjectURL(blob);
                const a = document.createElement("a");
                a.href = url;
                a.download = `${(artifact.title || "artifact").replace(/[^\w一-龥.-]+/g, "_")}.txt`;
                document.body.appendChild(a);
                a.click();
                document.body.removeChild(a);
                URL.revokeObjectURL(url);
              }}
            >
              <Download className="h-4 w-4" />
            </Button>
          </div>
        )}
      </header>

      <main className="min-h-0 flex-1 overflow-hidden">
        {loading ? (
          // 骨架贴合 artifact 预览：顶部小工具条 + 大预览块
          <div className="flex h-full flex-col gap-3 p-4">
            <div className="flex items-center justify-between">
              <Skeleton className="h-5 w-32" />
              <div className="flex gap-2">
                <Skeleton className="h-8 w-8 rounded-md" />
                <Skeleton className="h-8 w-8 rounded-md" />
              </div>
            </div>
            <Skeleton className="min-h-0 w-full flex-1 rounded-xl" />
          </div>
        ) : error ? (
          <div className="flex h-full items-center justify-center text-sm text-muted-foreground">
            {error}
          </div>
        ) : artifact ? (
          <ArtifactRenderer artifact={artifact} viewMode={viewMode} />
        ) : null}
      </main>
    </div>
  );
}
