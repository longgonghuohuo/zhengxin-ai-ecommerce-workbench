import React, { useState } from 'react'
import { Card } from '@/components/ui/card'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Button } from '@/components/ui/button'
import { Hash, ChevronDown, ChevronRight, Menu, X } from 'lucide-react'
import { ApiSection } from './types'

interface ApiNavigationProps {
  sections: ApiSection[]
  activeSection: string
  onSectionClick: (sectionId: string) => void
}

export function ApiNavigation({ sections, activeSection, onSectionClick }: ApiNavigationProps) {
  const [expandedSections, setExpandedSections] = useState<Set<string>>(new Set())
  const [isOpen, setIsOpen] = useState(false)

  const toggleSection = (sectionId: string) => {
    setExpandedSections((prev) => {
      const newSet = new Set(prev)
      if (newSet.has(sectionId)) {
        newSet.delete(sectionId)
      } else {
        newSet.add(sectionId)
      }
      return newSet
    })
  }

  const handleSectionClick = (sectionId: string) => {
    onSectionClick(sectionId)
    // 在移动端点击后关闭菜单
    if (window.innerWidth < 1024) {
      setIsOpen(false)
    }
  }

  const handleEndpointClick = (sectionId: string, endpointId: string) => {
    const element = document.getElementById(endpointId)
    if (element) {
      element.scrollIntoView({ behavior: 'smooth' })
    }
    // 在移动端点击后关闭菜单
    if (window.innerWidth < 1024) {
      setIsOpen(false)
    }
  }

  const NavigationContent = () => (
    <Card className="p-4 shadow-lg border bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      <div className="flex items-center justify-between mb-4">
        <h3 className="font-semibold flex items-center gap-2">
          <Hash className="h-4 w-4" />
          目录
        </h3>
        {/* 移动端关闭按钮 */}
        <Button variant="ghost" size="sm" className="lg:hidden" onClick={() => setIsOpen(false)}>
          <X className="h-4 w-4" />
        </Button>
      </div>
      <ScrollArea className="h-[calc(100vh-200px)] max-h-[600px]">
        <nav className="space-y-1">
          {sections.map((section) => {
            const Icon = section.icon
            const isExpanded = expandedSections.has(section.id)
            const isActive = activeSection === section.id

            return (
              <div key={section.id} className="space-y-1">
                {/* 一级目录 - 类型 */}
                <div className="flex items-center">
                  <button
                    onClick={() => toggleSection(section.id)}
                    className="flex items-center gap-1 px-1 py-1 rounded hover:bg-muted transition-colors"
                  >
                    {isExpanded ? (
                      <ChevronDown className="h-3 w-3" />
                    ) : (
                      <ChevronRight className="h-3 w-3" />
                    )}
                  </button>
                  <button
                    onClick={() => handleSectionClick(section.id)}
                    className={`flex-1 flex items-center gap-2 px-2 py-2 text-sm rounded-md transition-colors text-left hover:bg-muted ${
                      isActive ? 'bg-primary text-primary-foreground font-medium' : ''
                    }`}
                  >
                    <Icon className="h-4 w-4" />
                    {section.title}
                  </button>
                </div>

                {/* 二级目录 - 接口列表 */}
                {isExpanded && (
                  <div className="ml-6 space-y-1 border-l border-border/50 pl-3">
                    {section.endpoints.map((endpoint) => (
                      <button
                        key={endpoint.id}
                        onClick={() => handleEndpointClick(section.id, endpoint.id)}
                        className="w-full flex items-center gap-2 px-2 py-1.5 text-xs rounded transition-colors text-left hover:bg-muted text-muted-foreground hover:text-foreground"
                      >
                        <span
                          className={`inline-block px-1.5 py-0.5 rounded text-xs font-mono font-medium ${
                            endpoint.method === 'GET'
                              ? 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400'
                              : endpoint.method === 'POST'
                                ? 'bg-primary/10 text-primary dark:bg-primary/30 dark:text-primary/80'
                                : endpoint.method === 'PUT'
                                  ? 'bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400'
                                  : endpoint.method === 'DELETE'
                                    ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'
                                    : 'bg-secondary text-muted-foreground dark:bg-foreground/30 dark:text-muted-foreground'
                          }`}
                        >
                          {endpoint.method}
                        </span>
                        <span className="flex-1 truncate">{endpoint.title}</span>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            )
          })}
        </nav>
      </ScrollArea>
    </Card>
  )

  return (
    <>
      {/* 移动端菜单按钮 */}
      <Button
        variant="outline"
        size="sm"
        className="fixed top-4 right-4 z-50 lg:hidden"
        onClick={() => setIsOpen(true)}
      >
        <Menu className="h-4 w-4" />
        <span className="ml-2">目录</span>
      </Button>

      {/* 桌面端导航 */}
      <div className="hidden lg:block fixed top-24 right-8 w-64 z-40">
        <NavigationContent />
      </div>

      {/* 移动端导航覆盖层 */}
      {isOpen && (
        <div className="lg:hidden fixed inset-0 z-50 bg-background/80 backdrop-blur-sm">
          <div className="fixed top-0 right-0 h-full w-80 max-w-[90vw] bg-background border-l">
            <div className="p-4 h-full">
              <NavigationContent />
            </div>
          </div>
        </div>
      )}
    </>
  )
}
