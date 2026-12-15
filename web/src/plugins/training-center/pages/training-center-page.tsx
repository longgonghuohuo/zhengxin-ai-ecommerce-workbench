import { useEffect, useMemo, useState } from 'react'
import { Download } from 'lucide-react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { PageHeader } from '@/components/ui/page-header'
import { exportAllTrainingTranscripts } from '../api'
import { CourseList, CourseTranscript } from '../components'
import { useTrainingCourse, useTrainingCourses } from '../hooks'

interface PanelStateProps {
  message: string
  onRetry?: () => void
  wide?: boolean
}

const PanelState = ({ message, onRetry, wide = false }: PanelStateProps) => (
  <section
    aria-live="polite"
    className={
      'bg-card text-muted-foreground flex min-h-[320px] flex-col items-center justify-center gap-3 rounded-xl border px-6 text-center text-sm ' +
      (wide ? 'lg:col-span-2 lg:min-h-0' : 'lg:min-h-0')
    }
  >
    <p>{message}</p>
    {onRetry && (
      <Button onClick={onRetry} size="sm" type="button" variant="outline">
        重试
      </Button>
    )}
  </section>
)

export const TrainingCenterPage = () => {
  const [query, setQuery] = useState('')
  const [selectedCourseId, setSelectedCourseId] = useState('')
  const [isExporting, setIsExporting] = useState(false)
  const courseListQuery = useTrainingCourses()

  const handleExport = async () => {
    setIsExporting(true)
    try {
      const blob = await exportAllTrainingTranscripts()
      const objectUrl = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = objectUrl
      link.download = '培训中心-全部课程文稿.md'
      document.body.appendChild(link)
      link.click()
      link.remove()
      window.setTimeout(() => URL.revokeObjectURL(objectUrl), 0)
      toast.success('培训文稿已导出')
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '培训文稿导出失败')
    } finally {
      setIsExporting(false)
    }
  }

  const visibleCourses = useMemo(() => {
    const courses = courseListQuery.data ?? []
    const normalizedQuery = query.trim().toLocaleLowerCase()
    if (!normalizedQuery) return courses
    return courses.filter((course) => course.title.toLocaleLowerCase().includes(normalizedQuery))
  }, [courseListQuery.data, query])

  const activeCourseId =
    visibleCourses.find((course) => course.id === selectedCourseId)?.id ?? visibleCourses[0]?.id
  const courseQuery = useTrainingCourse(activeCourseId)

  useEffect(() => {
    if (activeCourseId && activeCourseId !== selectedCourseId) {
      setSelectedCourseId(activeCourseId)
    }
  }, [activeCourseId, selectedCourseId])

  return (
    <div className="w-full space-y-4">
      <PageHeader title="培训中心">
        <Button disabled={isExporting} onClick={handleExport} type="button" variant="outline">
          <Download aria-hidden="true" className="h-4 w-4" />
          {isExporting ? '正在导出' : '导出全部文稿'}
        </Button>
      </PageHeader>

      <div className="grid gap-4 lg:h-[calc(100dvh-154px)] lg:min-h-[520px] lg:grid-cols-[320px_minmax(0,1fr)] lg:grid-rows-1">
        {courseListQuery.isPending ? (
          <PanelState message="课程加载中" wide />
        ) : courseListQuery.isError ? (
          <PanelState message="课程暂时无法加载" onRetry={() => courseListQuery.refetch()} wide />
        ) : (
          <>
            <CourseList
              courses={visibleCourses}
              onQueryChange={setQuery}
              onSelectCourse={setSelectedCourseId}
              query={query}
              selectedCourseId={activeCourseId}
            />

            {!activeCourseId ? (
              <section aria-label="课程详情" className="bg-card min-h-[320px] rounded-xl border" />
            ) : courseQuery.isPending ? (
              <PanelState message="文字稿加载中" />
            ) : courseQuery.isError ? (
              <PanelState message="文字稿暂时无法加载" onRetry={() => courseQuery.refetch()} />
            ) : (
              <CourseTranscript course={courseQuery.data} />
            )}
          </>
        )}
      </div>
    </div>
  )
}

export default TrainingCenterPage
