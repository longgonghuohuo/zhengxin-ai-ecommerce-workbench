import { useState } from 'react'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { useCreateSKU, useDeleteSKU, useUpdateSKU } from '../hooks'
import type { SKU } from '../types'

interface ProductSettingsPanelProps {
  productId: number
  skus: SKU[]
}

type Editor = { item?: SKU } | null

export const ProductSettingsPanel = ({ productId, skus }: ProductSettingsPanelProps) => {
  const [editor, setEditor] = useState<Editor>(null)
  const [name, setName] = useState('')
  const [code, setCode] = useState('')
  const [attributes, setAttributes] = useState('')
  const createSKU = useCreateSKU()
  const updateSKU = useUpdateSKU()
  const deleteSKU = useDeleteSKU()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const openEditor = (next: Exclude<Editor, null>) => {
    setEditor(next)
    setName(next.item?.name ?? '')
    setCode(next.item?.code ?? '')
    setAttributes(
      Object.entries(next.item?.attributes ?? {})
        .map(([key, value]) => `${key}:${value}`)
        .join('，')
    )
  }

  const submit = async () => {
    if (!editor || !name.trim()) return
    try {
      const parsedAttributes = Object.fromEntries(
        attributes
          .split(/[，,]/)
          .map((item) => item.trim())
          .filter(Boolean)
          .map((item) => {
            const [key, ...rest] = item.split(/[:：]/)
            return [key.trim(), rest.join(':').trim()]
          })
          .filter(([key]) => key)
      )
      const input = {
        productId,
        name: name.trim(),
        code: code.trim(),
        attributes: parsedAttributes,
      }
      if (editor.item)
        await updateSKU.mutateAsync({ ...input, id: editor.item.ID, status: editor.item.status })
      else await createSKU.mutateAsync(input)
      setEditor(null)
    } catch (error) {
      console.warn('[visual-asset-center] save product setting rejected:', error)
    }
  }

  const removeSKU = async (item: SKU) => {
    if (
      !(await confirm({
        title: '删除 SKU',
        description: `确定删除“${item.name}”吗？已有素材版本时后端会阻止删除。`,
        variant: 'destructive',
      }))
    )
      return
    try {
      await deleteSKU.mutateAsync(item.ID)
    } catch (error) {
      console.warn('[visual-asset-center] delete sku rejected:', error)
    }
  }

  return (
    <div className="w-full">
      <Card className="w-full">
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-base">SKU 规格</CardTitle>
          <Button size="sm" onClick={() => openEditor({})}>
            <Plus className="mr-1.5 h-4 w-4" />
            新增 SKU
          </Button>
        </CardHeader>
        <CardContent className="space-y-2">
          {skus.length === 0 && (
            <p className="text-muted-foreground py-8 text-center text-sm">该商品暂未拆分 SKU</p>
          )}
          {skus.map((item) => (
            <div key={item.ID} className="flex items-center gap-3 rounded-xl border p-3">
              <div className="min-w-0 flex-1">
                <p className="font-medium">{item.name}</p>
                <p className="text-muted-foreground truncate text-xs">
                  {item.code || '未填编码'} ·{' '}
                  {Object.entries(item.attributes ?? {})
                    .map(([key, value]) => `${key}:${value}`)
                    .join(' / ') || '未填规格属性'}
                </p>
              </div>
              <Button size="icon" variant="ghost" onClick={() => openEditor({ item })}>
                <Pencil className="h-4 w-4" />
              </Button>
              <Button size="icon" variant="ghost" onClick={() => void removeSKU(item)}>
                <Trash2 className="text-destructive h-4 w-4" />
              </Button>
            </div>
          ))}
        </CardContent>
      </Card>
      <Sheet open={editor !== null} onOpenChange={(open) => !open && setEditor(null)}>
        <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-lg">
          <SheetHeader className="border-b px-5 py-5">
            <SheetTitle>
              {editor?.item ? '编辑' : '新增'}
              {' SKU'}
            </SheetTitle>
            <SheetDescription>SKU 可作为主图素材版本的可选归属。</SheetDescription>
          </SheetHeader>
          <div className="flex-1 space-y-4 px-5 py-5">
            <div className="space-y-2">
              <Label>名称</Label>
              <Input value={name} onChange={(event) => setName(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>SKU 编码</Label>
              <Input value={code} onChange={(event) => setCode(event.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>规格属性</Label>
              <Input
                value={attributes}
                onChange={(event) => setAttributes(event.target.value)}
                placeholder="颜色:黑色，尺码:42"
              />
            </div>
          </div>
          <SheetFooter className="border-t px-5 py-4">
            <Button variant="outline" onClick={() => setEditor(null)}>
              取消
            </Button>
            <Button onClick={() => void submit()}>保存</Button>
          </SheetFooter>
        </SheetContent>
      </Sheet>
      <ConfirmDialog />
    </div>
  )
}
