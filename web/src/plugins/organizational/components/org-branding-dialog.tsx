/**
 * 组织品牌设置对话框(仅超级管理员)
 *
 * 设置组织名称与 Logo,并通过「启用组织品牌」开关控制是否生效:
 * 开启后成员登录此组织时侧栏/顶栏显示本组织品牌;关闭则回落顶级公司的品牌,
 * 顶级公司也未启用时使用系统默认品牌。
 */

import React, { useEffect, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import UploadImage from '@/components/common/upload/UploadImage'
import { setOrgBranding } from '../api'

/** 品牌设置目标组织(Organization 的结构子集,便于「我的团队」等只有部分字段的调用方) */
export interface OrgBrandingTarget {
  ID: number
  name: string
  nameEn?: string
  logo?: string
  brandEnabled?: boolean
}

interface OrgBrandingDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  org: OrgBrandingTarget | null
  onSaved?: () => void
}

export const OrgBrandingDialog: React.FC<OrgBrandingDialogProps> = ({
  open,
  onOpenChange,
  org,
  onSaved,
}) => {
  const [name, setName] = useState('')
  const [nameEn, setNameEn] = useState('')
  const [logo, setLogo] = useState('')
  const [enabled, setEnabled] = useState(false)
  const queryClient = useQueryClient()

  useEffect(() => {
    if (open && org) {
      setName(org.name ?? '')
      setNameEn(org.nameEn ?? '')
      setLogo(org.logo ?? '')
      setEnabled(org.brandEnabled ?? false)
    }
  }, [open, org])

  const saveMutation = useMutation({
    mutationFn: () =>
      setOrgBranding({
        org_id: org!.ID,
        name: name.trim(),
        nameEn: nameEn.trim(), // 始终提交,空字符串=清除英文名
        logo, // 始终提交,空字符串=清除Logo
        enabled,
      }),
    onSuccess: () => {
      toast.success('品牌设置已保存')
      queryClient.invalidateQueries({ queryKey: ['orgBranding'] })
      onOpenChange(false)
      onSaved?.()
    },
    onError: (error: unknown) => {
      toast.error(error instanceof Error ? error.message : '保存失败')
    },
  })

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col sm:max-w-md">
        <SheetHeader className="px-4">
          <SheetTitle>品牌设置</SheetTitle>
          <SheetDescription>
            设置该组织的名称与 Logo,开启后成员登录此组织时侧栏与顶栏显示本组织品牌。
          </SheetDescription>
        </SheetHeader>

        <div className="flex-1 space-y-4 overflow-y-auto px-4">
          <div className="flex flex-row items-center justify-between rounded-lg border p-3 shadow-sm">
            <div className="space-y-0.5 pr-4">
              <Label htmlFor="org-branding-enabled">启用组织品牌</Label>
              <p className="text-xs text-muted-foreground">
                {enabled
                  ? '生效中:成员登录此组织时显示以下名称与 Logo'
                  : '未启用:沿用顶级公司的品牌,顶级也未启用则用系统默认'}
              </p>
            </div>
            <Switch id="org-branding-enabled" checked={enabled} onCheckedChange={setEnabled} />
          </div>

          <div className="space-y-2">
            <Label htmlFor="org-branding-name">组织名称（中文）</Label>
            <Input
              id="org-branding-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="请输入组织中文名称"
            />
            <p className="text-xs text-muted-foreground">侧栏、顶栏与对话中心的品牌展示名。</p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="org-branding-name-en">组织英文名</Label>
            <Input
              id="org-branding-name-en"
              value={nameEn}
              onChange={(e) => setNameEn(e.target.value)}
              placeholder="选填,如 Hok AI"
            />
            <p className="text-xs text-muted-foreground">英文场景展示用,留空则各处均显示中文名。</p>
          </div>

          <div className="space-y-2">
            <Label>组织 Logo</Label>
            <div className="flex items-start gap-4">
              <UploadImage
                imageUrl={logo}
                onSuccess={(url) => {
                  setLogo(url)
                  setEnabled(true) // 上传 Logo 即视为要启用品牌,可手动再关
                }}
                onDelete={() => setLogo('')}
                mode="dropzone"
                pathPrefix="org-logo"
                className="h-24 w-24 shrink-0"
                compact
              />
              <p className="text-xs text-muted-foreground">
                建议使用正方形 PNG/JPG 图片。
                {logo ? '悬浮 Logo 可更换或清除。' : '未上传 Logo 时,启用后使用组织名称+系统默认 Logo。'}
              </p>
            </div>
          </div>
        </div>

        <SheetFooter className="px-4 pb-4">
          <Button
            type="button"
            onClick={() => saveMutation.mutate()}
            disabled={!org || !name.trim() || saveMutation.isPending}
          >
            {saveMutation.isPending ? '保存中...' : '保存'}
          </Button>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
