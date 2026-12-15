import { useEffect, useMemo, useState } from 'react'
import { saveAs } from 'file-saver'
import { Check, Download, Eye, FilePenLine, LockKeyhole, Trash2, Users } from 'lucide-react'
import { toast } from 'sonner'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Textarea } from '@/components/ui/textarea'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { exportAnnotations } from '../api'
import {
  useCreatePromptVersion,
  useCreateWorkspaceAgent,
  useDeletionRequests,
  useProfileAccess,
  usePromptVersionAction,
  usePromptVersions,
  usePublishedSession,
  useRequestProfileDeletion,
  useReviewProfileDeletion,
  useSaveProfileAccess,
  useSourceAgents,
  useStartPromptGray,
  useUpdatePromptVersion,
  useVersionFeedback,
  useWorkspaceOrgMembers,
} from '../hooks'
import type { ProfileVisibility, PromptVersion, WorkspaceAgent } from '../types'

const toggleID = (values: number[], id: number, checked: boolean) =>
  checked ? Array.from(new Set([...values, id])) : values.filter((value) => value !== id)

export function CreateWorkspaceAgentDialog({
  open,
  onOpenChange,
  orgID,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  orgID: number
  onCreated?: (profileID: number) => void
}) {
  const agentsQuery = useSourceAgents(open)
  const membersQuery = useWorkspaceOrgMembers(orgID, open)
  const mutation = useCreateWorkspaceAgent()
  const [sourceAgentUUID, setSourceAgentUUID] = useState('')
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [promptContent, setPromptContent] = useState('')
  const [visibilityScope, setVisibilityScope] = useState<ProfileVisibility>('all')
  const [userIDs, setUserIDs] = useState<number[]>([])
  const [submitAttempted, setSubmitAttempted] = useState(false)
  const sourceAgents = useMemo(() => agentsQuery.data ?? [], [agentsQuery.data])
  const members = useMemo(
    () =>
      (membersQuery.data?.list ?? []).flatMap((member) =>
        member.user
          ? [{ ID: member.user_id, name: member.user.nickName || `员工 ${member.user_id}` }]
          : []
      ),
    [membersQuery.data]
  )

  useEffect(() => {
    if (!open || sourceAgentUUID || sourceAgents.length !== 1) return
    const onlySource = sourceAgents[0]
    if (onlySource?.uuid) setSourceAgentUUID(onlySource.uuid)
  }, [open, sourceAgentUUID, sourceAgents])

  useEffect(() => {
    const source = sourceAgents.find((agent) => agent.uuid === sourceAgentUUID)
    if (!source) return
    setName(source.name ? `${source.name}·批注版` : '新批注式智能体')
    setDescription(source.description ?? '')
  }, [sourceAgentUUID, sourceAgents])

  const submit = () => {
    setSubmitAttempted(true)
    if (
      !sourceAgentUUID ||
      !name.trim() ||
      !promptContent.trim() ||
      (visibilityScope === 'selected' && userIDs.length === 0)
    ) {
      return
    }
    mutation.mutate(
      {
        sourceAgentUUID,
        name: name.trim(),
        description: description.trim(),
        promptContent: promptContent.trim(),
        visibilityScope,
        orgNodeID: orgID,
        userIDs,
      },
      {
        onSuccess: (result) => {
          onCreated?.(result.profileID)
          onOpenChange(false)
          setSourceAgentUUID('')
          setName('')
          setDescription('')
          setPromptContent('')
          setVisibilityScope('all')
          setUserIDs([])
          setSubmitAttempted(false)
        },
      }
    )
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[680px] sm:max-w-[680px]">
        <SheetHeader>
          <SheetTitle>创建批注式智能体</SheetTitle>
          <SheetDescription>
            每个人都可以创建。只复用来源智能体的模型和工具能力，不读取它的提示词；请为新智能体编写独立提示词。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-5 px-4 py-4">
          {agentsQuery.isError && (
            <Alert>
              <AlertDescription className="flex items-center justify-between gap-3">
                <span>可复用智能体读取失败，请重试。</span>
                <Button variant="outline" size="sm" onClick={() => agentsQuery.refetch()}>
                  重试
                </Button>
              </AlertDescription>
            </Alert>
          )}
          <div className="space-y-2">
            <Label htmlFor="annotation-agent-source">运行能力来源（必选）</Label>
            <Select
              value={sourceAgentUUID}
              onValueChange={setSourceAgentUUID}
              disabled={agentsQuery.isLoading || agentsQuery.isError}
            >
              <SelectTrigger
                id="annotation-agent-source"
                aria-label="运行能力来源"
                aria-invalid={submitAttempted && !sourceAgentUUID}
              >
                <SelectValue placeholder="选择一个现有智能体" />
              </SelectTrigger>
              <SelectContent>
                {sourceAgents
                  .filter((agent) => agent.uuid)
                  .map((agent) => (
                    <SelectItem key={agent.uuid!} value={agent.uuid!}>
                      {agent.name || '未命名智能体'}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
            {!agentsQuery.isLoading && !agentsQuery.isError && sourceAgents.length === 0 && (
              <p className="text-xs text-muted-foreground">
                当前没有可复用的智能体，请先在智能体中心创建并配置模型。
              </p>
            )}
            {submitAttempted && !sourceAgentUUID && sourceAgents.length > 0 && (
              <p className="text-xs text-destructive">请选择运行能力来源</p>
            )}
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="annotation-agent-name">名称</Label>
              <Input
                id="annotation-agent-name"
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="例：客服回复助手"
                aria-invalid={submitAttempted && !name.trim()}
              />
              {submitAttempted && !name.trim() && (
                <p className="text-xs text-destructive">请输入名称</p>
              )}
            </div>
            <div className="space-y-2">
              <Label htmlFor="annotation-agent-description">简介</Label>
              <Input
                id="annotation-agent-description"
                value={description}
                onChange={(event) => setDescription(event.target.value)}
                placeholder="说明它解决什么问题"
              />
            </div>
          </div>
          <div className="space-y-2">
            <Label htmlFor="annotation-agent-prompt">初始提示词·v1</Label>
            <Textarea
              id="annotation-agent-prompt"
              value={promptContent}
              onChange={(event) => setPromptContent(event.target.value)}
              rows={10}
              placeholder="输入你为这个智能体编写的系统提示词"
              aria-invalid={submitAttempted && !promptContent.trim()}
            />
            {submitAttempted && !promptContent.trim() && (
              <p className="text-xs text-destructive">请输入初始提示词</p>
            )}
          </div>
          <div className="space-y-3">
            <Label>默认使用范围</Label>
            <RadioGroup
              value={visibilityScope}
              onValueChange={(value) => setVisibilityScope(value as ProfileVisibility)}
              className="grid gap-3 sm:grid-cols-2"
            >
              <label className="flex cursor-pointer gap-3 rounded-xl border p-4">
                <RadioGroupItem value="all" />
                <span>
                  <span className="block text-sm font-medium">当前组织全员</span>
                  <span className="text-xs text-muted-foreground">默认选项，创建后可再调整</span>
                </span>
              </label>
              <label className="flex cursor-pointer gap-3 rounded-xl border p-4">
                <RadioGroupItem value="selected" />
                <span>
                  <span className="block text-sm font-medium">指定成员</span>
                  <span className="text-xs text-muted-foreground">只让勾选的人看到和使用</span>
                </span>
              </label>
            </RadioGroup>
            {visibilityScope === 'selected' && (
              <>
                {membersQuery.isError && (
                  <Alert>
                    <AlertDescription>组织成员读取失败，暂时不能按成员创建。</AlertDescription>
                  </Alert>
                )}
                <div className="grid max-h-44 gap-2 overflow-y-auto rounded-xl border p-3 sm:grid-cols-2">
                  {members.map((member) => (
                    <label
                      key={member.ID}
                      className="flex items-center gap-2 rounded-lg p-2 text-sm hover:bg-muted/60"
                    >
                      <Checkbox
                        checked={userIDs.includes(member.ID)}
                        onCheckedChange={(checked) =>
                          setUserIDs((current) => toggleID(current, member.ID, checked === true))
                        }
                      />
                      {member.name}
                    </label>
                  ))}
                </div>
                {submitAttempted && userIDs.length === 0 && !membersQuery.isError && (
                  <p className="text-xs text-destructive">请至少选择一名成员</p>
                )}
              </>
            )}
          </div>
        </div>
        <SheetFooter className="border-t">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            onClick={submit}
            disabled={
              mutation.isPending ||
              agentsQuery.isError ||
              sourceAgents.length === 0 ||
              (visibilityScope === 'selected' && membersQuery.isError) ||
              (visibilityScope === 'selected' && membersQuery.isLoading)
            }
          >
            {mutation.isPending ? '创建中…' : '创建并进入对话'}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

export function ProfileAccessDialog({
  agent,
  open,
  onOpenChange,
  orgID,
  currentUserID,
}: {
  agent?: WorkspaceAgent
  open: boolean
  onOpenChange: (open: boolean) => void
  orgID: number
  currentUserID?: number
}) {
  const accessQuery = useProfileAccess(agent?.profileID, orgID, open && Boolean(agent?.canManage))
  const membersQuery = useWorkspaceOrgMembers(orgID, open)
  const saveMutation = useSaveProfileAccess(agent?.profileID, orgID)
  const deletionMutation = useRequestProfileDeletion()
  const [visibilityScope, setVisibilityScope] = useState<ProfileVisibility>('all')
  const [userIDs, setUserIDs] = useState<number[]>([])
  const [deleteReason, setDeleteReason] = useState('')
  const members = useMemo(
    () =>
      (membersQuery.data?.list ?? []).flatMap((member) =>
        member.user
          ? [{ ID: member.user_id, name: member.user.nickName || `员工 ${member.user_id}` }]
          : []
      ),
    [membersQuery.data]
  )
  useEffect(() => {
    if (!accessQuery.data) return
    setVisibilityScope(accessQuery.data.visibilityScope)
    setUserIDs(accessQuery.data.userIDs ?? [])
  }, [accessQuery.data])
  const isCreator = Boolean(agent && currentUserID === agent.createdBy)

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>权限管理</DialogTitle>
          <DialogDescription>
            {agent?.name}的使用范围。创建者和管理员始终可以管理。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-4">
          {accessQuery.isError && (
            <Alert>
              <AlertDescription className="flex items-center justify-between gap-3">
                <span>当前使用范围读取失败，为避免误改，已暂停保存。</span>
                <Button variant="outline" size="sm" onClick={() => accessQuery.refetch()}>
                  重试
                </Button>
              </AlertDescription>
            </Alert>
          )}
          <RadioGroup
            value={visibilityScope}
            onValueChange={(value) => setVisibilityScope(value as ProfileVisibility)}
            className="grid gap-3 sm:grid-cols-2"
            disabled={accessQuery.isLoading || accessQuery.isError}
          >
            <label className="flex cursor-pointer gap-3 rounded-xl border p-4">
              <RadioGroupItem value="all" />
              <span>
                <Users className="mb-1 h-4 w-4" />
                <span className="block text-sm font-medium">全员可用</span>
              </span>
            </label>
            <label className="flex cursor-pointer gap-3 rounded-xl border p-4">
              <RadioGroupItem value="selected" />
              <span>
                <LockKeyhole className="mb-1 h-4 w-4" />
                <span className="block text-sm font-medium">指定成员</span>
              </span>
            </label>
          </RadioGroup>
          {visibilityScope === 'selected' && (
            <>
              {membersQuery.isError && (
                <Alert>
                  <AlertDescription>组织成员读取失败，暂时不能更新指定成员。</AlertDescription>
                </Alert>
              )}
              <div className="grid max-h-60 gap-1 overflow-y-auto rounded-xl border p-3 sm:grid-cols-2">
                {members.map((member) => (
                  <label
                    key={member.ID}
                    className="flex items-center gap-2 rounded-lg p-2 text-sm hover:bg-muted/60"
                  >
                    <Checkbox
                      checked={userIDs.includes(member.ID)}
                      onCheckedChange={(checked) =>
                        setUserIDs((current) => toggleID(current, member.ID, checked === true))
                      }
                    />
                    {member.name}
                  </label>
                ))}
              </div>
            </>
          )}
          <Button
            className="w-full"
            onClick={() => saveMutation.mutate({ visibilityScope, userIDs })}
            disabled={
              saveMutation.isPending ||
              accessQuery.isLoading ||
              accessQuery.isError ||
              !accessQuery.data ||
              (visibilityScope === 'selected' && (membersQuery.isError || userIDs.length === 0))
            }
          >
            <Check className="mr-2 h-4 w-4" />
            保存使用范围
          </Button>
          {isCreator && (
            <div className="space-y-3 border-t pt-5">
              <div>
                <div className="text-sm font-medium">申请删除</div>
                <div className="text-xs text-muted-foreground">
                  不会立即删除，必须由超级管理员审核。历史批注和审计记录会保留。
                </div>
              </div>
              {agent?.pendingDeletion ? (
                <Alert>
                  <AlertDescription>已提交删除申请，正在等待审核。</AlertDescription>
                </Alert>
              ) : (
                <div className="flex gap-2">
                  <Input
                    value={deleteReason}
                    onChange={(event) => setDeleteReason(event.target.value)}
                    placeholder="填写删除原因"
                  />
                  <Button
                    variant="destructive"
                    disabled={!deleteReason.trim() || deletionMutation.isPending}
                    onClick={() =>
                      agent &&
                      deletionMutation.mutate({
                        profileID: agent.profileID,
                        reason: deleteReason.trim(),
                      })
                    }
                  >
                    <Trash2 className="mr-2 h-4 w-4" />
                    提交
                  </Button>
                </div>
              )}
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}

const statusLabel: Record<PromptVersion['status'], string> = {
  draft: '草稿',
  gray: '灰度中',
  stable: '正式',
  retired: '已停用',
}

export function PromptVersionsSheet({
  agent,
  open,
  onOpenChange,
  orgID,
}: {
  agent?: WorkspaceAgent
  open: boolean
  onOpenChange: (open: boolean) => void
  orgID: number
}) {
  const versionsQuery = usePromptVersions(agent?.profileID, open && Boolean(agent?.canManage))
  const membersQuery = useWorkspaceOrgMembers(orgID, open)
  const accessQuery = useProfileAccess(agent?.profileID, orgID, open && Boolean(agent?.canManage))
  const createMutation = useCreatePromptVersion(agent?.profileID)
  const updateMutation = useUpdatePromptVersion(agent?.profileID)
  const grayMutation = useStartPromptGray(agent?.profileID, orgID)
  const actionMutation = usePromptVersionAction(agent?.profileID)
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const versions = useMemo(() => versionsQuery.data ?? [], [versionsQuery.data])
  const members = useMemo(() => {
    const allowed = new Set(accessQuery.data?.userIDs ?? [])
    return (membersQuery.data?.list ?? []).flatMap((member) =>
      member.user &&
      (accessQuery.data?.visibilityScope !== 'selected' || allowed.has(member.user_id))
        ? [{ ID: member.user_id, name: member.user.nickName || `员工 ${member.user_id}` }]
        : []
    )
  }, [accessQuery.data, membersQuery.data])
  const [selectedID, setSelectedID] = useState<number | undefined>()
  const [promptContent, setPromptContent] = useState('')
  const [changeReason, setChangeReason] = useState('')
  const [grayUserIDs, setGrayUserIDs] = useState<number[]>([])
  const selected = versions.find((version) => version.ID === selectedID)
  const hasUnsavedPrompt = Boolean(
    selected?.status === 'draft' && promptContent.trim() !== selected.promptContent
  )
  useEffect(() => {
    if (!open || versions.length === 0) return
    setSelectedID((current) =>
      current && versions.some((version) => version.ID === current)
        ? current
        : (versions.find((version) => version.status === 'stable') ?? versions[0]).ID
    )
  }, [open, versions])
  useEffect(() => {
    if (!selected) return
    setPromptContent(selected.promptContent)
    setChangeReason(selected.changeReason ?? '')
    setGrayUserIDs([])
  }, [selected])
  const save = () => {
    if (!selected || !promptContent.trim()) return
    if (selected.status === 'draft')
      updateMutation.mutate({
        ID: selected.ID,
        promptContent: promptContent.trim(),
        changeReason: changeReason.trim(),
      })
    else
      createMutation.mutate({
        parentVersionID: selected.ID,
        promptContent: promptContent.trim(),
        changeReason: changeReason.trim() || `基于v${selected.versionNo}人工迭代`,
      })
  }
  const act = async (action: 'publish' | 'stop-gray' | 'rollback') => {
    if (!selected) return
    const allowed = await confirm({
      title:
        action === 'publish'
          ? `发布v${selected.versionNo}？`
          : action === 'rollback'
            ? `回滚到v${selected.versionNo}？`
            : `停止v${selected.versionNo}灰度？`,
      description:
        action === 'publish'
          ? '发布后，新对话将使用这个版本；已有对话仍保持原版本。'
          : action === 'rollback'
            ? '回滚只改变新对话使用的版本，已有对话不变。'
            : '停止后该灰度版本会停用，新对话回到当前正式版本。',
      confirmText: action === 'publish' ? '确认发布' : '确认执行',
      variant: action === 'publish' ? 'default' : 'destructive',
    })
    if (allowed)
      actionMutation.mutate({ action, versionID: selected.ID, reason: changeReason.trim() })
  }
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[680px] sm:max-w-[680px]">
        <SheetHeader>
          <SheetTitle>提示词版本</SheetTitle>
          <SheetDescription>
            由你们人工判断并迭代；新对话绑定当时版本，旧对话不会漂移。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-5 px-4 py-4">
          {versionsQuery.isError && (
            <Alert>
              <AlertDescription className="flex items-center justify-between gap-3">
                <span>提示词版本读取失败。</span>
                <Button variant="outline" size="sm" onClick={() => versionsQuery.refetch()}>
                  重试
                </Button>
              </AlertDescription>
            </Alert>
          )}
          <div className="flex gap-2 overflow-x-auto pb-1">
            {versions.map((version) => (
              <Button
                key={version.ID}
                type="button"
                variant={selectedID === version.ID ? 'secondary' : 'outline'}
                size="sm"
                onClick={() => setSelectedID(version.ID)}
              >
                v{version.versionNo}
                <span className="ml-1 opacity-70">·{statusLabel[version.status]}</span>
              </Button>
            ))}
          </div>
          {selected ? (
            <>
              <div className="flex items-center gap-2">
                <Badge variant={selected.status === 'stable' ? 'default' : 'secondary'}>
                  v{selected.versionNo}·{statusLabel[selected.status]}
                </Badge>
                {selected.status !== 'draft' && (
                  <span className="text-xs text-muted-foreground">
                    保存时会新建草稿，不改写本版本
                  </span>
                )}
              </div>
              <Textarea
                value={promptContent}
                onChange={(event) => setPromptContent(event.target.value)}
                rows={20}
                className="font-mono text-sm"
              />
              <Input
                value={changeReason}
                onChange={(event) => setChangeReason(event.target.value)}
                placeholder="这次修改解决什么问题（选填）"
              />
              <Button
                className="w-full"
                onClick={save}
                disabled={
                  createMutation.isPending || updateMutation.isPending || !promptContent.trim()
                }
              >
                <FilePenLine className="mr-2 h-4 w-4" />
                {selected.status === 'draft' ? '保存草稿' : `基于v${selected.versionNo}新建草稿`}
              </Button>
              {selected.status === 'draft' && (
                <div className="space-y-3 rounded-xl border p-4">
                  <div>
                    <div className="text-sm font-medium">选择灰度成员</div>
                    <div className="text-xs text-muted-foreground">
                      先让少量成员用真实对话验证，再由人决定是否发布。
                    </div>
                  </div>
                  {(membersQuery.isError || accessQuery.isError) && (
                    <Alert>
                      <AlertDescription>灰度成员范围读取失败，暂时不能开始灰度。</AlertDescription>
                    </Alert>
                  )}
                  <div className="grid max-h-40 gap-1 overflow-y-auto sm:grid-cols-2">
                    {members.map((member) => (
                      <label
                        key={member.ID}
                        className="flex items-center gap-2 rounded-lg p-2 text-sm hover:bg-muted/60"
                      >
                        <Checkbox
                          checked={grayUserIDs.includes(member.ID)}
                          onCheckedChange={(checked) =>
                            setGrayUserIDs((current) =>
                              toggleID(current, member.ID, checked === true)
                            )
                          }
                        />
                        {member.name}
                      </label>
                    ))}
                  </div>
                  <Button
                    variant="outline"
                    className="w-full"
                    disabled={
                      grayMutation.isPending ||
                      grayUserIDs.length === 0 ||
                      hasUnsavedPrompt ||
                      membersQuery.isError ||
                      accessQuery.isError
                    }
                    onClick={() =>
                      grayMutation.mutate({
                        versionID: selected.ID,
                        userIDs: grayUserIDs,
                        reason: changeReason.trim(),
                      })
                    }
                  >
                    {hasUnsavedPrompt ? '请先保存草稿' : '开始灰度'}
                  </Button>
                </div>
              )}
              {selected.status === 'gray' && (
                <div className="grid gap-2 sm:grid-cols-2">
                  <Button onClick={() => act('publish')} disabled={actionMutation.isPending}>
                    发布为正式版本
                  </Button>
                  <Button
                    variant="destructive"
                    onClick={() => act('stop-gray')}
                    disabled={actionMutation.isPending}
                  >
                    停止灰度
                  </Button>
                </div>
              )}
              {selected.status === 'retired' && (
                <Button
                  variant="outline"
                  className="w-full"
                  onClick={() => act('rollback')}
                  disabled={actionMutation.isPending}
                >
                  回滚到这个版本
                </Button>
              )}
            </>
          ) : versionsQuery.isLoading ? (
            <div className="text-sm text-muted-foreground">正在读取提示词版本…</div>
          ) : !versionsQuery.isError ? (
            <div className="text-sm text-muted-foreground">还没有提示词版本。</div>
          ) : null}
        </div>
        <ConfirmDialog />
      </SheetContent>
    </Sheet>
  )
}

export function VersionFeedbackSheet({
  agent,
  versionID,
  versionNo,
  open,
  onOpenChange,
}: {
  agent?: WorkspaceAgent
  versionID?: number
  versionNo?: number
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const query = useVersionFeedback(agent?.profileID, versionID, open)
  const [exportScope, setExportScope] = useState<'turn' | 'full'>('turn')
  const [exporting, setExporting] = useState(false)
  const [publishedSessionID, setPublishedSessionID] = useState<string>()
  const download = async (format: 'excel' | 'json') => {
    if (!agent || !versionID) return
    setExporting(true)
    try {
      const blob = await exportAnnotations({
        profileID: agent.profileID,
        versionID,
        page: 1,
        pageSize: 100,
        format,
        scope: exportScope,
      })
      saveAs(blob, `${agent.name}-v${versionNo ?? ''}-批注.${format === 'excel' ? 'xlsx' : 'json'}`)
      toast.success('批注已导出')
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '导出失败')
    } finally {
      setExporting(false)
    }
  }
  return (
    <>
      <Sheet open={open} onOpenChange={onOpenChange}>
        <SheetContent className="w-full overflow-y-auto sm:w-[560px] sm:max-w-[560px]">
          <SheetHeader>
            <SheetTitle>同版本反馈</SheetTitle>
            <SheetDescription>
              {agent ? `${agent.name}·v${versionNo ?? '—'}` : ''}
              。批注意见对当前成员可见；只有对话创建者选择公开后，才显示对应问题和回复。
            </SheetDescription>
          </SheetHeader>
          <div className="space-y-3 px-4 py-4">
            {agent?.canManageFeedback && (
              <div className="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/20 p-3">
                <Select
                  value={exportScope}
                  onValueChange={(value) => setExportScope(value as 'turn' | 'full')}
                >
                  <SelectTrigger className="w-[170px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="turn">批注+对应一轮</SelectItem>
                    <SelectItem value="full">批注+所在全对话</SelectItem>
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={exporting}
                  onClick={() => download('excel')}
                >
                  <Download className="mr-1.5 h-4 w-4" />
                  Excel
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={exporting}
                  onClick={() => download('json')}
                >
                  <Download className="mr-1.5 h-4 w-4" />
                  JSON
                </Button>
              </div>
            )}
            {query.isLoading && <div className="text-sm text-muted-foreground">正在读取反馈…</div>}
            {query.isError && (
              <Alert>
                <AlertDescription className="flex items-center justify-between gap-3">
                  <span>同版本反馈读取失败。</span>
                  <Button variant="outline" size="sm" onClick={() => query.refetch()}>
                    重试
                  </Button>
                </AlertDescription>
              </Alert>
            )}
            {!query.isLoading && !query.isError && (query.data?.list.length ?? 0) === 0 && (
              <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
                这个版本还没有员工主动提交的批注。
              </div>
            )}
            {query.data?.list.map((item) => (
              <div key={item.ID} className="rounded-xl border p-4">
                <div className="mb-2 flex items-center justify-between">
                  <div>
                    <div className="text-sm font-medium">
                      {item.nickname || item.username || `员工 ${item.userID}`}
                    </div>
                    <div className="text-xs text-muted-foreground">
                      {new Date(item.CreatedAt).toLocaleString('zh-CN')}
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Badge variant="secondary">v{item.versionNo}</Badge>
                    {item.conversationPublic ? (
                      <Badge variant="outline">对话已公开</Badge>
                    ) : (
                      <Badge variant="outline">对话仅本人</Badge>
                    )}
                  </div>
                </div>
                {item.quote && (
                  <div className="mb-2 border-l-2 pl-2 text-xs text-muted-foreground">
                    {item.quote}
                  </div>
                )}
                <div className="whitespace-pre-wrap text-sm">{item.note}</div>
                {item.conversationPublic && (
                  <div className="mt-3 space-y-2 rounded-lg bg-muted/40 p-3 text-xs">
                    <div>
                      <span className="font-medium">问：</span>
                      {item.userSnapshot || '—'}
                    </div>
                    <div>
                      <span className="font-medium">AI：</span>
                      {item.assistantSnapshot || '—'}
                    </div>
                    {item.sessionID && (
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 px-2"
                        onClick={() => setPublishedSessionID(item.sessionID)}
                      >
                        <Eye className="mr-1.5 h-3.5 w-3.5" />
                        查看公开对话
                      </Button>
                    )}
                  </div>
                )}
              </div>
            ))}
          </div>
        </SheetContent>
      </Sheet>
      <PublishedConversationDialog
        sessionID={publishedSessionID}
        onOpenChange={(next) => !next && setPublishedSessionID(undefined)}
      />
    </>
  )
}

function PublishedConversationDialog({
  sessionID,
  onOpenChange,
}: {
  sessionID?: string
  onOpenChange: (open: boolean) => void
}) {
  const query = usePublishedSession(sessionID, Boolean(sessionID))
  return (
    <Dialog open={Boolean(sessionID)} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85dvh] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>{query.data?.title || '公开对话'}</DialogTitle>
          <DialogDescription>
            {query.data
              ? `${query.data.ownerName || '企业成员'}·v${query.data.versionNo}·只读`
              : '正在读取…'}
          </DialogDescription>
        </DialogHeader>
        {query.isError && (
          <Alert>
            <AlertDescription>
              对话可能已被创建者改回私密，或你已不在该智能体的可见范围内。
            </AlertDescription>
          </Alert>
        )}
        <div className="space-y-4">
          {query.data?.messages.map((message) => (
            <div
              key={message.messageID}
              className={
                message.role === 'user'
                  ? 'ml-auto max-w-[85%] rounded-2xl bg-primary px-4 py-3 text-sm text-primary-foreground'
                  : 'mr-auto max-w-[92%] rounded-2xl bg-muted px-4 py-3 text-sm'
              }
            >
              <div className="whitespace-pre-wrap leading-6">{message.content}</div>
            </div>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  )
}

export function DeletionReviewDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const query = useDeletionRequests(open)
  const mutation = useReviewProfileDeletion()
  const { confirm, ConfirmDialog } = useConfirmDialog()
  const pending = query.data?.list.filter((item) => item.status === 'pending') ?? []
  const approve = async (requestID: number, profileName: string) => {
    const allowed = await confirm({
      title: `停用“${profileName}”？`,
      description: '通过后该智能体会从工作台隐藏，历史批注和审计记录仍保留。',
      confirmText: '通过并停用',
      variant: 'destructive',
    })
    if (allowed) mutation.mutate({ requestID, decision: 'approve' })
  }
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85dvh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>删除审核</DialogTitle>
          <DialogDescription>
            通过后智能体停用并从工作台隐藏，历史批注与审计证据保留。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          {query.isLoading && (
            <div className="text-sm text-muted-foreground">正在读取审核队列…</div>
          )}
          {query.isError && (
            <Alert>
              <AlertDescription className="flex items-center justify-between gap-3">
                <span>删除审核队列读取失败。</span>
                <Button variant="outline" size="sm" onClick={() => query.refetch()}>
                  重试
                </Button>
              </AlertDescription>
            </Alert>
          )}
          {!query.isLoading && !query.isError && pending.length === 0 && (
            <div className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
              暂无待审核申请
            </div>
          )}
          {pending.map((item) => (
            <div key={item.ID} className="rounded-xl border p-4">
              <div className="flex items-center justify-between">
                <div>
                  <div className="font-medium">{item.profileName}</div>
                  <div className="text-xs text-muted-foreground">
                    {item.requesterName || `用户 ${item.requestedBy}`}
                  </div>
                </div>
                <Badge>待审核</Badge>
              </div>
              <div className="my-3 rounded-lg bg-muted/40 p-3 text-sm">{item.reason}</div>
              <div className="flex justify-end gap-2">
                <Button
                  variant="outline"
                  disabled={mutation.isPending}
                  onClick={() => mutation.mutate({ requestID: item.ID, decision: 'reject' })}
                >
                  驳回
                </Button>
                <Button
                  variant="destructive"
                  disabled={mutation.isPending}
                  onClick={() => approve(item.ID, item.profileName)}
                >
                  通过并停用
                </Button>
              </div>
            </div>
          ))}
        </div>
        <ConfirmDialog />
      </DialogContent>
    </Dialog>
  )
}
