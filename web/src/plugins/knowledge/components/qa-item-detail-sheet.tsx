import { useQuery } from '@tanstack/react-query'
import { MessageSquareQuote } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { getQaItem } from '../api'
import { AttachmentRichText } from './attachment-rich-text'

interface QaItemDetailSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  qaItemId?: number
}

export function QaItemDetailSheet({ open, onOpenChange, qaItemId }: QaItemDetailSheetProps) {
  const { data, isLoading } = useQuery({
    queryKey: ['qa-item', qaItemId, 'detail'],
    queryFn: () => getQaItem(qaItemId as number),
    enabled: open && !!qaItemId,
  })

  const similarQuestions = data?.questions?.filter((question) => !question.isPrimary) || []

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full overflow-y-auto sm:max-w-xl">
        <SheetHeader className="px-5 pt-6 pb-1 sm:px-6">
          <SheetTitle>QA 问答详情</SheetTitle>
          <SheetDescription>查看标准问、相似问和标准答案。</SheetDescription>
        </SheetHeader>

        <div className="space-y-6 px-5 pb-8 sm:px-6">
          {isLoading ? (
            <div className="space-y-4">
              <Skeleton className="h-16 w-full" />
              <Skeleton className="h-24 w-full" />
              <Skeleton className="h-40 w-full" />
            </div>
          ) : data ? (
            <>
              <section className="space-y-3">
                <div className="text-sm font-medium text-muted-foreground">标准问</div>
                <div className="rounded-2xl border bg-secondary p-4 text-base font-medium text-foreground">
                  {data.standardQuestion}
                </div>
              </section>

              <Separator />

              <section className="space-y-3">
                <div className="flex items-center justify-between">
                  <div className="text-sm font-medium text-muted-foreground">相似问</div>
                  <Badge variant="secondary">{similarQuestions.length} 个</Badge>
                </div>
                {similarQuestions.length > 0 ? (
                  <div className="space-y-2">
                    {similarQuestions.map((question) => (
                      <div
                        key={question.ID}
                        className="flex items-start gap-3 rounded-2xl border px-4 py-3"
                      >
                        <MessageSquareQuote className="mt-0.5 h-4 w-4 text-muted-foreground" />
                        <div className="text-sm leading-6 text-muted-foreground">{question.question}</div>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="rounded-2xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
                    暂无相似问
                  </div>
                )}
              </section>

              <Separator />

              <section className="space-y-3">
                <div className="text-sm font-medium text-muted-foreground">答案</div>
                <div className="rounded-2xl border bg-white p-4">
                  <AttachmentRichText content={data.answer} />
                </div>
              </section>
            </>
          ) : null}
        </div>
      </SheetContent>
    </Sheet>
  )
}
