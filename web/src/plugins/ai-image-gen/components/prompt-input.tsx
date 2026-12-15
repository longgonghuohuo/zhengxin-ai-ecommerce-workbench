import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import { BookOpen, Loader2 } from 'lucide-react'
import { cn } from '@/lib/utils'
import { usePromptTemplates } from '../hooks/use-prompt-template'
import type { PromptTemplate } from '../types'

interface PromptInputProps {
  value: string
  onChange: (value: string) => void
  maxLength?: number
  className?: string
}

export const PromptInput = ({
  value,
  onChange,
  maxLength = 5000,
  className,
}: PromptInputProps) => {
  const [open, setOpen] = useState(false)
  const { data: templates = [], isLoading } = usePromptTemplates()

  const categories = [...new Set(templates.map((t: PromptTemplate) => t.category || '未分类'))]

  const handleSelect = (content: string) => {
    onChange(value ? `${value}\n${content}` : content)
    setOpen(false)
  }

  return (
    <div className={cn('space-y-2', className)}>
      <div className="flex items-center justify-between">
        <Label className="text-xs">提示词</Label>
        <Popover open={open} onOpenChange={setOpen}>
          <PopoverTrigger asChild>
            <Button variant="ghost" size="sm" className="h-6 text-xs px-2">
              <BookOpen className="h-3 w-3 mr-1" />
              提示词库
            </Button>
          </PopoverTrigger>
          <PopoverContent className="w-80 p-0" align="end">
            <div className="p-3 border-b">
              <h4 className="font-medium text-sm">选择提示词模板</h4>
              <p className="text-xs text-muted-foreground mt-1">
                点击添加到输入框，记得替换 <code className="font-mono">{'{{}}'}</code> 里的占位内容
              </p>
            </div>
            <ScrollArea className="h-[300px]">
              {isLoading ? (
                <div className="flex items-center justify-center py-8">
                  <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
                </div>
              ) : templates.length === 0 ? (
                <div className="flex items-center justify-center py-8 text-muted-foreground text-sm">
                  暂无提示词模板
                </div>
              ) : (
                <div className="p-3 space-y-4">
                  {categories.map((category) => (
                    <div key={category}>
                      <Badge variant="secondary" className="mb-2 text-[10px]">
                        {category}
                      </Badge>
                      <div className="space-y-2">
                        {templates
                          .filter((t: PromptTemplate) => (t.category || '未分类') === category)
                          .map((template: PromptTemplate) => (
                            <div
                              key={template.ID}
                              className="p-2 border rounded-md cursor-pointer hover:bg-muted/50 transition-colors"
                              onClick={() => handleSelect(template.content)}
                            >
                              <p className="text-xs font-medium mb-1">
                                {template.title}
                              </p>
                              {template.description && (
                                <p className="text-[10px] text-muted-foreground line-clamp-2">
                                  {template.description}
                                </p>
                              )}
                            </div>
                          ))}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </ScrollArea>
          </PopoverContent>
        </Popover>
      </div>

      <Textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder="描述你想要的效果..."
        className="min-h-[100px] resize-none text-sm"
        maxLength={maxLength}
      />
      <p className="text-[10px] text-muted-foreground text-right">
        {value.length}/{maxLength}
      </p>
    </div>
  )
}
