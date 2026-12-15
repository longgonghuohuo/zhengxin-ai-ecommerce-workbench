import { useState } from 'react'
import { LoaderCircle, Plus, SlidersHorizontal, X } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from '@/components/ui/sheet'
import { assetURL } from '../api'
import { useUploadSKU } from '../hooks'
import type { SKUComponent } from '../types'
import { removeComponent } from './composition'
interface Props {
  items: SKUComponent[]
  onChange: (items: SKUComponent[]) => void
  disabled?: boolean
  onBusyChange: (busy: boolean) => void
}
export function ProductInput({ items, onChange, disabled, onBusyChange }: Props) {
  const [open, setOpen] = useState(false)
  const upload = useUploadSKU()
  const blocked = disabled || upload.isPending
  const change = (index: number, patch: Partial<SKUComponent>) =>
    onChange(items.map((c, i) => (i === index ? { ...c, ...patch } : c)))
  const handleFiles = async (files: File[]) => {
    if (blocked || !files.length) return
    if (files.length + items.length > 8) {
      toast.error('最多上传 8 张图片')
      return
    }
    if (
      files.some(
        (f) =>
          !['image/jpeg', 'image/png', 'image/webp'].includes(f.type) ||
          f.size > 20 * 1024 * 1024 ||
          !f.size
      )
    ) {
      toast.error('请上传 20MB 内的 JPG、PNG 或 WebP 图片')
      return
    }
    onBusyChange(true)
    try {
      const assets = await upload.mutateAsync(files)
      onChange([
        ...items,
        ...assets.map((a) => ({
          assetId: a.ID,
          name: '',
          role: 'product' as const,
          quantity: 1,
          referenceTo: 0,
        })),
      ])
    } catch (error) {
      console.warn('[sku-image-generator] upload failed', error)
    } finally {
      onBusyChange(false)
    }
  }
  return (
    <section className="space-y-3">
      <div className="flex items-center justify-between">
        <h2 className="font-semibold">产品图片</h2>
        <span className="text-xs text-muted-foreground">{items.length} / 8 张</span>
      </div>
      <label
        className={`flex min-h-32 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/30 p-4 text-center ${blocked ? 'opacity-60' : 'cursor-pointer hover:bg-muted/60'}`}
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault()
          void handleFiles(Array.from(e.dataTransfer.files))
        }}
      >
        {upload.isPending ? (
          <LoaderCircle className="size-5 animate-spin" />
        ) : (
          <Plus className="size-5" />
        )}
        <span className="text-sm">
          {upload.isPending ? '正在上传产品图…' : '点击或拖入产品图片'}
        </span>
        <span className="text-xs text-muted-foreground">JPG / PNG / WebP · 单张不超过 20MB</span>
        <input
          aria-label="上传产品图片"
          type="file"
          multiple
          accept="image/jpeg,image/png,image/webp"
          className="sr-only"
          disabled={blocked || items.length >= 8}
          onChange={(e) => {
            void handleFiles(Array.from(e.target.files ?? []))
            e.target.value = ''
          }}
        />
      </label>
      {items.length > 0 && (
        <>
          <div className="grid grid-cols-4 gap-2">
            {items.map((c, i) => (
              <div
                key={`${c.assetId}-${i}`}
                className="relative overflow-hidden rounded-lg border bg-muted"
              >
                <img
                  src={assetURL(c.assetId)}
                  alt={`产品参考图 ${i + 1}`}
                  className="aspect-square w-full object-contain"
                />
                <span className="absolute bottom-0 inset-x-0 bg-background/90 p-1 text-center text-xs">
                  {i + 1} ·{' '}
                  {c.role === 'reference'
                    ? '补充视角'
                    : c.role === 'set'
                      ? `${c.quantity} 套`
                      : `${c.quantity} 件`}
                </span>
                <Button
                  type="button"
                  variant="secondary"
                  size="icon"
                  className="absolute right-1 top-1 size-6"
                  disabled={blocked}
                  aria-label={`移除图片 ${i + 1}`}
                  onClick={() => onChange(removeComponent(items, i))}
                >
                  <X className="size-3" />
                </Button>
              </div>
            ))}
          </div>
          <div className="flex items-start justify-between gap-2">
            <p className="text-xs leading-relaxed text-muted-foreground">
              默认每张图片代表一件商品。多角度参考、整套商品或多件装，请调整组合。
            </p>
            <Button
              variant="ghost"
              size="sm"
              type="button"
              disabled={blocked}
              onClick={() => setOpen(true)}
            >
              <SlidersHorizontal className="mr-1 size-4" />
              调整组合
            </Button>
          </div>
        </>
      )}
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetContent className="w-full overflow-y-auto sm:w-[560px] sm:max-w-[560px]">
          <SheetHeader>
            <SheetTitle>调整商品组合</SheetTitle>
            <SheetDescription>补充视角不增加件数；图片已含套装时，数量表示套数。</SheetDescription>
          </SheetHeader>
          <div className="space-y-5 px-4 py-4">
            {items.map((c, i) => (
              <div key={`${c.assetId}-${i}`} className="space-y-3 border-b pb-5">
                <div className="flex items-center gap-3">
                  <img
                    src={assetURL(c.assetId)}
                    alt={`图片 ${i + 1}`}
                    className="size-16 rounded-md border object-contain"
                  />
                  <span className="font-medium">图片 {i + 1}</span>
                </div>
                <Label htmlFor={`role-${i}`}>图片用途</Label>
                <select
                  id={`role-${i}`}
                  className="h-9 w-full rounded-md border bg-background px-3 text-sm"
                  value={c.role}
                  onChange={(e) =>
                    change(i, {
                      role: e.target.value as SKUComponent['role'],
                      quantity: e.target.value === 'reference' ? 0 : 1,
                      referenceTo: 0,
                    })
                  }
                >
                  <option value="product">独立商品</option>
                  <option value="set">图片中已含整套商品</option>
                  <option value="reference">同一商品的补充视角 / 包装参考</option>
                </select>
                {c.role === 'reference' ? (
                  <>
                    <Label htmlFor={`reference-${i}`}>对应商品</Label>
                    <select
                      id={`reference-${i}`}
                      className="h-9 w-full rounded-md border bg-background px-3 text-sm"
                      value={c.referenceTo}
                      onChange={(e) => change(i, { referenceTo: Number(e.target.value) })}
                    >
                      <option value={0}>请选择对应商品</option>
                      {items.map((target, j) =>
                        target.role !== 'reference' && j !== i ? (
                          <option key={j} value={j + 1}>
                            图片 {j + 1} {target.name}
                          </option>
                        ) : null
                      )}
                    </select>
                  </>
                ) : (
                  <>
                    <Label htmlFor={`quantity-${i}`}>{c.role === 'set' ? '套数' : '件数'}</Label>
                    <Input
                      id={`quantity-${i}`}
                      type="number"
                      min={1}
                      max={20}
                      value={c.quantity}
                      onChange={(e) => change(i, { quantity: Number(e.target.value) })}
                    />
                  </>
                )}
                <Label htmlFor={`component-name-${i}`}>组成说明（可选）</Label>
                <Input
                  id={`component-name-${i}`}
                  maxLength={120}
                  value={c.name}
                  onChange={(e) => change(i, { name: e.target.value })}
                  placeholder="如：主品、替换装、礼盒内含三件"
                />
              </div>
            ))}
            <Button
              type="button"
              variant="outline"
              className="w-full"
              onClick={() => setOpen(false)}
            >
              完成调整
            </Button>
          </div>
        </SheetContent>
      </Sheet>
    </section>
  )
}
