import { create } from 'zustand'

export interface QueryState {
  queriesEnabled: boolean
  promptsName: string
  promptsPageSize: number
  promptsCategory: string
  setQueriesEnabled: (enabled: boolean) => void
  setPromptsName: (name: string) => void
  setPromptsPageSize: (pageSize: number) => void
  setPromptsCategory: (category: string) => void
  // Added for migration from Recoil
  resetDefaultPreset: () => void
}

const useQueryStore = create<QueryState>((set) => ({
  queriesEnabled: true,
  promptsName: '',
  promptsPageSize: 10,
  promptsCategory: '',
  setQueriesEnabled: (enabled: boolean) => set({ queriesEnabled: enabled }),
  setPromptsName: (name: string) => set({ promptsName: name }),
  setPromptsPageSize: (pageSize: number) => set({ promptsPageSize: pageSize }),
  setPromptsCategory: (category: string) => set({ promptsCategory: category }),
  // Stub implementation for migration from Recoil
  resetDefaultPreset: () => {
    // No-op function to replace Recoil's resetDefaultPreset
    console.log('resetDefaultPreset called from Zustand store')
  },
}))

export { useQueryStore }
