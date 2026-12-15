import { useState } from 'react'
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
import { Textarea } from '@/components/ui/textarea'
import { useCreatePublication } from '../hooks'
import type { AssetVersionItem, Product } from '../types'

interface PublicationSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  product: Product
  versions: AssetVersionItem[]
  initialVersionId?: number
}

const localNow = () => {
  const date = new Date(Date.now() - new Date().getTimezoneOffset() * 60_000)
  return date.toISOString().slice(0, 16)
}

export const PublicationSheet = ({
  open,
  onOpenChange,
  product,
  versions,
  initialVersionId,
}: PublicationSheetProps) => {
  const [assetVersionId, setAssetVersionId] = useState(String(initialVersionId ?? ''))
  const [platform, setPlatform] = useState(product.platform ?? '')
  const [storeName, setStoreName] = useState(product.storeName ?? '')
  const [listingId, setListingId] = useState('')
  const [placement, setPlacement] = useState('搜索主图')
  const [startedAt, setStartedAt] = useState(localNow)
  const [note, setNote] = useState('')
  const createPublication = useCreatePublication()

  const submit = async () => {
    if (!Number(assetVersionId) || !platform.trim() || !placement.trim() || !startedAt) {
      toast.error('请选择素材版本，并填写平台、投放位置和上线时间')
      return
    }
    try {
      await createPublication.mutateAsync({
        assetVersionId: Number(assetVersionId),
        platform: platform.trim(),
        storeName: storeName.trim(),
        listingId: listingId.trim(),
        placement: placement.trim(),
        startedAt: new Date(startedAt).toISOString(),
        note: note.trim(),
      })
      onOpenChange(false)
    } catch (error) {
      console.warn('[visual-asset-center] create publication rejected:', error)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-xl">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle>记录素材上线</SheetTitle>
          <SheetDescription>
            把素材版本与真实平台位置绑定，后续导入数据才能形成闭环。
          </SheetDescription>
        </SheetHeader>
        <div className="flex-1 space-y-4 overflow-y-auto px-5 py-5">
          <Field label="素材版本">
            <Select value={assetVersionId} onValueChange={setAssetVersionId}>
              <SelectTrigger>
                <SelectValue placeholder="选择主图版本" />
              </SelectTrigger>
              <SelectContent>
                {versions.map((version) => (
                  <SelectItem key={version.ID} value={String(version.ID)}>
                    V{version.version} · {version.title || version.asset.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <div className="grid grid-cols-2 gap-4">
            <Field label="平台">
              <Input value={platform} onChange={(event) => setPlatform(event.target.value)} />
            </Field>
            <Field label="店铺">
              <Input value={storeName} onChange={(event) => setStoreName(event.target.value)} />
            </Field>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <Field label="商品 / Listing ID">
              <Input value={listingId} onChange={(event) => setListingId(event.target.value)} />
            </Field>
            <Field label="投放位置">
              <Input
                value={placement}
                onChange={(event) => setPlacement(event.target.value)}
                placeholder="搜索主图"
              />
            </Field>
          </div>
          <Field label="上线时间">
            <Input
              type="datetime-local"
              value={startedAt}
              onChange={(event) => setStartedAt(event.target.value)}
            />
          </Field>
          <Field label="备注">
            <Textarea
              value={note}
              onChange={(event) => setNote(event.target.value)}
              rows={4}
              placeholder="记录流量来源、活动背景等"
            />
          </Field>
        </div>
        <SheetFooter className="border-t px-5 py-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void submit()} disabled={createPublication.isPending}>
            保存上线记录
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}

const Field = ({ label, children }: { label: string; children: React.ReactNode }) => (
  <div className="space-y-2">
    <Label>{label}</Label>
    {children}
  </div>
)
