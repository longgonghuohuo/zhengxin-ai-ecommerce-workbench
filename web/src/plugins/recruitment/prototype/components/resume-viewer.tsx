import { CheckCircle2, ExternalLink, FileText, ScanText } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { PrototypeResume } from '../prototype-types'

interface ResumeViewerProps {
  resume: PrototypeResume
  compact?: boolean
}

export const ResumeViewer = ({ resume, compact = false }: ResumeViewerProps) => (
  <Tabs defaultValue="original" className="min-h-0">
    <div className="flex flex-wrap items-center gap-3">
      <TabsList>
        <TabsTrigger value="original">
          <FileText />
          原文件
        </TabsTrigger>
        <TabsTrigger value="parsed">
          <ScanText />
          文字解析
        </TabsTrigger>
      </TabsList>
      <div className="ml-auto flex items-center gap-2 text-xs text-muted-foreground">
        <span className="max-w-48 truncate">{resume.name}</span>
        <span>{resume.sizeLabel}</span>
      </div>
    </div>

    <TabsContent value="original" className="mt-3">
      {resume.objectUrl && resume.mimeType === 'application/pdf' ? (
        <div
          className={`overflow-hidden rounded-lg border bg-card ${compact ? 'h-72' : 'h-[520px]'}`}
        >
          <div className="flex h-11 items-center gap-2 border-b bg-muted/40 px-3 text-xs">
            <CheckCircle2 className="size-4" />
            <span className="font-medium">原文件已载入</span>
            <span className="min-w-0 flex-1 truncate text-muted-foreground">{resume.name}</span>
            <Button asChild variant="ghost" size="sm" className="h-7">
              <a href={resume.objectUrl} target="_blank" rel="noreferrer">
                <ExternalLink className="mr-1.5 size-3.5" />
                新窗口查看
              </a>
            </Button>
          </div>
          <iframe
            className="h-[calc(100%-2.75rem)] w-full"
            src={resume.objectUrl}
            title={resume.name}
          />
        </div>
      ) : (
        <div
          className={`overflow-y-auto rounded-lg border bg-card p-5 ${compact ? 'h-72' : 'h-[520px]'}`}
        >
          <div className="mx-auto min-h-full max-w-xl border bg-background px-8 py-7 shadow-sm">
            <div className="flex items-start justify-between gap-4 border-b pb-4">
              <div>
                <h3 className="font-serif text-2xl font-semibold tracking-tight">候选人简历</h3>
                <p className="mt-1 text-sm text-muted-foreground">{resume.name}</p>
              </div>
              <FileText className="size-7 text-muted-foreground" />
            </div>
            <div className="mt-5 space-y-4 text-sm leading-7">
              {resume.parsedText
                .split('\n\n')
                .slice(0, compact ? 3 : undefined)
                .map((paragraph, index) => (
                  <p key={`${paragraph.slice(0, 12)}-${index}`} className="whitespace-pre-line">
                    {paragraph}
                  </p>
                ))}
            </div>
          </div>
        </div>
      )}
      {resume.objectUrl && resume.mimeType !== 'application/pdf' && (
        <Button asChild variant="ghost" size="sm" className="mt-2">
          <a href={resume.objectUrl} target="_blank" rel="noreferrer">
            <ExternalLink className="mr-2 size-4" />
            新窗口打开原文件
          </a>
        </Button>
      )}
    </TabsContent>

    <TabsContent value="parsed" className="mt-3">
      <div
        className={`overflow-y-auto rounded-lg border bg-card p-5 ${compact ? 'h-72' : 'h-[520px]'}`}
      >
        <div className="mb-4 flex items-center gap-2">
          <Badge variant="outline">演示解析</Badge>
          <span className="text-xs text-muted-foreground">
            正式版需保存解析版本与原文件对应关系
          </span>
        </div>
        <div className="mb-5 grid gap-2 sm:grid-cols-3">
          {resume.parsedSummary.map((item) => (
            <div key={item} className="rounded-lg bg-muted p-3 text-sm leading-6">
              {item}
            </div>
          ))}
        </div>
        <pre className="whitespace-pre-wrap font-sans text-sm leading-7 text-foreground">
          {resume.parsedText}
        </pre>
      </div>
    </TabsContent>
  </Tabs>
)
