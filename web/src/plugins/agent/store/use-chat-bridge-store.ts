import { create } from "zustand";

// 聊天桥：让「对话之外的组件」(如业务画布的素材面板、右侧 artifact 面板)
// 把文本送进当前嵌入的 ChatInput —— 无需层层 prop 透传。ChatContent 订阅本 store 消费。
//
// 两种意图：
//  - fill：把文本填进输入框(不自动发送)，用户补充后自己发 →「在对话中引用」。
//  - send：把文本作为一条消息立即发送 →「让 AI 改这段」。
// 用 nonce 触发：即使连续两次是同一文本，nonce 变化也能让订阅方 useEffect 重新执行。
//
// 通用能力，放 agent 插件(ChatContent 所在处)；/agent/conversations 无人 push 即无副作用。
interface ChatBridgeRequest {
  text: string;
  nonce: number;
}

interface ChatBridgeStore {
  fill: ChatBridgeRequest | null;
  send: ChatBridgeRequest | null;
  requestFill: (text: string) => void;
  requestSend: (text: string) => void;
  clearFill: () => void;
  clearSend: () => void;
}

let seq = 0;

const useChatBridgeStore = create<ChatBridgeStore>((set) => ({
  fill: null,
  send: null,
  requestFill: (text) => set({ fill: { text, nonce: ++seq } }),
  requestSend: (text) => set({ send: { text, nonce: ++seq } }),
  clearFill: () => set({ fill: null }),
  clearSend: () => set({ send: null }),
}));

export default useChatBridgeStore;
