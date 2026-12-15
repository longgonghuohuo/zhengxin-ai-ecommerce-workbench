import { create } from "zustand";
import { type StateCreator } from "zustand";
import { Artifact, ArtifactVersion } from "../types/artifacts";
import { getBrowserLiveView } from "../api";

// 一次 artifact 版本写入(来自 SSE "artifact" 事件或 API hydrate)。
export interface ArtifactVersionInput {
  artifactId: string;
  version: number;
  type?: string;
  title?: string;
  language?: string;
  content?: string;
  command?: string;
  createdAt?: string;
}

// hydrate 用的行(对应后端 agent_artifacts 当前版本行)。
export interface ArtifactRow {
  artifactID: string;
  version: number;
  type?: string;
  title?: string;
  language?: string;
  content?: string;
}

// 右侧面板视图：'contents' = 对话内容目录(造物 + 上传文件)，'artifact' = 单个造物渲染，
// 'file' = 文件附件预览(PDF/图片/文本等)，'browser' = 浏览器实时画面(VNC 直播，AI 操作浏览器时右侧持续显示)。
export type ArtifactPanelView = "contents" | "artifact" | "file" | "browser" | "task";

/** 右侧面板预览的文件(消息附件/会话文件)。mime 可空，组件按 url 后缀兜底判断。 */
export interface PreviewFile {
  url: string;
  name: string;
  mime?: string;
  /** 粘贴文本附件：面板按「粘贴内容」样式展示(标题+大小/行数)，非文件名 */
  pasted?: boolean;
}

interface ArtifactStore {
  artifactsBySession: Record<string, Record<string, Artifact>>;
  currentSessionId: string | null;
  currentArtifactId: string | null;
  artifactsVisible: boolean;
  panelView: ArtifactPanelView;
  previewFile: PreviewFile | null;
  artifactCounter: Record<string, number>;
  // 浏览器实时画面 URL(带票据的 VNC iframe 地址)；null = 未连接/正在获取。
  browserLiveUrl: string | null;
  browserLiveLoading: boolean;

  setCurrentSession: (sessionId: string | null) => void;
  setPanelView: (view: ArtifactPanelView) => void;
  // 打开「定时任务」面板(任务会话专属：运行记录 + 工作文件夹)。
  openTaskPanel: () => void;
  // 打开「对话内容」目录面板(造物列表 + 上传文件)。
  openContents: () => void;
  // 打开右侧面板预览指定文件(消息里的文件卡片/目录面板文件项点击)。
  openFilePreview: (file: PreviewFile) => void;
  // 打开浏览器实时面板(AI 开始浏览时自动调用)：拉取带票据的直播 URL 并把右侧面板切到 browser 视图。
  openBrowserLive: () => Promise<void>;
  // 刷新直播票据(iframe 连接断了/票据过期时重连)。
  refreshBrowserLive: () => Promise<void>;
  setArtifactsForSession: (
    sessionId: string,
    artifactsOrUpdater:
      | Record<string, Artifact>
      | ((
          prevArtifacts: Record<string, Artifact | undefined> | null
        ) => Record<string, Artifact | undefined> | null)
  ) => void;
  setArtifacts: (
    artifactsOrUpdater:
      | Record<string, Artifact>
      | ((
          prevArtifacts: Record<string, Artifact | undefined> | null
        ) => Record<string, Artifact | undefined> | null)
  ) => void;
  setCurrentArtifactId: (id: string | null) => void;
  setArtifactsVisible: (visible: boolean) => void;
  getCurrentSessionArtifacts: () => Record<string, Artifact>;
  getNextIndexForSession: (sessionId: string, increment?: boolean) => number;
  getNextIndex: (increment?: boolean) => number;
  resetCounterForSession: (sessionId: string) => void;
  resetCounter: () => void;
  clearSessionArtifacts: (sessionId: string) => void;

  // ===== Claude 式版本栈 =====
  // 追加一个版本(新建则建，存在则并入)，并把当前版本跳到该版本。
  upsertArtifactVersion: (sessionId: string, input: ArtifactVersionInput) => void;
  // 用 API 行批量 hydrate(刷新不丢)。
  hydrateSessionArtifacts: (sessionId: string, rows: ArtifactRow[]) => void;
  // 写入某 artifact 的完整版本列表(打开版本切换时按需拉取后调用)。
  setArtifactVersions: (
    sessionId: string,
    artifactId: string,
    versions: ArtifactVersion[]
  ) => void;
  // 切换当前展示版本。
  setCurrentVersion: (artifactId: string, version: number) => void;
  // 打开面板并选中某 artifact。
  openArtifact: (artifactId: string) => void;
  // 临时预览(对话里普通代码块「查看」用，非 DB artifact，单版本)。
  showTransientArtifact: (sessionId: string, artifact: Artifact) => void;
  // 流式生成中的 artifact(占位 slot，边写边渲染)；最终落定后由 clearStreamingArtifact 清除。
  upsertStreamingArtifact: (
    sessionId: string,
    payload: { content: string; title?: string; type?: string }
  ) => void;
  clearStreamingArtifact: (sessionId: string) => void;
}

// STREAMING_KEY 流式生成中的 artifact 占位键(尚无真实 artifactId)。
export const STREAMING_ARTIFACT_KEY = "__streaming__";

function sortVersions(versions: ArtifactVersion[]): ArtifactVersion[] {
  return [...versions].sort((a, b) => a.version - b.version);
}

const createArtifactStore: StateCreator<ArtifactStore> = (set, get) => ({
  artifactsBySession: {},
  currentSessionId: null,
  currentArtifactId: null,
  artifactsVisible: false,
  panelView: "artifact",
  previewFile: null,
  artifactCounter: {},
  browserLiveUrl: null,
  browserLiveLoading: false,

  setPanelView: (view) => set({ panelView: view }),
  openContents: () => set({ panelView: "contents", artifactsVisible: true }),
  openTaskPanel: () => set({ panelView: "task", artifactsVisible: true }),
  openFilePreview: (file) =>
    set({ previewFile: file, panelView: "file", artifactsVisible: true }),
  openBrowserLive: async () => {
    // 已在 browser 视图且有 URL 就不重复拉(避免每次工具调用都重连)
    if (get().panelView === "browser" && get().browserLiveUrl) {
      set({ artifactsVisible: true });
      return;
    }
    set({ panelView: "browser", artifactsVisible: true, browserLiveLoading: true });
    try {
      const { url } = await getBrowserLiveView(get().currentSessionId);
      set({ browserLiveUrl: url, browserLiveLoading: false });
    } catch {
      set({ browserLiveLoading: false });
    }
  },
  refreshBrowserLive: async () => {
    set({ browserLiveLoading: true });
    try {
      const { url } = await getBrowserLiveView(get().currentSessionId);
      set({ browserLiveUrl: url, browserLiveLoading: false });
    } catch {
      set({ browserLiveLoading: false });
    }
  },

  setCurrentSession: (sessionId: string | null) => {
    set({
      currentSessionId: sessionId,
      currentArtifactId: null,
      artifactsVisible: false,
      panelView: "artifact",
    });

    if (sessionId && !get().artifactsBySession[sessionId]) {
      set((state) => ({
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: {},
        },
        artifactCounter: {
          ...state.artifactCounter,
          [sessionId]: 0,
        },
      }));
    }
  },

  setArtifactsForSession: (sessionId, artifactsOrUpdater) => {
    if (typeof artifactsOrUpdater === "function") {
      const currentArtifacts = get().artifactsBySession[sessionId] || {};
      const updatedArtifacts = artifactsOrUpdater(currentArtifacts);
      if (updatedArtifacts) {
        set((state) => ({
          artifactsBySession: {
            ...state.artifactsBySession,
            [sessionId]: updatedArtifacts as Record<string, Artifact>,
          },
        }));
      }
    } else {
      set((state) => ({
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: artifactsOrUpdater,
        },
      }));
    }
  },

  setArtifacts: (artifactsOrUpdater) => {
    const sessionId = get().currentSessionId;
    if (!sessionId) return;
    get().setArtifactsForSession(sessionId, artifactsOrUpdater);
  },

  setCurrentArtifactId: (id: string | null) => set({ currentArtifactId: id }),
  setArtifactsVisible: (visible: boolean) => set({ artifactsVisible: visible }),

  getCurrentSessionArtifacts: () => {
    const sessionId = get().currentSessionId;
    return sessionId ? get().artifactsBySession[sessionId] || {} : {};
  },

  getNextIndexForSession: (sessionId, increment = true) => {
    if (!get().artifactCounter[sessionId]) {
      set((state) => ({
        artifactCounter: { ...state.artifactCounter, [sessionId]: 0 },
      }));
    }
    const current = get().artifactCounter[sessionId] || 0;
    if (increment) {
      set((state) => ({
        artifactCounter: { ...state.artifactCounter, [sessionId]: current + 1 },
      }));
    }
    return current;
  },

  getNextIndex: (increment = true) => {
    const sessionId = get().currentSessionId;
    if (!sessionId) return 0;
    return get().getNextIndexForSession(sessionId, increment);
  },

  resetCounterForSession: (sessionId) => {
    set((state) => ({
      artifactCounter: { ...state.artifactCounter, [sessionId]: 0 },
    }));
  },

  resetCounter: () => {
    const sessionId = get().currentSessionId;
    if (!sessionId) return;
    get().resetCounterForSession(sessionId);
  },

  clearSessionArtifacts: (sessionId) => {
    set((state) => {
      const newArtifactsBySession = { ...state.artifactsBySession };
      delete newArtifactsBySession[sessionId];
      const newArtifactCounter = { ...state.artifactCounter };
      delete newArtifactCounter[sessionId];
      return {
        artifactsBySession: newArtifactsBySession,
        artifactCounter: newArtifactCounter,
        currentArtifactId:
          state.currentSessionId === sessionId ? null : state.currentArtifactId,
        artifactsVisible:
          state.currentSessionId === sessionId ? false : state.artifactsVisible,
      };
    });
  },

  upsertArtifactVersion: (sessionId, input) => {
    set((state) => {
      const sess = { ...(state.artifactsBySession[sessionId] || {}) };
      const key = input.artifactId;
      const existing = sess[key];
      const versions = existing?.versions ? [...existing.versions] : [];
      const vrec: ArtifactVersion = {
        version: input.version,
        content: input.content ?? "",
        command: input.command,
        createdAt: input.createdAt,
      };
      const vi = versions.findIndex((v) => v.version === input.version);
      if (vi >= 0) versions[vi] = vrec;
      else versions.push(vrec);
      const sorted = sortVersions(versions);
      const latest = sorted[sorted.length - 1];

      sess[key] = {
        ...(existing || {}),
        id: key,
        artifactId: key,
        title: input.title || existing?.title,
        type: input.type || existing?.type,
        language: input.language || existing?.language,
        versions: sorted,
        version: latest.version, // 新版本到来时跳到最新
        content: latest.content,
        lastUpdateTime: Date.now(),
      };
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: sess,
        },
      };
    });
  },

  hydrateSessionArtifacts: (sessionId, rows) => {
    set((state) => {
      const sess = { ...(state.artifactsBySession[sessionId] || {}) };
      for (const r of rows) {
        const key = r.artifactID;
        if (!key) continue;
        const existing = sess[key];
        const versions =
          existing?.versions && existing.versions.length
            ? existing.versions
            : [{ version: r.version, content: r.content ?? "" }];
        sess[key] = {
          ...(existing || {}),
          id: key,
          artifactId: key,
          title: r.title || existing?.title,
          type: r.type || existing?.type,
          language: r.language || existing?.language,
          versions,
          version: r.version,
          content: r.content ?? "",
          lastUpdateTime: Date.now(),
        };
      }
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: sess,
        },
      };
    });
  },

  setArtifactVersions: (sessionId, artifactId, versions) => {
    set((state) => {
      const sess = state.artifactsBySession[sessionId];
      const a = sess?.[artifactId];
      if (!a) return {};
      const sorted = sortVersions(versions);
      const current =
        sorted.find((v) => v.version === a.version) ??
        sorted[sorted.length - 1];
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: {
            ...sess,
            [artifactId]: {
              ...a,
              versions: sorted,
              version: current?.version ?? a.version,
              content: current?.content ?? a.content,
            },
          },
        },
      };
    });
  },

  setCurrentVersion: (artifactId, version) => {
    set((state) => {
      const sessionId = state.currentSessionId;
      if (!sessionId) return {};
      const sess = state.artifactsBySession[sessionId];
      const a = sess?.[artifactId];
      if (!a || !a.versions) return {};
      const v = a.versions.find((x) => x.version === version);
      if (!v) return {};
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: {
            ...sess,
            [artifactId]: { ...a, version, content: v.content },
          },
        },
      };
    });
  },

  openArtifact: (artifactId) =>
    set({
      currentArtifactId: artifactId,
      artifactsVisible: true,
      panelView: "artifact",
    }),

  showTransientArtifact: (sessionId, artifact) => {
    set((state) => {
      const sess = { ...(state.artifactsBySession[sessionId] || {}) };
      sess[artifact.id] = { ...artifact, lastUpdateTime: Date.now() };
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: sess,
        },
        currentArtifactId: artifact.id,
        artifactsVisible: true,
        panelView: "artifact",
      };
    });
  },

  upsertStreamingArtifact: (sessionId, payload) => {
    set((state) => {
      const sess = { ...(state.artifactsBySession[sessionId] || {}) };
      const prev = sess[STREAMING_ARTIFACT_KEY];
      sess[STREAMING_ARTIFACT_KEY] = {
        ...(prev || {}),
        id: STREAMING_ARTIFACT_KEY,
        title: payload.title || prev?.title || "生成中…",
        type: payload.type || prev?.type,
        content: payload.content,
        version: 1,
        versions: [{ version: 1, content: payload.content }],
        streaming: true,
        lastUpdateTime: Date.now(),
      };
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: sess,
        },
        currentArtifactId: STREAMING_ARTIFACT_KEY,
        artifactsVisible: true,
        panelView: "artifact",
      };
    });
  },

  clearStreamingArtifact: (sessionId) => {
    set((state) => {
      const sess = state.artifactsBySession[sessionId];
      if (!sess || !sess[STREAMING_ARTIFACT_KEY]) return {};
      const next = { ...sess };
      delete next[STREAMING_ARTIFACT_KEY];
      return {
        artifactsBySession: {
          ...state.artifactsBySession,
          [sessionId]: next,
        },
      };
    });
  },
});

const useArtifactStore = create<ArtifactStore>()(createArtifactStore);

export default useArtifactStore;

// Helper hook to maintain compatibility with the context API
export const useArtifactContext = () => {
  const { getNextIndex, resetCounter } = useArtifactStore();
  return { getNextIndex, resetCounter };
};
