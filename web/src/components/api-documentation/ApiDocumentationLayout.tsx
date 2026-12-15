import { useState, useEffect } from 'react'
import { toast } from 'sonner'
import { PageHeader } from '@/components/ui/page-header'
import { ApiSection } from './ApiSection'
import { ApiNavigation } from './ApiNavigation'
import { ApiDocumentationConfig } from './types'

interface ApiDocumentationLayoutProps {
  config: ApiDocumentationConfig
}

export function ApiDocumentationLayout({ config }: ApiDocumentationLayoutProps) {
  const { title, description, baseUrl, sections, headerActions } = config
  const [activeSection, setActiveSection] = useState<string>(sections[0]?.id || '')

  const handleCopyText = (text: string, message: string) => {
    navigator.clipboard.writeText(text)
    toast.success(message)
  }

  const scrollToSection = (sectionId: string) => {
    setActiveSection(sectionId)
    const element = document.getElementById(sectionId)
    if (element) {
      element.scrollIntoView({ behavior: 'smooth' })
    }
  }

  // 监听滚动以更新活动的section
  useEffect(() => {
    const handleScroll = () => {
      const sectionIds = sections.map((section) => section.id)
      const currentSection = sectionIds.find((id) => {
        const element = document.getElementById(id)
        if (element) {
          const rect = element.getBoundingClientRect()
          return rect.top <= 100 && rect.bottom >= 100
        }
        return false
      })
      if (currentSection) {
        setActiveSection(currentSection)
      }
    }

    window.addEventListener('scroll', handleScroll)
    return () => window.removeEventListener('scroll', handleScroll)
  }, [sections])

  return (
    <div className="min-h-screen bg-background">
      {/* 页面头部 */}
      <div className="border-b bg-muted/30 px-4 sm:px-6 lg:px-8 py-6">
        <div className="max-w-7xl mx-auto">
          <PageHeader title={title} description={description}>
            {headerActions}
          </PageHeader>
        </div>
      </div>

      {/* 主要内容区域 */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="lg:grid lg:grid-cols-12 lg:gap-8">
          {/* 左侧内容区域 */}
          <div className="lg:col-span-9 space-y-12">
            {sections.map((section) => (
              <ApiSection
                key={section.id}
                section={section}
                baseUrl={baseUrl}
                onCopy={handleCopyText}
              />
            ))}
          </div>

          {/* 导航目录 - 在桌面端显示，移动端通过浮动按钮访问 */}
          <div className="lg:col-span-3">
            <ApiNavigation
              sections={sections}
              activeSection={activeSection}
              onSectionClick={scrollToSection}
            />
          </div>
        </div>
      </div>
    </div>
  )
}
