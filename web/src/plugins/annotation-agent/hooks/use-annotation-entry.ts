import { useQuery } from '@tanstack/react-query'
import { getAnnotationEntryContext } from '../api'

export const annotationEntryKey = ['annotation-agent', 'entry'] as const

export const useAnnotationEntryContext = () =>
  useQuery({
    queryKey: annotationEntryKey,
    queryFn: getAnnotationEntryContext,
    retry: false,
    staleTime: 60 * 1000,
  })
