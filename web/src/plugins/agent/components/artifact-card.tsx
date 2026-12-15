import { Code2, FileText, GitBranch, Globe, FileCode2, LayoutGrid } from "lucide-react";
import useArtifactStore from "../store/use-artifact-store";
import { getArtifactRenderer } from "../utils/artifact-renderer-registry";

interface ArtifactCardProps {
  artifact: {
    artifactId: string;
    version?: number;
    title?: string;
    type?: string;
    language?: string;
  };
}

function typeMeta(type?: string, language?: string): { label: string; Icon: typeof Code2 } {
  const t = (type || "").toLowerCase();
  // 业务插件注册的自定义造物：用它自己声明的标签（否则一律落到兜底的"内容"）
  const custom = getArtifactRenderer(t);
  if (custom) return { label: custom.label, Icon: FileCode2 };
  if (t === "text/html") return { label: "网页", Icon: Globe };
  if (t === "application/vnd.react") return { label: "React 组件", Icon: Code2 };
  if (t === "application/vnd.mermaid") return { label: "图表", Icon: GitBranch };
  if (t === "image/svg+xml") return { label: "SVG", Icon: FileCode2 };
  if (t === "text/markdown") return { label: "文档", Icon: FileText };
  if (t === "application/vnd.a2ui") return { label: "UI 卡片", Icon: LayoutGrid };
  if (t === "application/vnd.code") return { label: language || "代码", Icon: Code2 };
  return { label: language || "内容", Icon: FileCode2 };
}

// ArtifactCard 对话流里的可点击卡片(类 Claude)：整行宽度与正文一致，点击打开右侧面板。
export function ArtifactCard({ artifact }: ArtifactCardProps) {
  const openArtifact = useArtifactStore((s) => s.openArtifact);
  const setCurrentVersion = useArtifactStore((s) => s.setCurrentVersion);
  const { label, Icon } = typeMeta(artifact.type, artifact.language);

  return (
    <button
      type="button"
      onClick={() => {
        openArtifact(artifact.artifactId);
        if (artifact.version) {
          setCurrentVersion(artifact.artifactId, artifact.version);
        }
      }}
      className="group flex w-full items-center gap-3 rounded-xl border bg-card px-3 py-2.5 text-left transition hover:border-primary/40 hover:bg-accent/50"
    >
      <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
        <Icon className="h-5 w-5" />
      </div>
      <div className="min-w-0 flex-1">
        <div className="truncate text-sm font-medium">{artifact.title || "内容"}</div>
        <div className="truncate text-xs text-muted-foreground">
          {label}
          {artifact.version ? ` · v${artifact.version}` : ""}
        </div>
      </div>
      <span className="shrink-0 rounded-md border px-2.5 py-1 text-xs text-muted-foreground transition-colors group-hover:border-primary/40 group-hover:text-foreground">
        查看
      </span>
    </button>
  );
}
