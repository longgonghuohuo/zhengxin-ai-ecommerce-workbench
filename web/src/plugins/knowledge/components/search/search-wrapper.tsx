import { KnowledgeBaseSearch } from './knowledge-base-search'

interface SearchWrapperProps {
  knowledgeBaseId?: string
  showFilters?: boolean
  showHistory?: boolean
  className?: string
  contentType?: 'document' | 'qa'
}

export function SearchWrapper({
  knowledgeBaseId,
  showFilters = true,
  showHistory = true,
  className = '',
  contentType,
}: SearchWrapperProps) {
  return (
    <KnowledgeBaseSearch
      knowledgeBaseId={knowledgeBaseId}
      showFilters={showFilters}
      showHistory={showHistory}
      className={className}
      contentType={contentType}
    />
  )
}
