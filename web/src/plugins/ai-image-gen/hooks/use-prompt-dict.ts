import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  getAllPromptDictWords,
  getPromptDictTree,
  getPromptDictWordList,
  createPromptDictWord,
  updatePromptDictWord,
  deletePromptDictWord,
  batchImportPromptDict,
} from '../api/prompt-dict'
import type {
  PromptDictWordSearch,
  CreatePromptDictWordRequest,
  UpdatePromptDictWordRequest,
  BatchImportPromptDictRequest,
} from '../types'

const DICT_KEY = ['prompt-dict']

export const usePromptDictWords = () => {
  return useQuery({
    queryKey: [...DICT_KEY, 'all'],
    queryFn: getAllPromptDictWords,
  })
}

export const usePromptDictTree = () => {
  return useQuery({
    queryKey: [...DICT_KEY, 'tree'],
    queryFn: getPromptDictTree,
  })
}

export const usePromptDictWordList = (params: PromptDictWordSearch) => {
  return useQuery({
    queryKey: [...DICT_KEY, 'list', params],
    queryFn: () => getPromptDictWordList(params),
  })
}

export const useCreatePromptDictWord = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreatePromptDictWordRequest) => createPromptDictWord(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: DICT_KEY }),
  })
}

export const useUpdatePromptDictWord = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: UpdatePromptDictWordRequest) => updatePromptDictWord(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: DICT_KEY }),
  })
}

export const useDeletePromptDictWord = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deletePromptDictWord(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: DICT_KEY }),
  })
}

export const useBatchImportPromptDict = () => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: BatchImportPromptDictRequest) => batchImportPromptDict(data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: DICT_KEY }),
  })
}
