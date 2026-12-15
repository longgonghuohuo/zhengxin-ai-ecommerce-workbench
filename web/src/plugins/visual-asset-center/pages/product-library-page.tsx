import { useDeferredValue, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Activity, Archive, PackageOpen, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { PageHeader } from '@/components/ui/page-header'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { useConfirmDialog } from '@/hooks/useConfirmDialog'
import { ProductFormSheet } from '../components'
import { useDeleteProduct, useProducts } from '../hooks'
import type { Product, ProductStatus } from '../types'

export const ProductLibraryPage = () => {
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')
  const deferredKeyword = useDeferredValue(keyword)
  const [status, setStatus] = useState<'all' | ProductStatus>('active')
  const [editing, setEditing] = useState<Product | null | undefined>(undefined)
  const { data, isLoading, isError } = useProducts({
    page: 1,
    pageSize: 60,
    keyword: deferredKeyword,
    status: status === 'all' ? undefined : status,
  })
  const deleteProduct = useDeleteProduct()
  const { confirm, ConfirmDialog } = useConfirmDialog()

  const remove = async (product: Product) => {
    if (
      !(await confirm({
        title: '删除商品',
        description: `确定删除“${product.name}”吗？已有素材版本时系统会阻止删除。`,
        variant: 'destructive',
      }))
    )
      return
    try {
      await deleteProduct.mutateAsync(product.ID)
    } catch (error) {
      console.warn('[visual-asset-center] delete product rejected:', error)
    }
  }

  return (
    <div className="w-full space-y-6">
      <section className="relative overflow-hidden rounded-[28px] border bg-[linear-gradient(120deg,#f1f7f0_0%,#fbf5e8_58%,#f5ede2_100%)] px-5 py-7 sm:px-8 dark:bg-[linear-gradient(120deg,#152019_0%,#211d15_58%,#211914_100%)]">
        <div className="pointer-events-none absolute -top-20 right-8 h-52 w-52 rounded-full border-[28px] border-emerald-700/5" />
        <PageHeader
          title="企业视觉资产中心"
          description="按商品沉淀主图版本、投放记录与真实经营结果。"
        >
          <Button onClick={() => setEditing(null)}>
            <Plus className="mr-2 h-4 w-4" />
            新建商品
          </Button>
        </PageHeader>
        <div className="mt-7 grid gap-3 sm:grid-cols-3">
          <Stat icon={PackageOpen} label="商品是资产主线" value="一品一档" />
          <Stat icon={Activity} label="主图连接业务结果" value="AI 分数 × 真实 CTR" />
          <Stat icon={Archive} label="每次改图都可追溯" value="草稿 / 启用 / 归档" />
        </div>
      </section>

      <div className="flex flex-col gap-3 sm:flex-row">
        <div className="relative flex-1">
          <Search className="text-muted-foreground absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2" />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder="搜索商品名称、编码、品牌或类目"
            className="pl-9"
          />
        </div>
        <Select value={status} onValueChange={(value) => setStatus(value as 'all' | ProductStatus)}>
          <SelectTrigger className="w-full sm:w-40">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="active">使用中</SelectItem>
            <SelectItem value="archived">已归档</SelectItem>
            <SelectItem value="all">全部商品</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {isLoading && (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }).map((_, index) => (
            <Skeleton key={index} className="h-52 rounded-2xl" />
          ))}
        </div>
      )}
      {isError && (
        <div className="text-destructive rounded-2xl border p-8 text-center">
          商品列表加载失败，请稍后重试。
        </div>
      )}
      {!isLoading && !isError && data?.list.length === 0 && (
        <div className="flex min-h-72 flex-col items-center justify-center rounded-3xl border border-dashed text-center">
          <PackageOpen className="text-muted-foreground mb-3 h-10 w-10" />
          <p className="font-semibold">还没有商品资产</p>
          <p className="text-muted-foreground mt-1 text-sm">
            先创建一个商品，沉淀可追踪的主图版本。
          </p>
          <Button className="mt-4" onClick={() => setEditing(null)}>
            创建第一个商品
          </Button>
        </div>
      )}
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {data?.list.map((product) => (
          <Card
            key={product.ID}
            className="group overflow-hidden transition hover:-translate-y-0.5 hover:shadow-lg"
          >
            <CardContent className="p-0">
              <button
                type="button"
                className="w-full p-5 text-left"
                onClick={() => navigate(`/visual-assets/product-detail?id=${product.ID}`)}
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="bg-emerald-950 text-emerald-50 grid h-11 w-11 place-items-center rounded-xl font-serif text-lg">
                    {product.name.slice(0, 1)}
                  </div>
                  <Badge variant={product.status === 'active' ? 'default' : 'secondary'}>
                    {product.status === 'active' ? '使用中' : '已归档'}
                  </Badge>
                </div>
                <h2 className="mt-4 line-clamp-1 text-lg font-semibold">{product.name}</h2>
                <p className="text-muted-foreground mt-1 truncate text-sm">
                  {[product.brand, product.category, product.code].filter(Boolean).join(' · ') ||
                    '待补充商品信息'}
                </p>
                <div className="mt-5 flex flex-wrap gap-1.5">
                  {(product.tags ?? []).slice(0, 4).map((tag) => (
                    <span key={tag} className="bg-muted rounded-full px-2.5 py-1 text-xs">
                      {tag}
                    </span>
                  ))}
                  {product.platform && (
                    <span className="border-border rounded-full border px-2.5 py-1 text-xs">
                      {product.platform}
                    </span>
                  )}
                </div>
              </button>
              <div className="flex justify-end gap-1 border-t px-3 py-2">
                <Button size="sm" variant="ghost" onClick={() => setEditing(product)}>
                  <Pencil className="mr-1.5 h-4 w-4" />
                  编辑
                </Button>
                <Button size="sm" variant="ghost" onClick={() => void remove(product)}>
                  <Trash2 className="text-destructive mr-1.5 h-4 w-4" />
                  删除
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
      <ProductFormSheet
        open={editing !== undefined}
        onOpenChange={(open) => !open && setEditing(undefined)}
        product={editing ?? null}
      />
      <ConfirmDialog />
    </div>
  )
}

const Stat = ({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof PackageOpen
  label: string
  value: string
}) => (
  <div className="flex items-center gap-3 rounded-2xl border border-white/60 bg-white/55 p-3 backdrop-blur dark:border-white/10 dark:bg-white/5">
    <span className="grid h-10 w-10 place-items-center rounded-xl bg-emerald-900 text-white">
      <Icon className="h-5 w-5" />
    </span>
    <div>
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="font-semibold">{value}</p>
    </div>
  </div>
)
