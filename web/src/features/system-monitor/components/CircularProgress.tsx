import { getProgressColor } from '../api'
import type { CircularProgressProps } from '../types'

export function CircularProgress({
  percentage,
  size = 'medium',
  strokeWidth = 8,
  colors,
}: CircularProgressProps) {
  // 获取尺寸
  const getSize = () => {
    switch (size) {
      case 'small':
        return 80
      case 'large':
        return 160
      default:
        return 120
    }
  }

  const circleSize = getSize()
  const radius = (circleSize - strokeWidth) / 2
  const circumference = radius * 2 * Math.PI
  const strokeDasharray = circumference
  const strokeDashoffset = circumference - (percentage / 100) * circumference

  // 获取颜色
  const getColor = () => {
    if (colors) {
      for (const colorConfig of colors) {
        if (percentage <= colorConfig.percentage) {
          return colorConfig.color
        }
      }
      return colors[colors.length - 1].color
    }
    return getProgressColor(percentage)
  }

  const color = getColor()

  return (
    <div className="relative flex items-center justify-center">
      <svg width={circleSize} height={circleSize} className="transform -rotate-90">
        {/* 背景圆环 */}
        <circle
          cx={circleSize / 2}
          cy={circleSize / 2}
          r={radius}
          stroke="currentColor"
          strokeWidth={strokeWidth}
          fill="transparent"
          className="text-muted"
        />
        {/* 进度圆环 */}
        <circle
          cx={circleSize / 2}
          cy={circleSize / 2}
          r={radius}
          stroke={color}
          strokeWidth={strokeWidth}
          fill="transparent"
          strokeDasharray={strokeDasharray}
          strokeDashoffset={strokeDashoffset}
          strokeLinecap="round"
          className="transition-all duration-300 ease-in-out"
        />
      </svg>
      {/* 百分比文字 */}
      <div className="absolute inset-0 flex items-center justify-center">
        <span className="text-sm font-medium">{percentage.toFixed(1)}%</span>
      </div>
    </div>
  )
}
