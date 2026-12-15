import ModelManagerPage from './model-manager-page'

// 数字人服务商管理页：当前供应商为飞天(skyhuman)，仅管理凭证(API Key/地址/启用)，无可选模型。
export const DigitalHumanModelPage = () => <ModelManagerPage modelType="digital_human" />

export default DigitalHumanModelPage
