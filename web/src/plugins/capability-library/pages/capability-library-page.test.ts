import { describe, expect, it } from 'vitest'
import { createInitialCapabilityFilters } from '../lib'

describe('capability library page defaults', () => {
  it('starts in prescription mode without adding an administrative status filter', () => {
    expect(createInitialCapabilityFilters()).toEqual({
      page: 1,
      pageSize: 18,
      keyword: '',
      matchMode: 'prescription',
      customerProfiles: [],
      businessModules: [],
      scenes: [],
      platforms: [],
      primaryCategories: [],
      secondaryCategories: [],
      products: [],
    })
  })
})
