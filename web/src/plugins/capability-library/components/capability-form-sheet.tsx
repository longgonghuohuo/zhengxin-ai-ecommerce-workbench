import { useEffect, useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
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
import { Switch } from '@/components/ui/switch'
import { TagInput } from '@/components/ui/tag-input'
import { Textarea } from '@/components/ui/textarea'
import type {
  CapabilityAsset,
  CapabilityAssetInput,
  CapabilityCategoryOption,
  CapabilityFile,
} from '../types'

interface CapabilityFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  asset?: CapabilityAsset | null
  categoryTree?: CapabilityCategoryOption[]
  isSaving?: boolean
  onSave: (data: CapabilityAssetInput) => void
}

const emptyForm = (): CapabilityAssetInput => ({
  name: '',
  assetType: 'agent',
  businessModule: '',
  scene: '',
  primaryCategory: '',
  secondaryCategory: '',
  description: '',
  problem: '',
  input: '',
  output: '',
  platforms: [],
  tags: [],
  masterContent: '',
  files: [],
  internalNote: '',
  status: 1,
})

export function CapabilityFormSheet({
  open,
  onOpenChange,
  asset,
  categoryTree = [],
  isSaving,
  onSave,
}: CapabilityFormSheetProps) {
  const [form, setForm] = useState<CapabilityAssetInput>(emptyForm)
  const selectedCategory = categoryTree.find(
    (option) => option.primaryCategory === form.primaryCategory
  )

  useEffect(() => {
    if (!open) return
    setForm(
      asset
        ? {
            assetUUID: asset.assetUUID,
            name: asset.name,
            assetType: asset.assetType,
            businessModule: asset.businessModule,
            scene: asset.scene,
            primaryCategory: asset.primaryCategory,
            secondaryCategory: asset.secondaryCategory,
            description: asset.description,
            problem: asset.problem,
            input: asset.input,
            output: asset.output,
            platforms: asset.platforms ?? [],
            tags: asset.tags ?? [],
            masterContent: asset.masterContent,
            files: asset.files ?? [],
            internalNote: asset.internalNote,
            sourceAgentUUID: asset.sourceAgentUUID,
            sourceSkillID: asset.sourceSkillID,
            status: asset.status,
          }
        : emptyForm()
    )
  }, [asset, open])

  const setField = <K extends keyof CapabilityAssetInput>(key: K, value: CapabilityAssetInput[K]) =>
    setForm((current) => ({ ...current, [key]: value }))

  const updateFile = (index: number, patch: Partial<CapabilityFile>) =>
    setField(
      'files',
      (form.files ?? []).map((file, itemIndex) =>
        itemIndex === index ? { ...file, ...patch } : file
      )
    )

  const handleSubmit = () => {
    if (!form.name.trim()) return toast.error('请输入能力名称')
    if (!form.masterContent.trim()) return toast.error('请输入公共提示词或 Skill 内容')
    onSave({
      ...form,
      name: form.name.trim(),
      masterContent: form.masterContent.trim(),
      files: form.assetType === 'skill' ? form.files : [],
    })
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:w-[820px] sm:max-w-[820px]">
        <SheetHeader>
          <SheetTitle>{asset ? '编辑公共母版' : '新建能力资产'}</SheetTitle>
          <SheetDescription>
            公共母版供内部团队复用；客户方案中的适配稿不会回写这里。
          </SheetDescription>
        </SheetHeader>
        <div className="space-y-6 px-4 py-2">
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>能力名称</Label>
              <Input value={form.name} onChange={(e) => setField('name', e.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>类型</Label>
              <Select
                value={form.assetType}
                onValueChange={(value) => setField('assetType', value as 'agent' | 'skill')}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="agent">Agent</SelectItem>
                  <SelectItem value="skill">Skill</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>业务模块</Label>
              <Input
                value={form.businessModule}
                onChange={(e) => setField('businessModule', e.target.value)}
              />
            </div>
            <div className="space-y-2">
              <Label>细分场景</Label>
              <Input value={form.scene} onChange={(e) => setField('scene', e.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>一级品类</Label>
              <Select
                value={form.primaryCategory || 'none'}
                onValueChange={(value) =>
                  setForm((current) => ({
                    ...current,
                    primaryCategory: value === 'none' ? '' : value,
                    secondaryCategory: '',
                  }))
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="选择一级品类" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">暂不分类</SelectItem>
                  {categoryTree.map((option) => (
                    <SelectItem key={option.primaryCategory} value={option.primaryCategory}>
                      {option.primaryCategory}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label>二级品类</Label>
              <Select
                value={form.secondaryCategory || 'none'}
                disabled={!form.primaryCategory}
                onValueChange={(value) =>
                  setField('secondaryCategory', value === 'none' ? '' : value)
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="先选择一级品类" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">暂不细分</SelectItem>
                  {(selectedCategory?.secondaryCategories ?? []).map((value) => (
                    <SelectItem key={value} value={value}>
                      {value}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="space-y-2">
            <Label>简介</Label>
            <Textarea
              value={form.description}
              onChange={(e) => setField('description', e.target.value)}
              rows={2}
            />
          </div>
          <div className="space-y-2">
            <Label>解决什么问题</Label>
            <Textarea
              value={form.problem}
              onChange={(e) => setField('problem', e.target.value)}
              rows={2}
            />
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>输入</Label>
              <Textarea
                value={form.input}
                onChange={(e) => setField('input', e.target.value)}
                rows={3}
              />
            </div>
            <div className="space-y-2">
              <Label>输出</Label>
              <Textarea
                value={form.output}
                onChange={(e) => setField('output', e.target.value)}
                rows={3}
              />
            </div>
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-2">
              <Label>平台/渠道</Label>
              <TagInput
                value={form.platforms ?? []}
                onChange={(value) => setField('platforms', value)}
                placeholder="输入后按回车"
              />
            </div>
            <div className="space-y-2">
              <Label>标签</Label>
              <TagInput
                value={form.tags ?? []}
                onChange={(value) => setField('tags', value)}
                placeholder="输入后按回车"
              />
            </div>
          </div>
          <div className="space-y-2">
            <Label>{form.assetType === 'agent' ? '公共提示词母版' : 'Skill 母版'}</Label>
            <Textarea
              value={form.masterContent}
              onChange={(e) => setField('masterContent', e.target.value)}
              rows={18}
              className="font-mono text-xs leading-relaxed"
            />
          </div>
          {form.assetType === 'skill' && (
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <div>
                  <Label>Skill 附带文件</Label>
                  <p className="text-xs text-muted-foreground">完整文件只通过 JSON 导入导出。</p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    setField('files', [...(form.files ?? []), { path: '', content: '' }])
                  }
                >
                  <Plus className="mr-1 size-4" />
                  添加文件
                </Button>
              </div>
              {(form.files ?? []).map((file, index) => (
                <div key={`${index}-${file.path}`} className="space-y-2 rounded-lg border p-3">
                  <div className="flex gap-2">
                    <Input
                      value={file.path}
                      onChange={(e) => updateFile(index, { path: e.target.value })}
                      placeholder="scripts/analyze.py 或 references/checklist.md"
                    />
                    <Button
                      type="button"
                      size="icon"
                      variant="ghost"
                      onClick={() =>
                        setField(
                          'files',
                          (form.files ?? []).filter((_, i) => i !== index)
                        )
                      }
                    >
                      <Trash2 className="size-4" />
                    </Button>
                  </div>
                  <Textarea
                    value={file.content}
                    onChange={(e) => updateFile(index, { content: e.target.value })}
                    rows={6}
                    className="font-mono text-xs"
                  />
                </div>
              ))}
            </div>
          )}
          <div className="space-y-2">
            <Label>内部备注</Label>
            <Textarea
              value={form.internalNote}
              onChange={(e) => setField('internalNote', e.target.value)}
              rows={3}
            />
          </div>
          <div className="flex items-center justify-between rounded-lg border p-3">
            <div>
              <Label>启用能力</Label>
              <p className="text-xs text-muted-foreground">停用后不能加入新客户方案。</p>
            </div>
            <Switch
              checked={form.status !== 0}
              onCheckedChange={(checked) => setField('status', checked ? 1 : 0)}
            />
          </div>
        </div>
        <SheetFooter className="border-t">
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="button" onClick={handleSubmit} disabled={isSaving}>
            {isSaving ? '保存中…' : '保存'}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
