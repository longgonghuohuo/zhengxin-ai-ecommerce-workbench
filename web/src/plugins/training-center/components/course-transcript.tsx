import { Copy, ExternalLink } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { copyText } from '@/lib/clipboard'
import type { TrainingCourse } from '../types'

interface CourseTranscriptProps {
  course: TrainingCourse
}

export const CourseTranscript = ({ course }: CourseTranscriptProps) => {
  const handleCopyPassword = async () => {
    const copied = await copyText(course.replayPassword)
    if (copied) {
      toast.success('密码已复制')
      return
    }
    console.warn('[training-center] 回放密码复制失败', { courseId: course.id })
    toast.error('密码复制失败，请手动复制')
  }

  return (
    <section className="bg-card grid min-h-[420px] min-w-0 grid-rows-[auto_minmax(0,1fr)] overflow-hidden rounded-xl border lg:min-h-0">
      <header className="flex flex-col gap-4 border-b px-5 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
        <div className="min-w-0">
          <p className="text-muted-foreground mb-1 font-mono text-xs">{course.date}</p>
          <h2 className="text-xl font-semibold tracking-tight">{course.title}</h2>
          {course.replayUrl && (
            <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
              <span className="text-muted-foreground">回放密码</span>
              <code className="bg-muted rounded px-2 py-1 text-xs font-medium">
                {course.replayPassword}
              </code>
              <Button
                className="h-7 px-2 text-xs"
                onClick={handleCopyPassword}
                size="sm"
                type="button"
                variant="ghost"
              >
                <Copy aria-hidden="true" className="h-3.5 w-3.5" />
                复制密码
              </Button>
            </div>
          )}
        </div>
        {course.replayUrl && (
          <Button asChild className="shrink-0 self-start" size="sm">
            <a href={course.replayUrl} rel="noreferrer" target="_blank">
              打开课程
              <ExternalLink aria-hidden="true" className="h-4 w-4" />
            </a>
          </Button>
        )}
      </header>

      <ScrollArea className="min-h-0">
        <article className="px-5 py-6 sm:px-8 sm:py-8">
          <div className="max-w-3xl space-y-8">
            <h3 className="text-sm font-medium">文字稿</h3>
            {course.transcript.length === 0 ? (
              <p className="text-muted-foreground text-sm">文字稿待补充</p>
            ) : (
              course.transcript.map((section) => (
                <section key={section.id}>
                  {(section.timestamp || section.speaker) && (
                    <div className="text-muted-foreground mb-2 flex items-center gap-3 text-xs">
                      {section.timestamp && <span className="font-mono">{section.timestamp}</span>}
                      {section.speaker && <span>{section.speaker}</span>}
                    </div>
                  )}
                  <p className="text-[15px] leading-7">{section.content}</p>
                </section>
              ))
            )}
          </div>
        </article>
      </ScrollArea>
    </section>
  )
}
