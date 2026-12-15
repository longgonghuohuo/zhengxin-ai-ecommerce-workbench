import ModelManagerPage from './model-manager-page'

// 语音生成（TTS）服务商管理页：当前供应商 MiniMax，管理凭证(API Key/地址/启用)。
export const VoiceModelPage = () => <ModelManagerPage modelType="voice" />

export default VoiceModelPage
