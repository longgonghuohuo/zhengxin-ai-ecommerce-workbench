import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { ChevronDown, ChevronUp, Brain } from 'lucide-react';
import { cn } from '@/lib/utils';

interface ReasoningChainProps {
  reasoningContent: string;
  className?: string;
}

export const ReasoningChain: React.FC<ReasoningChainProps> = ({
  reasoningContent,
  className
}) => {
  const [isExpanded, setIsExpanded] = useState(false);

  if (!reasoningContent || reasoningContent.trim() === '') {
    return null;
  }

  return (
    <div className={cn("w-full", className)}>
      {/* 推理过程标题栏 */}
      <div className="flex items-center justify-between py-2 px-3 border border-border rounded-t-lg bg-muted/30">
        <div className="flex items-center gap-2 text-xs font-medium text-muted-foreground">
          <Brain className="h-4 w-4" />
          <span>推理过程</span>
        </div>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setIsExpanded(!isExpanded)}
          className="h-6 w-6 p-0 text-muted-foreground hover:text-foreground"
        >
          {isExpanded ? (
            <ChevronUp className="h-4 w-4" />
          ) : (
            <ChevronDown className="h-4 w-4" />
          )}
        </Button>
      </div>

      {/* 推理内容区域 */}
      {isExpanded && (
        <div className="border-x border-b border-border rounded-b-lg bg-background">
          <div className="p-4">
            <div className="text-[13px] text-muted-foreground/80 leading-relaxed whitespace-pre-wrap">
              {reasoningContent}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default ReasoningChain;