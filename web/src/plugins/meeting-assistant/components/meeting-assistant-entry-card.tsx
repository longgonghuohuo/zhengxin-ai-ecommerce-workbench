import { useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowRight, AudioLines, Mic } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { flattenMenuNamePaths } from '@/plugins/agent/config/workbench-tools'
import { useMenus } from '@/store/router.store'

/** 后端 sys_base_menus.name（全局唯一），用于权限门控 + 解析真实路径 */
const MENU_NAME = 'MeetingAssistant'

/**
 * 首页「会议助理」专属入口卡。
 * 权限门控：用户菜单树里没有 MeetingAssistant 菜单（未装插件 / 未勾权限）时不渲染；
 * 跳转路径以菜单树解析结果为准，不写死。
 */
export const MeetingAssistantEntryCard = () => {
  const navigate = useNavigate()
  const menus = useMenus()

  const resolvedPath = useMemo(
    () => flattenMenuNamePaths(menus ?? []).get(MENU_NAME),
    [menus]
  )

  if (!resolvedPath) return null

  return (
    <Card>
      <CardContent className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-muted">
            <AudioLines className="h-5 w-5 text-muted-foreground" />
          </div>
          <div className="min-w-0">
            <p className="font-medium">会议助理</p>
            <p className="mt-0.5 text-sm text-muted-foreground">
              转写稿 / 录音一键生成结构化纪要，沉淀进知识库
            </p>
          </div>
        </div>
        <div className="flex shrink-0 flex-wrap gap-2">
          <Button variant="outline" onClick={() => navigate(resolvedPath)}>
            打开会议助理
            <ArrowRight className="ml-2 h-4 w-4" />
          </Button>
          <Button onClick={() => navigate(`${resolvedPath}?record=1`)}>
            <Mic className="mr-2 h-4 w-4" />
            一键录音
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
