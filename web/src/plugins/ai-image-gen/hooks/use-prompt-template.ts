import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  getAllPromptTemplates,
  getPromptTemplateList,
  createPromptTemplate,
  updatePromptTemplate,
  deletePromptTemplate,
} from '../api/prompt-template'
import type {
  PromptTemplateSearch,
  CreatePromptTemplateRequest,
  UpdatePromptTemplateRequest,
} from '../types'

export const usePromptTemplates = () => {
  return useQuery({
    queryKey: ['prompt-templates'],
    queryFn: getAllPromptTemplates,
  })
}

export const usePromptTemplateList = (params: PromptTemplateSearch) => {
  return useQuery({
    queryKey: ['prompt-templates', 'list', params],
    queryFn: () => getPromptTemplateList(params),
  })
}

export const useCreatePromptTemplate = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreatePromptTemplateRequest) => createPromptTemplate(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['prompt-templates'] })
    },
  })
}

export const useUpdatePromptTemplate = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: UpdatePromptTemplateRequest) => updatePromptTemplate(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['prompt-templates'] })
    },
  })
}

export const useDeletePromptTemplate = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deletePromptTemplate(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['prompt-templates'] })
    },
  })
}
