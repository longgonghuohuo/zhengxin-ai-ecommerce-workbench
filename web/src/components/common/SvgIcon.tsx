import React from 'react'
import { cn } from '@/lib/utils'

interface SvgIconProps {
  name: string
  color?: string
  className?: string
  [key: string]: any
}

const SvgIcon: React.FC<SvgIconProps> = ({ name, color = 'currentColor', className, ...props }) => {
  const svgClass = cn(
    'svg-icon w-4 h-4 fill-current align-middle',
    name && `svg-icon-${name}`,
    className
  )

  return (
    <svg className={svgClass} style={{ color }} {...props}>
      <use href={`#${name}`} />
    </svg>
  )
}

export default SvgIcon
