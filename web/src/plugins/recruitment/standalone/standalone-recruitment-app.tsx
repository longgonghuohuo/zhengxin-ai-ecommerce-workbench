import { FlaskConical } from 'lucide-react'
import { FormalRecruitmentWorkspace } from '../formal'

export const StandaloneRecruitmentApp = () => (
  <div className="min-h-screen bg-background text-foreground">
    <header className="border-b bg-card/95 px-4 py-3 backdrop-blur md:px-8">
      <div className="mx-auto flex max-w-[1600px] items-center gap-3">
        <span className="font-semibold tracking-tight">正心 AI</span>
        <span className="h-4 w-px bg-border" aria-hidden="true" />
        <span className="text-sm text-muted-foreground">招聘工作台</span>
        <span className="ml-auto inline-flex items-center gap-1.5 rounded-full border bg-muted/40 px-2.5 py-1 text-xs font-medium">
          <FlaskConical className="size-3.5" />
          独立测试
        </span>
      </div>
    </header>

    <div className="border-b border-amber-200 bg-amber-50 px-4 py-2 text-center text-sm text-amber-950 md:px-8">
      测试环境，请勿上传真实简历或录音
    </div>

    <main className="mx-auto w-full max-w-[1600px] px-4 py-5 md:px-8 md:py-7">
      <FormalRecruitmentWorkspace />
    </main>
  </div>
)
