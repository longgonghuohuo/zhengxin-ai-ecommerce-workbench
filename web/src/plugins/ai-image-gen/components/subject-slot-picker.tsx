import { useMemo, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { Check, Loader2, Package, Search } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useSubjects } from '../hooks/use-subject'
import { SUBJECT_STATUS_ACTIVE, type Subject } from '../types'

/**
 * 从主体库往某个素材角色里挂主体。
 *
 * 与直接上传图的区别：引用主体会把它的**全部参照图**和「还原要求」一起带进提示词，
 * 由后端在【图片角色】块里注明「主体「xxx」，还原要求：…」，
 * 所以同一个产品不用每次重传图、也不用每次重写一致性要求。
 */
interface SubjectSlotPickerProps {
  value: number[]
  onChange: (subjectIds: number[]) => void
  className?: string
}

export const SubjectSlotPicker = ({ value, onChange, className }: SubjectSlotPickerProps) => {
  const [open, setOpen] = useState(false)
  const [keyword, setKeyword] = useState('')

  const { data, isLoading } = useSubjects({
    page: 1,
    pageSize: 100,
    status: SUBJECT_STATUS_ACTIVE,
  })
  const subjects = useMemo(() => data?.list || [], [data])

  const filtered = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    if (!kw) return subjects
    return subjects.filter((item: Subject) => item.name.toLowerCase().includes(kw))
  }, [subjects, keyword])

  const selected = useMemo(
    () => subjects.filter((item: Subject) => value.includes(item.ID)),
    [subjects, value]
  )

  const toggle = (id: number) => {
    onChange(value.includes(id) ? value.filter((x) => x !== id) : [...value, id])
  }

  return (
    <div className={cn('space-y-1.5', className)}>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button variant="outline" size="sm" className="h-7 w-full text-xs">
            <Package className="mr-1 h-3 w-3" />
            {value.length > 0 ? `已选 ${value.length} 个主体` : '从主体库选'}
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-72 p-0" align="start">
          <div className="border-b p-2">
            <div className="relative">
              <Search className="absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索主体"
                className="h-7 pl-7 text-xs"
              />
            </div>
          </div>
          <ScrollArea className="h-[260px]">
            {isLoading ? (
              <div className="flex items-center justify-center py-10">
                <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
              </div>
            ) : filtered.length === 0 ? (
              <div className="px-3 py-10 text-center text-xs text-muted-foreground">
                {subjects.length === 0 ? '主体库还没有内容' : '没有匹配的主体'}
              </div>
            ) : (
              <div className="space-y-1 p-2">
                {filtered.map((subject: Subject) => {
                  const checked = value.includes(subject.ID)
                  return (
                    <button
                      key={subject.ID}
                      type="button"
                      onClick={() => toggle(subject.ID)}
                      className={cn(
                        'flex w-full items-center gap-2 rounded-md p-1.5 text-left transition-colors hover:bg-muted/60',
                        checked && 'bg-muted'
                      )}
                    >
                      <div className="h-9 w-9 shrink-0 overflow-hidden rounded border bg-muted">
                        {subject.coverUrl ? (
                          <img
                            src={subject.coverUrl}
                            alt={subject.name}
                            className="h-full w-full object-cover"
                          />
                        ) : (
                          <div className="flex h-full w-full items-center justify-center">
                            <Package className="h-3.5 w-3.5 text-muted-foreground opacity-40" />
                          </div>
                        )}
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-xs font-medium">{subject.name}</p>
                        <p className="truncate text-[10px] text-muted-foreground">
                          {subject.imageList.length} 张参照图
                          {subject.notes ? ` · ${subject.notes}` : ''}
                        </p>
                      </div>
                      {checked && <Check className="h-3.5 w-3.5 shrink-0 text-primary" />}
                    </button>
                  )
                })}
              </div>
            )}
          </ScrollArea>
        </PopoverContent>
      </Popover>

      {selected.length > 0 && (
        <div className="flex flex-wrap gap-1">
          {selected.map((subject: Subject) => (
            <Badge
              key={subject.ID}
              variant="secondary"
              className="cursor-pointer text-[10px]"
              title="点击移除"
              onClick={() => toggle(subject.ID)}
            >
              {subject.name} ×
            </Badge>
          ))}
        </div>
      )}
    </div>
  )
}
