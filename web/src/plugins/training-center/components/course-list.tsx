import { Search } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import type { TrainingCourseSummary } from '../types'

interface CourseListProps {
  courses: TrainingCourseSummary[]
  query: string
  selectedCourseId?: string
  onQueryChange: (query: string) => void
  onSelectCourse: (courseId: string) => void
}

export const CourseList = ({
  courses,
  query,
  selectedCourseId,
  onQueryChange,
  onSelectCourse,
}: CourseListProps) => (
  <aside className="bg-card flex min-h-[280px] flex-col overflow-hidden rounded-xl border lg:min-h-0">
    <div className="border-b p-3">
      <div className="relative">
        <Search
          aria-hidden="true"
          className="text-muted-foreground pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2"
        />
        <Input
          aria-label="搜索课程"
          className="pl-9"
          onChange={(event) => onQueryChange(event.target.value)}
          placeholder="搜索课程"
          type="search"
          value={query}
        />
      </div>
    </div>

    {courses.length === 0 ? (
      <div className="text-muted-foreground flex min-h-48 flex-1 items-center justify-center px-6 text-center text-sm">
        没有找到相关课程
      </div>
    ) : (
      <ScrollArea className="min-h-0 flex-1">
        <div className="space-y-1 p-2">
          {courses.map((course) => {
            const selected = course.id === selectedCourseId
            return (
              <button
                aria-label={`选择课程：${course.title}`}
                aria-pressed={selected}
                className={cn(
                  'w-full rounded-lg px-3 py-3 text-left transition-colors',
                  selected ? 'bg-muted' : 'hover:bg-muted/60'
                )}
                key={course.id}
                onClick={() => onSelectCourse(course.id)}
                type="button"
              >
                <span className="block text-sm leading-5 font-medium">{course.title}</span>
                <span className="text-muted-foreground mt-1 block font-mono text-xs">
                  {course.date}
                </span>
              </button>
            )
          })}
        </div>
      </ScrollArea>
    )}
  </aside>
)
