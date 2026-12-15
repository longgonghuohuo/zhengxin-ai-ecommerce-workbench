import React from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Download, Star, Users, Eye, Calendar, Package, ExternalLink } from 'lucide-react'
import type { PluginDetail } from '../types'
import { getRatingStars, getPluginIconUrl, formatVersion, formatDownloadCount } from '../api'

interface PluginCardProps {
  plugin: PluginDetail
  onInstall?: (plugin: PluginDetail) => void
  onUninstall?: (plugin: PluginDetail) => void
  onViewDetails?: (plugin: PluginDetail) => void
  showActions?: boolean
  installed?: boolean
}

export function PluginCard({
  plugin,
  onInstall,
  onUninstall,
  onViewDetails,
  showActions = true,
  installed = false,
}: PluginCardProps) {
  const { full, half, empty } = getRatingStars(plugin.rating)

  const handleInstall = (e: React.MouseEvent) => {
    e.stopPropagation()
    onInstall?.(plugin)
  }

  const handleUninstall = (e: React.MouseEvent) => {
    e.stopPropagation()
    onUninstall?.(plugin)
  }

  const handleViewDetails = () => {
    onViewDetails?.(plugin)
  }

  return (
    <Card
      className="group hover:shadow-lg transition-all duration-200 cursor-pointer"
      onClick={handleViewDetails}
    >
      <CardHeader className="flex flex-row items-start space-y-0 pb-3">
        <div className="flex items-start space-x-3 flex-1">
          <div className="w-12 h-12 rounded-lg overflow-hidden flex-shrink-0 bg-gradient-to-br from-primary to-primary flex items-center justify-center">
            <img
              src={getPluginIconUrl(plugin)}
              alt={plugin.name}
              className="w-8 h-8 object-contain"
              onError={(e) => {
                const target = e.target as HTMLImageElement
                target.style.display = 'none'
                target.nextElementSibling?.classList.remove('hidden')
              }}
            />
            <Package className="w-6 h-6 text-primary hidden" />
          </div>
          <div className="flex-1 min-w-0">
            <div className="flex items-center space-x-2 mb-1">
              <h3 className="font-semibold text-base leading-tight truncate">{plugin.name}</h3>
              <Badge variant="outline" className="text-xs px-1.5 py-0.5 h-5">
                {formatVersion(plugin.version)}
              </Badge>
            </div>
            <p className="text-sm text-muted-foreground mb-2 line-clamp-2">{plugin.description}</p>
            <div className="flex items-center space-x-3 text-xs text-muted-foreground">
              <div className="flex items-center space-x-1">
                <Users className="w-3 h-3" />
                <span>{plugin.author}</span>
              </div>
              <div className="flex items-center space-x-1">
                <Calendar className="w-3 h-3" />
                <span>{new Date(plugin.lastUpdated || '').toLocaleDateString()}</span>
              </div>
            </div>
          </div>
        </div>
      </CardHeader>

      <CardContent className="pt-0">
        {/* 插件统计 */}
        <div className="flex items-center justify-between mb-4 text-sm">
          <div className="flex items-center space-x-4">
            {/* 评分 */}
            <div className="flex items-center space-x-1">
              <div className="flex items-center">
                {[...Array(full)].map((_, i) => (
                  <Star key={`full-${i}`} className="w-3 h-3 fill-yellow-400 text-yellow-400" />
                ))}
                {[...Array(half)].map((_, i) => (
                  <Star key={`half-${i}`} className="w-3 h-3 fill-yellow-400/50 text-yellow-400" />
                ))}
                {[...Array(empty)].map((_, i) => (
                  <Star key={`empty-${i}`} className="w-3 h-3 text-muted-foreground" />
                ))}
              </div>
              <span className="text-muted-foreground ml-1">({plugin.rating.toFixed(1)})</span>
            </div>

            {/* 下载量 */}
            <div className="flex items-center space-x-1 text-muted-foreground">
              <Download className="w-3 h-3" />
              <span>{formatDownloadCount(plugin.downloadCount)}</span>
            </div>

            {/* 评价数量 */}
            <div className="flex items-center space-x-1 text-muted-foreground">
              <Eye className="w-3 h-3" />
              <span>{plugin.ratingCount?.toLocaleString() || 0}</span>
            </div>
          </div>

          {/* 分类标签 */}
          {plugin.category && (
            <Badge variant="secondary" className="text-xs">
              {plugin.category}
            </Badge>
          )}
        </div>

        {/* 标签 */}
        {plugin.tags && plugin.tags.length > 0 && (
          <div className="flex flex-wrap gap-1 mb-4">
            {plugin.tags.slice(0, 3).map((tag) => (
              <Badge key={tag} variant="outline" className="text-xs px-1.5 py-0.5 h-5">
                {tag}
              </Badge>
            ))}
            {plugin.tags.length > 3 && (
              <Badge variant="outline" className="text-xs px-1.5 py-0.5 h-5">
                +{plugin.tags.length - 3}
              </Badge>
            )}
          </div>
        )}

        {/* 操作按钮 */}
        {showActions && (
          <div className="flex items-center justify-between pt-2 border-t">
            <div className="flex space-x-2 flex-1">
              {installed ? (
                <Button variant="outline" size="sm" onClick={handleUninstall} className="flex-1">
                  卸载
                </Button>
              ) : (
                <Button size="sm" onClick={handleInstall} className="flex-1">
                  安装
                </Button>
              )}
              <Button variant="ghost" size="sm" onClick={handleViewDetails} className="px-3">
                <ExternalLink className="w-4 h-4" />
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
