import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Code2,
  Copy,
  Eye,
  FileCode,
  Highlighter,
  Maximize2,
  MessageSquareText,
  Minimize2,
  PenLine,
  RefreshCw,
  Save,
  Trash2,
  X,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { cn } from "@/lib/utils";
import { copyText } from "@/lib/clipboard";
import useArtifactStore, { STREAMING_ARTIFACT_KEY } from "../store/use-artifact-store";
import useChatBridgeStore from "../store/use-chat-bridge-store";
import {
  getArtifact,
  getArtifactVersions,
  publishArtifact,
  unpublishArtifact,
  buildArtifactShareUrl,
  saveArtifactByUser,
  listAnnotations,
  createAnnotation,
  updateAnnotation,
  deleteAnnotation,
} from "../api/artifact";
import { ArtifactRenderer } from "./artifact-renderer";
import { artifactExt, resolveArtifactRender } from "../utils/artifacts";
import { getArtifactRenderer } from "../utils/artifact-renderer-registry";

// 可直接编辑的内容类型(文案/纯文本/代码)。html/react/svg/mermaid 等渲染型不进编辑器；
// 业务插件注册的自定义类型由注册表自己声明(指针型造物手改无意义，一律不可编辑)。
function isTextEditableType(type?: string): boolean {
  const t = (type || "").toLowerCase();
  const custom = getArtifactRenderer(t);
  if (custom) return custom.editable === true;
  return (
    t === "text/markdown" ||
    t === "application/vnd.code" ||
    t === "text/plain" ||
    t === "txt" ||
    t === ""
  );
}

// 扩展名统一走 utils/artifacts 的实现(原先此处是私有副本，加类型要改多处)。
const extForType = artifactExt;

/** 面板可选能力：由挂载方(工作台/画布)按需开启；不传 = 只读预览。
 *  editable    文本类 artifact 可直接编辑并保存为新版本(user_edit)
 *  annotatable 选中原文可加个人批注(留档) + 选段发起定点改写 */
export interface ArtifactPanelCapabilities {
  editable?: boolean;
  annotatable?: boolean;
}

// ArtifactPanel 右侧 artifact 面板：顶栏(视图切换 + 标题·类型 / 版本 + 复制▾(下载·分享) + 刷新 + 全屏 + 关闭)。
// 编辑/批注属可选能力，由调用方通过 capabilities 显式开启(默认只读)。
export function ArtifactPanel({
  capabilities,
}: {
  capabilities?: ArtifactPanelCapabilities;
} = {}) {
  const canUseEdit = !!capabilities?.editable;
  const canUseAnnotate = !!capabilities?.annotatable;
  const currentArtifactId = useArtifactStore((s) => s.currentArtifactId);
  const currentSessionId = useArtifactStore((s) => s.currentSessionId);
  const getCurrentSessionArtifacts = useArtifactStore(
    (s) => s.getCurrentSessionArtifacts
  );
  const setCurrentVersion = useArtifactStore((s) => s.setCurrentVersion);
  const setArtifactVersions = useArtifactStore((s) => s.setArtifactVersions);
  const setArtifactsVisible = useArtifactStore((s) => s.setArtifactsVisible);
  const setPanelView = useArtifactStore((s) => s.setPanelView);
  const artifactsBySession = useArtifactStore((s) => s.artifactsBySession);
  const upsertArtifactVersion = useArtifactStore((s) => s.upsertArtifactVersion);

  const [viewMode, setViewMode] = useState<"preview" | "code" | "edit">(
    "preview"
  );
  const [fullscreen, setFullscreen] = useState(false);
  const [reloadKey, setReloadKey] = useState(0);
  const [published, setPublished] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [draft, setDraft] = useState("");
  const [saving, setSaving] = useState(false);
  // 定点改写:选中一段 → 说明怎么改 → 拼一条引用该段的消息发给对话,agent 用 artifact update 只改这段。
  const [selText, setSelText] = useState("");
  const [instr, setInstr] = useState("");
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const requestSend = useChatBridgeStore((s) => s.requestSend);
  // 个人批注(仅可编辑画布展示)：选中一段 → 加批注留档；抽屉列出全部批注。
  const [annOpen, setAnnOpen] = useState(false);
  const queryClient = useQueryClient();

  const sessionArtifacts = getCurrentSessionArtifacts();
  const artifact = currentArtifactId ? sessionArtifacts[currentArtifactId] : null;
  void artifactsBySession;

  const versions = artifact?.versions ?? [];
  const currentVersion = artifact?.version ?? 1;
  const totalVersions = versions.length || 1;

  // 兜底：要展示的 artifact 不在 store 里(刷新后 hydrate 竞态/失败)→ 直接按 id 拉取补进 store，
  // 面板自愈显示，不再卡「暂无内容」。补进后 store 更新触发重渲染，本查询随即 disabled。
  const missingArtifact =
    !!currentArtifactId && currentArtifactId !== STREAMING_ARTIFACT_KEY && !artifact;
  const { data: fetchedArtifact } = useQuery({
    queryKey: ["artifactById", currentArtifactId],
    queryFn: () => getArtifact(currentArtifactId!),
    enabled: missingArtifact && !!currentSessionId,
    retry: false,
  });
  useEffect(() => {
    if (!fetchedArtifact || !currentSessionId) return;
    upsertArtifactVersion(currentSessionId, {
      artifactId: fetchedArtifact.artifactID,
      version: fetchedArtifact.version,
      content: fetchedArtifact.content,
      type: fetchedArtifact.type,
      title: fetchedArtifact.title,
      language: fetchedArtifact.language,
      command: fetchedArtifact.command,
      createdAt: fetchedArtifact.createdAt,
    });
  }, [fetchedArtifact, currentSessionId, upsertArtifactVersion]);

  // 个人批注：拉取 + 增删改(仅可编辑画布启用)。
  const annArtifactId = artifact?.artifactId;
  const { data: annotations = [] } = useQuery({
    queryKey: ["artifactAnnotations", annArtifactId],
    queryFn: () => listAnnotations(annArtifactId!),
    enabled: !!annArtifactId && canUseAnnotate,
    retry: false,
  });
  const invalidateAnn = () =>
    queryClient.invalidateQueries({
      queryKey: ["artifactAnnotations", annArtifactId],
    });
  const createAnnMut = useMutation({
    mutationFn: createAnnotation,
    onSuccess: () => {
      invalidateAnn();
      toast.success("已加批注");
    },
    onError: () => toast.error("加批注失败"),
  });
  const updateAnnMut = useMutation({
    mutationFn: updateAnnotation,
    onSuccess: invalidateAnn,
  });
  const deleteAnnMut = useMutation({
    mutationFn: deleteAnnotation,
    onSuccess: invalidateAnn,
  });
  const openAnnCount = annotations.filter((a) => a.status !== "resolved").length;

  const isPreviewable = useMemo(() => {
    if (!artifact) return false;
    const ct =
      artifact.contentType ||
      resolveArtifactRender(artifact.type, artifact.language).contentType;
    // custom = 业务插件注册的自定义造物：注册表里有渲染组件，当然可预览
    // （漏了它会让自定义造物一进面板就落到源码视图，用户看到的是一段裸 JSON）
    return ["html", "svg", "mermaid", "react", "markdown", "a2ui", "custom"].includes(
      ct
    );
  }, [artifact]);

  // 按需补全版本：本地版本数落后于当前版本号时才拉取（enabled 门控）
  const artifactId = artifact?.artifactId;
  const { data: versionRows } = useQuery({
    queryKey: ["artifactVersions", artifactId],
    queryFn: () => getArtifactVersions(artifactId!),
    enabled:
      !!artifactId && !!currentSessionId && (versions.length || 0) < currentVersion,
    retry: false,
  });
  useEffect(() => {
    if (!versionRows?.length || !artifactId || !currentSessionId) return;
    setArtifactVersions(
      currentSessionId,
      artifactId,
      versionRows.map((r) => ({
        version: r.version,
        content: r.content ?? "",
        command: r.command,
        createdAt: r.createdAt,
      }))
    );
  }, [versionRows, artifactId, currentSessionId, setArtifactVersions]);

  useEffect(() => {
    setViewMode(isPreviewable ? "preview" : "code");
  }, [isPreviewable, currentArtifactId]);

  // 切换 artifact：重置分享/全屏态
  useEffect(() => {
    setPublished(false);
    setShareUrl("");
    setFullscreen(false);
  }, [currentArtifactId]);

  // 可编辑：调用方开启 editable 能力 + 文本类内容 + 非流式占位。
  const canEdit =
    !!artifact &&
    canUseEdit &&
    !!artifact.artifactId &&
    artifact.id !== STREAMING_ARTIFACT_KEY &&
    isTextEditableType(artifact.type);

  // 进入编辑模式 / 切换 artifact / 切换版本时用当前内容播种草稿(不随内容流式每次变动重播)。
  useEffect(() => {
    if (viewMode === "edit") setDraft(artifact?.content ?? "");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [viewMode, currentArtifactId, currentVersion]);

  // 可批注：调用方开启 annotatable 能力 + 有真实 artifact(非流式占位)。
  const canAnnotate =
    !!artifact &&
    canUseAnnotate &&
    !!artifact.artifactId &&
    artifact.id !== STREAMING_ARTIFACT_KEY;

  // 不可编辑却停在 edit(如切到只读 artifact)→ 退回预览。
  useEffect(() => {
    if (viewMode === "edit" && !canEdit) setViewMode(isPreviewable ? "preview" : "code");
  }, [viewMode, canEdit, isPreviewable]);

  // 捕获内容区选区(preview 用 window 选区；edit 用 textarea 选区)。
  const captureSelection = () => {
    if (!canAnnotate) return;
    let s = "";
    if (viewMode === "edit") {
      const ta = textareaRef.current;
      if (ta) s = ta.value.substring(ta.selectionStart, ta.selectionEnd);
    } else {
      s = window.getSelection()?.toString() ?? "";
    }
    s = s.trim();
    if (s) setSelText(s);
  };

  // 发送定点改写指令给对话。
  const sendTargetedRewrite = () => {
    if (!selText.trim()) return;
    const msg =
      `请只修改右侧文案文档中的这一段，其余保持不变：\n` +
      `原文片段：「${selText}」\n` +
      `修改要求：${instr.trim() || "优化这段的表达"}\n` +
      `请调用 artifact 工具 command=update，old_str 精确匹配上面这段原文完成修改。`;
    requestSend(msg);
    setSelText("");
    setInstr("");
    toast.success("已发给对话改写");
  };

  // 给选中段落加一条个人批注(note 取输入框文字，可空=纯高亮标记)。
  const addAnnotation = () => {
    if (!selText.trim() || !artifact?.artifactId || !currentSessionId) return;
    createAnnMut.mutate({
      sessionID: currentSessionId,
      artifactID: artifact.artifactId,
      anchorVersion: currentVersion,
      quote: selText,
      note: instr.trim(),
    });
    setSelText("");
    setInstr("");
    setAnnOpen(true);
  };

  const handleSaveEdit = async () => {
    if (!artifact?.artifactId || !currentSessionId) return;
    setSaving(true);
    try {
      const row = await saveArtifactByUser({
        sessionID: currentSessionId,
        artifactID: artifact.artifactId,
        content: draft,
      });
      if (row) {
        upsertArtifactVersion(currentSessionId, {
          artifactId: row.artifactID,
          version: row.version,
          content: row.content ?? draft,
          type: row.type,
          title: row.title,
          language: row.language,
          command: row.command,
          createdAt: row.createdAt,
        });
        toast.success("已保存");
      }
    } catch {
      toast.error("保存失败");
    } finally {
      setSaving(false);
    }
  };

  if (!artifact) {
    return (
      <div className="flex h-full flex-col items-center justify-center p-4 text-muted-foreground">
        <div className="space-y-3 text-center">
          <FileCode className="mx-auto h-12 w-12 text-muted-foreground/50" />
          <h3 className="font-medium">暂无内容</h3>
          <p className="text-sm text-muted-foreground">当 AI 创建造物时会在这里展示</p>
        </div>
      </div>
    );
  }

  const handleCopy = async () => {
    const ok = await copyText(artifact.content || "");
    if (ok) toast.success("已复制内容");
    else toast.error("复制失败");
  };

  const handleDownload = () => {
    const blob = new Blob([artifact.content || ""], {
      type: "text/plain;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    const base = (artifact.title || "artifact").replace(/[^\w一-龥.-]+/g, "_");
    a.download = `${base}.${extForType(artifact.type, artifact.language)}`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const togglePublish = async () => {
    if (!artifact.artifactId) return;
    try {
      if (!published) {
        const r = await publishArtifact(artifact.artifactId);
        const url = buildArtifactShareUrl(r.token);
        setPublished(true);
        setShareUrl(url);
        await copyText(url);
        toast.success("已发布，公开链接已复制");
      } else {
        await unpublishArtifact(artifact.artifactId);
        setPublished(false);
        setShareUrl("");
        toast.success("已取消分享");
      }
    } catch {
      toast.error("操作失败");
    }
  };

  const canShare =
    !!artifact.artifactId && artifact.id !== STREAMING_ARTIFACT_KEY;
  const canPrev = currentVersion > 1 && versions.length > 1;
  const canNext = currentVersion < totalVersions && versions.length > 1;

  return (
    <div
      className={cn(
        // min-w-0 + overflow-hidden：面板内容(宽表格/一行长按钮排)不得撑破可拖分栏(小屏自适应)
        "flex h-full min-w-0 flex-col overflow-hidden bg-background",
        fullscreen && "fixed inset-0 z-50"
      )}
    >
      {/* Header(参考 Claude) */}
      <div className="flex items-center justify-between gap-2 border-b border-border px-3 py-2">
        {/* 左：返回 + 视图切换(可编辑文案=预览|编辑;其它=预览|源码) + 保存
             克制去重：可编辑文案不显示标题(顶栏 + 正文 H1 已有)，也不堆多余的源码视图/独立编辑按钮。 */}
        <div className="flex min-w-0 items-center gap-2">
          <Button
            variant="ghost"
            size="icon"
            className="h-7 w-7 shrink-0"
            title="返回目录"
            onClick={() => setPanelView("contents")}
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          {(isPreviewable || canEdit) && (
            <div className="flex shrink-0 items-center rounded-md border p-0.5">
              <button
                type="button"
                title="预览"
                onClick={() => setViewMode("preview")}
                className={cn(
                  "rounded p-1 text-muted-foreground transition-colors hover:text-foreground",
                  viewMode === "preview" && "bg-muted text-foreground"
                )}
              >
                <Eye className="h-3.5 w-3.5" />
              </button>
              {canEdit ? (
                <button
                  type="button"
                  title="编辑"
                  onClick={() => setViewMode("edit")}
                  className={cn(
                    "rounded p-1 text-muted-foreground transition-colors hover:text-foreground",
                    viewMode === "edit" && "bg-muted text-foreground"
                  )}
                >
                  <PenLine className="h-3.5 w-3.5" />
                </button>
              ) : (
                <button
                  type="button"
                  title="源码"
                  onClick={() => setViewMode("code")}
                  className={cn(
                    "rounded p-1 text-muted-foreground transition-colors hover:text-foreground",
                    viewMode === "code" && "bg-muted text-foreground"
                  )}
                >
                  <Code2 className="h-3.5 w-3.5" />
                </button>
              )}
            </div>
          )}
          {viewMode === "edit" && (
            <Button
              size="sm"
              className="h-7 shrink-0 gap-1 px-2 text-xs"
              disabled={saving}
              onClick={handleSaveEdit}
            >
              <Save className="h-3.5 w-3.5" />
              {saving ? "保存中…" : "保存"}
            </Button>
          )}
          {!canEdit && (
            <span className="truncate text-sm font-medium">
              {artifact.title || "造物"}
            </span>
          )}
        </div>

        {/* 右：批注 / 版本 / 复制▾ / 刷新 / 全屏 / 关闭 */}
        <div className="flex shrink-0 items-center gap-1">
          {canAnnotate && (
            <button
              type="button"
              title="批注"
              onClick={() => setAnnOpen((v) => !v)}
              className={cn(
                "flex h-7 shrink-0 items-center gap-1 rounded-md border px-2 text-xs text-muted-foreground transition-colors hover:text-foreground",
                annOpen && "bg-muted text-foreground"
              )}
            >
              <MessageSquareText className="h-3.5 w-3.5" />
              {openAnnCount > 0 && <span className="tabular-nums">{openAnnCount}</span>}
            </button>
          )}
          {versions.length > 1 && (
            <div className="mr-1 flex items-center gap-0.5 text-xs text-muted-foreground">
              <Button
                variant="ghost"
                size="icon"
                className="h-7 w-7"
                disabled={!canPrev}
                onClick={() =>
                  artifact.artifactId &&
                  setCurrentVersion(artifact.artifactId, currentVersion - 1)
                }
              >
                <ChevronLeft className="h-4 w-4" />
              </Button>
              <span className="tabular-nums">
                v{currentVersion}/{totalVersions}
              </span>
              <Button
                variant="ghost"
                size="icon"
                className="h-7 w-7"
                disabled={!canNext}
                onClick={() =>
                  artifact.artifactId &&
                  setCurrentVersion(artifact.artifactId, currentVersion + 1)
                }
              >
                <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          )}

          {/* 复制(主) + ▾(下载 / 分享) */}
          <div className="flex items-center overflow-hidden rounded-md border">
            <button
              type="button"
              onClick={handleCopy}
              className="flex items-center gap-1 px-2 py-1 text-xs text-foreground/80 transition-colors hover:bg-muted hover:text-foreground"
            >
              <Copy className="h-3.5 w-3.5" />
              复制
            </button>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <button
                  type="button"
                  className="border-l px-1 py-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                >
                  <ChevronDown className="h-3.5 w-3.5" />
                </button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={handleDownload}>
                  下载文件（.{extForType(artifact.type, artifact.language)}）
                </DropdownMenuItem>
                {canShare && (
                  <DropdownMenuItem onClick={togglePublish}>
                    {published ? "取消公开分享" : "发布并复制公开链接"}
                  </DropdownMenuItem>
                )}
                {canShare && published && shareUrl && (
                  <DropdownMenuItem
                    onClick={() => {
                      void copyText(shareUrl).then((ok) => {
                        if (ok) toast.success("链接已复制");
                        else toast.error("复制失败");
                      });
                    }}
                  >
                    复制公开链接
                  </DropdownMenuItem>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            title="刷新"
            onClick={() => setReloadKey((k) => k + 1)}
          >
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            title={fullscreen ? "退出全屏" : "全屏"}
            onClick={() => setFullscreen((f) => !f)}
          >
            {fullscreen ? (
              <Minimize2 className="h-4 w-4" />
            ) : (
              <Maximize2 className="h-4 w-4" />
            )}
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            title="关闭"
            onClick={() => {
              setFullscreen(false);
              setArtifactsVisible(false);
            }}
          >
            <X className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* Content（reloadKey 变更 → 重挂以刷新渲染） */}
      <div
        key={reloadKey}
        className="relative min-h-0 flex-1 overflow-hidden"
        onMouseUp={canAnnotate ? captureSelection : undefined}
      >
        {viewMode === "edit" ? (
          <textarea
            ref={textareaRef}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onSelect={canAnnotate ? captureSelection : undefined}
            placeholder="直接编辑文案…可在对话里让 AI 改，或选中一段做定点改写"
            spellCheck={false}
            className="h-full w-full resize-none bg-background p-4 text-sm leading-relaxed text-foreground outline-none"
          />
        ) : (
          <ArtifactRenderer
            artifact={artifact}
            viewMode={viewMode === "code" ? "code" : "preview"}
          />
        )}

        {/* 定点改写浮条：选中一段后浮出，输入怎么改 → 发给对话 */}
        {canAnnotate && selText && (
          <div className="absolute inset-x-3 bottom-3 z-10 rounded-xl border bg-card/95 p-2 shadow-lg backdrop-blur">
            <div className="mb-1.5 flex items-center justify-between gap-2">
              <span className="truncate text-xs text-muted-foreground">
                改这段：「{selText.length > 24 ? selText.slice(0, 24) + "…" : selText}」
              </span>
              <button
                type="button"
                className="shrink-0 text-muted-foreground hover:text-foreground"
                onClick={() => {
                  setSelText("");
                  setInstr("");
                }}
                title="取消"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
            <div className="flex items-center gap-1.5">
              <input
                autoFocus
                value={instr}
                onChange={(e) => setInstr(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") sendTargetedRewrite();
                }}
                placeholder="怎么改 / 批注内容…"
                className="h-8 flex-1 rounded-md border bg-background px-2 text-sm outline-none focus-visible:ring-1 focus-visible:ring-ring"
              />
              <button
                type="button"
                onClick={addAnnotation}
                title="给这段加批注(留档)"
                className="flex h-8 shrink-0 items-center gap-1 rounded-md border px-2 text-xs text-muted-foreground transition-colors hover:text-foreground"
              >
                <Highlighter className="h-3.5 w-3.5" />
                批注
              </button>
              <Button
                size="sm"
                className="h-8 shrink-0 gap-1 px-2 text-xs"
                onClick={sendTargetedRewrite}
              >
                <PenLine className="h-3.5 w-3.5" />
                让 AI 改
              </Button>
            </div>
          </div>
        )}

        {/* 批注抽屉：列出全部批注(选中原文 + 意见)，可解决/删除；定位不到当前内容的标为失效。 */}
        {canAnnotate && annOpen && (
          <div className="absolute inset-0 z-20 flex">
            <div
              className="flex-1 bg-black/10"
              onClick={() => setAnnOpen(false)}
            />
            <div className="flex h-full w-72 max-w-[85%] flex-col border-l bg-background shadow-xl">
              <div className="flex items-center justify-between border-b px-3 py-2">
                <span className="text-sm font-medium">
                  批注 {annotations.length > 0 && `(${annotations.length})`}
                </span>
                <button
                  type="button"
                  className="text-muted-foreground hover:text-foreground"
                  onClick={() => setAnnOpen(false)}
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
              <div className="flex-1 space-y-2 overflow-y-auto p-2">
                {annotations.length === 0 ? (
                  <p className="p-4 text-center text-xs leading-relaxed text-muted-foreground">
                    选中文案里的一段，点「批注」留档意见。<br />
                    原文被改动后定位不到的批注会标为「已失效」。
                  </p>
                ) : (
                  annotations.map((a) => {
                    const found = (artifact.content || "").includes(a.quote);
                    return (
                      <div
                        key={a.id}
                        className={cn(
                          "rounded-lg border p-2 text-xs",
                          a.status === "resolved" && "opacity-60"
                        )}
                      >
                        <span
                          className={cn(
                            "mb-1 line-clamp-2 text-muted-foreground",
                            !found && "line-through"
                          )}
                        >
                          「{a.quote}」
                        </span>
                        {a.note && (
                          <p className="mb-1 whitespace-pre-wrap text-foreground">
                            {a.note}
                          </p>
                        )}
                        {!found && (
                          <p className="mb-1 text-[10px] text-amber-600">
                            原文已改动，批注可能失效
                          </p>
                        )}
                        <div className="flex items-center gap-3 text-muted-foreground">
                          <button
                            type="button"
                            className="flex items-center gap-0.5 hover:text-foreground"
                            onClick={() =>
                              updateAnnMut.mutate({
                                id: a.id,
                                status:
                                  a.status === "resolved" ? "open" : "resolved",
                              })
                            }
                          >
                            <Check className="h-3 w-3" />
                            {a.status === "resolved" ? "重开" : "解决"}
                          </button>
                          <button
                            type="button"
                            className="flex items-center gap-0.5 hover:text-destructive"
                            onClick={() => deleteAnnMut.mutate(a.id)}
                          >
                            <Trash2 className="h-3 w-3" />
                            删除
                          </button>
                        </div>
                      </div>
                    );
                  })
                )}
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
