/**
 * Agent 设置对话框
 * 用于编辑 Agent 的头像、名称、描述和标签
 */
import { useState, useEffect } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Checkbox } from '@/components/ui/checkbox'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { Globe, Link2, Copy, Check, Tag, ChevronDown, X, Plus, Loader2, Sparkles } from 'lucide-react'
import { useAuthStore } from '@/store/auth.store'
import { canManageAgentCategories } from '../utils/agent-category-permission'
import { getAgentShareLink } from '../utils/agent-visibility'
import { copyText } from '@/lib/clipboard'
import type { AgentVisibilityScope } from '../types/agent'
import { AvatarPicker, type AvatarData, DEFAULT_AVATAR } from './avatar-picker'
import { uploadAgentAvatar } from '../api/upload'
import { createAgentTag } from '../api/agent-tag'
import { generateCapability, generateInputGuide } from '../api/agent'
import { toast } from 'sonner'

interface TagOption {
  value: string
  label: string
}

interface CategoryOption {
  value: string
  label: string
  icon?: string
}

const EMPTY_TAG_OPTIONS: TagOption[] = []
const EMPTY_SELECTED_TAGS: number[] = []
const EMPTY_CATEGORY_OPTIONS: CategoryOption[] = []

interface AgentSettingsDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  avatar?: string | null
  name: string
  description?: string | null
  /** 能力声明(多智能体编排时组长按它派活)；提示词变更后编辑页会自动重新生成 */
  capability?: string | null
  openingRemark?: string | null
  /** 输入引导：选中该智能体后输入框的 placeholder（教用户第一条消息发什么） */
  inputGuide?: string | null
  /** 当前系统提示词：手动「生成」能力声明的输入 */
  systemPrompt?: string | null
  isPublic?: boolean
  visibilityScope?: AgentVisibilityScope
  agentUUID?: string | null
  tagOptions?: TagOption[]
  selectedTags?: number[]
  categoryOptions?: CategoryOption[]
  categoryID?: number | null
  displayOrder?: number
  featured?: boolean
  showInWorkbench?: boolean
  onSave: (data: {
    avatar: string
    name: string
    description: string
    capability: string
    openingRemark: string
    inputGuide: string
    isPublic: boolean
    tags: number[]
    visibilityScope: AgentVisibilityScope
    categoryID: number
    displayOrder: number
    featured: boolean
    showInWorkbench: boolean
  }) => void
}

export function AgentSettingsDialog({
  open,
  onOpenChange,
  avatar,
  name,
  description,
  capability,
  openingRemark,
  inputGuide,
  systemPrompt,
  isPublic = false,
  visibilityScope = 'organization',
  agentUUID,
  tagOptions = EMPTY_TAG_OPTIONS,
  selectedTags = EMPTY_SELECTED_TAGS,
  categoryOptions = EMPTY_CATEGORY_OPTIONS,
  categoryID,
  displayOrder = 0,
  featured = false,
  showInWorkbench = true,
  onSave,
}: AgentSettingsDialogProps) {
  const queryClient = useQueryClient()

  // 平台公用档仅超级管理员可设（后端另有二次校验）
  const authorityID = useAuthStore((state) => state.user?.authorityId)
  const isSuperAdmin = authorityID === 888
  const canManageCategories = canManageAgentCategories(authorityID)

  // 本地状态
  const [localAvatar, setLocalAvatar] = useState<AvatarData>(DEFAULT_AVATAR)
  const [localName, setLocalName] = useState('')
  const [localDescription, setLocalDescription] = useState('')
  const [localCapability, setLocalCapability] = useState('')
  const [localOpeningRemark, setLocalOpeningRemark] = useState('')
  const [localInputGuide, setLocalInputGuide] = useState('')
  const [localIsPublic, setLocalIsPublic] = useState(false)
  const [localVisibilityScope, setLocalVisibilityScope] = useState<AgentVisibilityScope>('organization')
  const [localTags, setLocalTags] = useState<number[]>([])
  const [localCategoryID, setLocalCategoryID] = useState('none')
  const [localDisplayOrder, setLocalDisplayOrder] = useState(0)
  const [localFeatured, setLocalFeatured] = useState(false)
  const [localShowInWorkbench, setLocalShowInWorkbench] = useState(true)
  const [localTagOptions, setLocalTagOptions] = useState<TagOption[]>([])
  const [tagPopoverOpen, setTagPopoverOpen] = useState(false)
  const [newTagName, setNewTagName] = useState('')
  const [copied, setCopied] = useState(false)

  // 创建标签的 mutation
  const createTagMutation = useMutation({
    mutationFn: createAgentTag,
    onSuccess: (newTag) => {
      // 添加到本地选项列表
      const newOption: TagOption = {
        value: String(newTag.ID),
        label: newTag.name,
      }
      setLocalTagOptions((prev) => [...prev, newOption])
      // 自动选中新创建的标签
      setLocalTags((prev) => [...prev, newTag.ID])
      setNewTagName('')
      toast.success('标签创建成功')
      // 刷新标签列表
      queryClient.invalidateQueries({ queryKey: ['agentTags'] })
    },
    onError: (error: Error) => {
      toast.error(error?.message || '创建标签失败')
    },
  })

  // 创建新标签
  const handleCreateTag = () => {
    if (!newTagName.trim()) return
    createTagMutation.mutate({
      name: newTagName.trim(),
    })
  }

  // 将 avatar 字符串转换为 AvatarData
  const parseAvatar = (avatarStr?: string | null): AvatarData => {
    if (!avatarStr) return DEFAULT_AVATAR
    // 判断是否为 URL
    if (avatarStr.startsWith('http') || avatarStr.startsWith('/') || avatarStr.length > 10) {
      return { type: 'image', value: avatarStr }
    }
    return { type: 'emoji', value: avatarStr }
  }

  // 初始化表单数据
  useEffect(() => {
    if (open) {
      setLocalAvatar(parseAvatar(avatar))
      setLocalName(name || '')
      setLocalDescription(description || '')
      setLocalCapability(capability || '')
      setLocalOpeningRemark(openingRemark || '')
      setLocalInputGuide(inputGuide || '')
      setLocalIsPublic(isPublic)
      setLocalVisibilityScope(visibilityScope)
      setLocalTags(selectedTags)
      setLocalCategoryID(categoryID ? String(categoryID) : 'none')
      setLocalDisplayOrder(displayOrder)
      setLocalFeatured(featured)
      setLocalShowInWorkbench(showInWorkbench)
      setLocalTagOptions(tagOptions)
      setNewTagName('')
      setCopied(false)
      setTagPopoverOpen(false)
    }
    // 只依赖 open：仅在打开瞬间用当时的 props 初始化本地状态。
    // 弹窗开着时外部 props 变化（如编辑页防抖自动生成能力声明/输入引导返回触发 setValue）
    // 不得整体重置弹窗，否则用户正在输入的简介/开场白会被静默清掉。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open])

  // 手动生成能力声明：用快速模型把系统提示词蒸馏成 1-2 句(编辑提示词后也会自动生成)
  const capabilityMutation = useMutation({
    mutationFn: generateCapability,
    onSuccess: (text) => {
      if (text) setLocalCapability(text)
    },
    onError: (error: Error) => toast.error(error?.message || '生成失败'),
  })

  // 手动生成输入引导：用快速模型按系统提示词写输入框 placeholder（发什么、什么格式、带示例）
  const inputGuideMutation = useMutation({
    mutationFn: generateInputGuide,
    onSuccess: (text) => {
      if (text) setLocalInputGuide(text)
    },
    onError: (error: Error) => toast.error(error?.message || '生成失败'),
  })

  // 处理头像上传
  const handleAvatarUpload = async (file: File): Promise<string> => {
    const url = await uploadAgentAvatar(file)
    return url
  }

  // 处理保存
  const handleSave = () => {
    onSave({
      avatar: localAvatar.value,
      name: localName,
      description: localDescription.trim(),
      capability: localCapability.trim(),
      openingRemark: localOpeningRemark.trim(),
      inputGuide: localInputGuide.trim(),
      isPublic: localIsPublic,
      tags: localTags,
      visibilityScope: localVisibilityScope,
      categoryID: localCategoryID === 'none' ? 0 : Number(localCategoryID),
      displayOrder: localDisplayOrder,
      featured: localFeatured,
      showInWorkbench: localShowInWorkbench,
    })
    onOpenChange(false)
  }

  // 获取已选标签的选项数据
  const selectedTagOptions = localTagOptions.filter((opt) =>
    localTags.includes(Number(opt.value))
  )

  // 获取分享链接（与分享设置弹窗共用同一 helper，避免链接格式双写）
  const getShareLink = () => getAgentShareLink(agentUUID ?? '')

  // 复制分享链接
  const handleCopyLink = async () => {
    const link = getShareLink()
    if (link) {
      if (await copyText(link)) {
        setCopied(true)
        toast.success('链接已复制到剪贴板')
        setTimeout(() => setCopied(false), 2000)
      } else {
        toast.error('复制失败，请手动复制')
      }
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[85vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-[480px]">
        <DialogHeader className="border-b px-6 pb-4 pt-6">
          <DialogTitle>Agent 设置</DialogTitle>
          <DialogDescription>
            修改 Agent 的基本信息
          </DialogDescription>
        </DialogHeader>

        <div className="min-h-0 flex-1 overflow-y-auto px-6">
        <div className="grid gap-6 py-5">
          {/* 头像选择 */}
          <div className="flex flex-col items-center gap-3">
            <AvatarPicker
              value={localAvatar}
              onChange={setLocalAvatar}
              onUpload={handleAvatarUpload}
              size="lg"
            />
            <span className="text-xs text-muted-foreground">
              点击选择头像
            </span>
          </div>

          {/* 名称 */}
          <div className="grid gap-2">
            <Label htmlFor="settings-name">
              名称 <span className="text-destructive">*</span>
            </Label>
            <Input
              id="settings-name"
              placeholder="给你的 Agent 起个名字"
              value={localName}
              onChange={(e) => setLocalName(e.target.value)}
              maxLength={50}
            />
          </div>

          {/* 描述 */}
          <div className="grid gap-2">
            <Label htmlFor="settings-description">描述</Label>
            <Textarea
              id="settings-description"
              placeholder="简单介绍这个 Agent 是做什么的、适合谁用"
              value={localDescription}
              onChange={(e) => setLocalDescription(e.target.value)}
              maxLength={200}
              rows={3}
              className="resize-none"
            />
            <p className="text-xs text-muted-foreground text-right">
              {localDescription.length}/200
            </p>
          </div>

          {/* 开场白：新会话首屏由智能体先说的一段话（仅展示，不入库、不进模型上下文）。
              有它就不必再在入口页替用户自动发一条消息——那样既抢话，运营也改不了。 */}
          <div className="grid gap-2">
            <Label htmlFor="settings-opening">开场白</Label>
            <Textarea
              id="settings-opening"
              placeholder="新会话第一屏由它先开口：能帮用户做什么、需要用户给什么。支持 Markdown；留空则不显示"
              value={localOpeningRemark}
              onChange={(e) => setLocalOpeningRemark(e.target.value)}
              rows={4}
              className="resize-none"
            />
            <p className="text-xs text-muted-foreground">仅展示给用户，不会进入模型上下文</p>
          </div>

          {/* 输入引导：选中该智能体后输入框的 placeholder，教用户第一条消息发什么 */}
          <div className="grid gap-2">
            <div className="flex items-center justify-between">
              <Label htmlFor="settings-input-guide">输入引导</Label>
              <button
                type="button"
                onClick={() =>
                  (systemPrompt || '').trim() &&
                  inputGuideMutation.mutate({
                    systemPrompt: (systemPrompt || '').trim(),
                    name: localName.trim(),
                    description: localDescription.trim(),
                  })
                }
                disabled={inputGuideMutation.isPending || !(systemPrompt || '').trim()}
                className="flex h-6 items-center gap-1 rounded-md px-2 text-xs text-primary hover:bg-primary/10 transition-colors disabled:opacity-50"
              >
                {inputGuideMutation.isPending ? (
                  <Loader2 className="h-3 w-3 animate-spin" />
                ) : (
                  <Sparkles className="h-3 w-3" />
                )}
                生成
              </button>
            </div>
            <Textarea
              id="settings-input-guide"
              placeholder="选中该智能体后输入框的提示文案，如：发我岗位名称+团队情况+招聘目标，如「招一名抖音投手，3人团队」"
              value={localInputGuide}
              onChange={(e) => setLocalInputGuide(e.target.value)}
              rows={2}
              className="resize-none"
            />
            <p className="text-xs text-muted-foreground">显示在聊天输入框里，教用户第一条消息发什么；留空则用通用占位文案</p>
          </div>

          {/* 能力声明：组长按它派活；提示词修改后编辑页会自动重新生成，这里可手动改/重新生成 */}
          <div className="grid gap-2">
            <div className="flex items-center justify-between">
              <Label htmlFor="settings-capability">能力声明</Label>
              <button
                type="button"
                onClick={() => (systemPrompt || '').trim() && capabilityMutation.mutate((systemPrompt || '').trim())}
                disabled={capabilityMutation.isPending || !(systemPrompt || '').trim()}
                className="flex h-6 items-center gap-1 rounded-md px-2 text-xs text-primary hover:bg-primary/10 transition-colors disabled:opacity-50"
              >
                {capabilityMutation.isPending ? (
                  <Loader2 className="h-3 w-3 animate-spin" />
                ) : (
                  <Sparkles className="h-3 w-3" />
                )}
                生成
              </button>
            </div>
            <Textarea
              id="settings-capability"
              placeholder="这个助理擅长什么、什么任务该派给它（多智能体编排时组长按此分派）"
              value={localCapability}
              onChange={(e) => setLocalCapability(e.target.value)}
              rows={3}
              className="resize-none"
            />
            <p className="text-xs text-muted-foreground">
              留空则用系统提示词摘要代替；提示词修改后会自动重新生成
            </p>
          </div>

          {canManageCategories && (
            <div className="grid gap-4 rounded-lg border p-4">
              <div>
                <Label className="text-base">智能体分类</Label>
                <p className="mt-1 text-xs text-muted-foreground">
                  将智能体归入一级分类，标签用于继续筛选能力和场景。
                </p>
              </div>
              <div className="grid gap-2">
                <Label>一级分类</Label>
                <Select value={localCategoryID} onValueChange={setLocalCategoryID}>
                  <SelectTrigger>
                    <SelectValue placeholder="选择分类" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">其他智能体</SelectItem>
                    {categoryOptions.map((category) => (
                      <SelectItem key={category.value} value={category.value}>
                        {category.icon ? `${category.icon} ` : ''}{category.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              {isSuperAdmin && (
                <>
                  <div className="border-t pt-4">
                    <Label className="text-base">平台展示设置</Label>
                    <p className="mt-1 text-xs text-muted-foreground">以下设置仅由超级管理员维护。</p>
                  </div>
                  <div className="grid gap-2">
                    <Label htmlFor="settings-display-order">分类内排序</Label>
                    <Input
                      id="settings-display-order"
                      type="number"
                      value={localDisplayOrder}
                      onChange={(event) => setLocalDisplayOrder(Number(event.target.value) || 0)}
                    />
                    <p className="text-xs text-muted-foreground">数字越小越靠前，推荐智能体始终优先。</p>
                  </div>
                  <div className="flex items-center justify-between gap-4">
                    <div>
                      <Label htmlFor="settings-workbench">在对话首页展示</Label>
                      <p className="text-xs text-muted-foreground">关闭后仍保留智能体和原有可见性。</p>
                    </div>
                    <Switch
                      id="settings-workbench"
                      checked={localShowInWorkbench}
                      onCheckedChange={setLocalShowInWorkbench}
                    />
                  </div>
                  <div className="flex items-center justify-between gap-4">
                    <div>
                      <Label htmlFor="settings-featured">设为推荐</Label>
                      <p className="text-xs text-muted-foreground">推荐项会排在所属分类前面。</p>
                    </div>
                    <Switch
                      id="settings-featured"
                      checked={localFeatured}
                      onCheckedChange={setLocalFeatured}
                    />
                  </div>
                </>
              )}
            </div>
          )}

          {/* 标签选择 */}
          <div className="grid gap-2">
            <Label className="flex items-center gap-2">
              <Tag className="h-4 w-4" />
              标签
            </Label>
            <Popover open={tagPopoverOpen} onOpenChange={setTagPopoverOpen}>
              <PopoverTrigger asChild>
                <Button
                  variant="outline"
                  className="w-full justify-between h-auto min-h-10 py-2"
                >
                  {selectedTagOptions.length > 0 ? (
                    <div className="flex flex-wrap gap-1">
                      {selectedTagOptions.map((tag) => (
                        <span
                          key={tag.value}
                          className="inline-flex items-center gap-1 rounded-md border border-dashed bg-muted/50 px-2 py-0.5 text-xs text-muted-foreground"
                        >
                          <Tag className="h-3 w-3" />
                          {tag.label}
                          <button
                            className="ml-0.5 rounded-full p-0.5 hover:bg-muted-foreground/20"
                            onClick={(e) => {
                              e.stopPropagation()
                              setLocalTags(localTags.filter((id) => id !== Number(tag.value)))
                            }}
                          >
                            <X className="h-3 w-3" />
                          </button>
                        </span>
                      ))}
                    </div>
                  ) : (
                    <span className="text-muted-foreground">选择或创建标签</span>
                  )}
                  <ChevronDown className="h-4 w-4 opacity-50 flex-shrink-0 ml-2" />
                </Button>
              </PopoverTrigger>
              <PopoverContent className="w-[var(--radix-popover-trigger-width)] p-0" align="start">
                {/* 创建新标签 */}
                <div className="p-2 border-b">
                  <div className="flex gap-2">
                    <Input
                      placeholder="输入标签名称..."
                      value={newTagName}
                      onChange={(e) => setNewTagName(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          e.preventDefault()
                          handleCreateTag()
                        }
                      }}
                      className="h-8 text-sm"
                    />
                    <Button
                      size="sm"
                      className="h-8 px-2"
                      onClick={handleCreateTag}
                      disabled={!newTagName.trim() || createTagMutation.isPending}
                    >
                      {createTagMutation.isPending ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <Plus className="h-4 w-4" />
                      )}
                    </Button>
                  </div>
                </div>

                {/* 已有标签列表 */}
                <ScrollArea className="max-h-[200px]">
                  <div className="p-2 space-y-1">
                    {localTagOptions.length > 0 ? (
                      localTagOptions.map((tag) => (
                        <label
                          key={tag.value}
                          className="flex items-center gap-2 px-2 py-1.5 rounded-md hover:bg-muted cursor-pointer"
                        >
                          <Checkbox
                            checked={localTags.includes(Number(tag.value))}
                            onCheckedChange={(checked) => {
                              if (checked) {
                                setLocalTags([...localTags, Number(tag.value)])
                              } else {
                                setLocalTags(localTags.filter((id) => id !== Number(tag.value)))
                              }
                            }}
                          />
                          <Tag className="h-3 w-3 text-muted-foreground flex-shrink-0" />
                          <span className="text-sm truncate">{tag.label}</span>
                        </label>
                      ))
                    ) : (
                      <p className="text-sm text-muted-foreground text-center py-2">
                        暂无标签，请在上方创建
                      </p>
                    )}
                  </div>
                </ScrollArea>
              </PopoverContent>
            </Popover>
          </div>

          {/* 公开访问开关 */}
          <div className="rounded-lg border p-4 space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <Globe className="h-5 w-5 text-muted-foreground" />
                <div>
                  <Label htmlFor="public-access" className="text-base font-medium">
                    公开访问
                  </Label>
                  <p className="text-sm text-muted-foreground">
                    允许匿名用户通过分享链接访问此 Agent
                  </p>
                </div>
              </div>
              <Switch
                id="public-access"
                checked={localIsPublic}
                onCheckedChange={setLocalIsPublic}
              />
            </div>

            <div className="grid gap-2">
              <Label>资源可见范围</Label>
              <Select
                value={localVisibilityScope}
                onValueChange={(value) => setLocalVisibilityScope(value as AgentVisibilityScope)}
                disabled={!isSuperAdmin && localVisibilityScope === 'platform'}
              >
                <SelectTrigger>
                  <SelectValue placeholder="选择可见范围" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="organization">组织内可见</SelectItem>
                  <SelectItem value="private">仅创建者可见</SelectItem>
                  {/* 平台公用仅超管可设；非超管打开已是 platform 的 Agent 时只读展示 */}
                  {(isSuperAdmin || localVisibilityScope === 'platform') && (
                    <SelectItem value="platform" disabled={!isSuperAdmin}>
                      平台公用（所有组织可见）
                    </SelectItem>
                  )}
                </SelectContent>
              </Select>
              <p className="text-xs text-muted-foreground">
                {!isSuperAdmin && localVisibilityScope === 'platform'
                  ? '该 Agent 已由平台管理员设为平台公用，仅超级管理员可修改可见范围。'
                  : '组织内可见适合共享型 Agent，仅创建者可见适合个人调试和草稿。'}
              </p>
            </div>

            {/* 分享链接（仅在开启公开访问且有 UUID 时显示） */}
            {localIsPublic && agentUUID && (
              <div className="flex items-center gap-2 pt-2 border-t">
                <Link2 className="h-4 w-4 text-muted-foreground flex-shrink-0" />
                <Input
                  readOnly
                  value={getShareLink()}
                  className="text-xs h-8 bg-muted"
                />
                <Button
                  variant="outline"
                  size="sm"
                  className="flex-shrink-0 h-8"
                  onClick={handleCopyLink}
                >
                  {copied ? (
                    <Check className="h-4 w-4 text-green-500" />
                  ) : (
                    <Copy className="h-4 w-4" />
                  )}
                </Button>
              </div>
            )}
          </div>
        </div>
        </div>

        <DialogFooter className="border-t px-6 py-4">
          <Button
            variant="outline"
            onClick={() => onOpenChange(false)}
          >
            取消
          </Button>
          <Button
            onClick={handleSave}
            disabled={!localName.trim()}
          >
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
