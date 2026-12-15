import React from 'react'

import { getIcpNumber } from '@/config/brand'

interface IcpNoticeProps {
  className?: string
}

/**
 * ICP 备案号展示（工信部合规要求：备案域名首页需悬挂备案号并链接至备案系统）
 *
 * 按当前访问域名展示对应备案号；未配置的域名（如本地开发）不渲染任何内容。
 */
const IcpNotice: React.FC<IcpNoticeProps> = ({ className }) => {
  const icp = getIcpNumber()
  if (!icp) return null
  return (
    <a
      href="https://beian.miit.gov.cn/"
      target="_blank"
      rel="noopener noreferrer"
      className={className}
    >
      {icp}
    </a>
  )
}

export default IcpNotice
