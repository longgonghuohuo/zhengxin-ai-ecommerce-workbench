import { useEffect } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { Button } from '@/components/ui/button'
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
import { useCreateProduct, useUpdateProduct } from '../hooks'
import type { Product, ProductInput } from '../types'

const schema = z.object({
  name: z.string().trim().min(1, '请输入商品名称').max(255),
  code: z.string().trim().max(128),
  brand: z.string().trim().max(128),
  category: z.string().trim().max(128),
  platform: z.string().trim().max(64),
  storeName: z.string().trim().max(128),
  tagsText: z.string().max(1000),
})

type ProductForm = z.infer<typeof schema>

const emptyForm: ProductForm = {
  name: '',
  code: '',
  brand: '',
  category: '',
  platform: '',
  storeName: '',
  tagsText: '',
}

interface ProductFormSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  product?: Product | null
}

export const ProductFormSheet = ({ open, onOpenChange, product }: ProductFormSheetProps) => {
  const createProduct = useCreateProduct()
  const updateProduct = useUpdateProduct()
  const form = useForm<ProductForm>({ resolver: zodResolver(schema), defaultValues: emptyForm })

  useEffect(() => {
    if (!open) return
    form.reset(
      product
        ? {
            name: product.name,
            code: product.code ?? '',
            brand: product.brand ?? '',
            category: product.category ?? '',
            platform: product.platform ?? '',
            storeName: product.storeName ?? '',
            tagsText: (product.tags ?? []).join('、'),
          }
        : emptyForm
    )
  }, [form, open, product])

  const submit = form.handleSubmit(async (values) => {
    const input: ProductInput = {
      name: values.name.trim(),
      code: values.code.trim(),
      brand: values.brand.trim(),
      category: values.category.trim(),
      platform: values.platform.trim(),
      storeName: values.storeName.trim(),
      tags: values.tagsText
        .split(/[，,、]/)
        .map((tag) => tag.trim())
        .filter(Boolean),
    }
    if (product) {
      await updateProduct.mutateAsync({ ...input, id: product.ID, status: product.status })
    } else {
      await createProduct.mutateAsync(input)
    }
    onOpenChange(false)
  })

  const pending = createProduct.isPending || updateProduct.isPending

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="flex w-full flex-col gap-0 p-0 sm:max-w-xl">
        <SheetHeader className="border-b px-5 py-5">
          <SheetTitle>{product ? '编辑商品' : '新建商品资产'}</SheetTitle>
          <SheetDescription>商品是主图、投放记录和经营结果的共同归属。</SheetDescription>
        </SheetHeader>
        <form onSubmit={submit} className="flex min-h-0 flex-1 flex-col">
          <div className="grid flex-1 auto-rows-max grid-cols-2 gap-4 overflow-y-auto px-5 py-5">
            <Field
              label="商品名称"
              error={form.formState.errors.name?.message}
              className="col-span-2"
            >
              <Input {...form.register('name')} placeholder="例如：春季轻量跑鞋" />
            </Field>
            <Field label="内部商品编码">
              <Input {...form.register('code')} placeholder="SPU-2026-001" />
            </Field>
            <Field label="品牌">
              <Input {...form.register('brand')} placeholder="品牌名称" />
            </Field>
            <Field label="类目">
              <Input {...form.register('category')} placeholder="运动鞋 / 家居 / 美妆" />
            </Field>
            <Field label="主要平台">
              <Input {...form.register('platform')} placeholder="淘宝 / 抖音 / 亚马逊" />
            </Field>
            <Field label="主要店铺" className="col-span-2">
              <Input {...form.register('storeName')} placeholder="店铺名称" />
            </Field>
            <Field label="标签" className="col-span-2">
              <Input
                {...form.register('tagsText')}
                placeholder="新品、核心款、夏季（用逗号分隔）"
              />
            </Field>
          </div>
          <SheetFooter className="border-t px-5 py-4">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? '保存中…' : '保存商品'}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  )
}

const Field = ({
  label,
  error,
  className,
  children,
}: {
  label: string
  error?: string
  className?: string
  children: React.ReactNode
}) => (
  <div className={className}>
    <Label className="mb-2">{label}</Label>
    {children}
    {error && <p className="text-destructive mt-1 text-xs">{error}</p>}
  </div>
)
