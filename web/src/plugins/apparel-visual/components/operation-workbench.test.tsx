import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAuthStore } from '@/store/auth.store'
import { renderWithProviders } from '@/test/render'
import type { ApparelOperationCatalog } from '../types'
import { OperationWorkbench } from './operation-workbench'

const api = vi.hoisted(() => ({
  getApparelOperationList: vi.fn(),
  createApparelTask: vi.fn(),
  findApparelTask: vi.fn(),
  getApparelTaskList: vi.fn(),
  retryApparelResult: vi.fn(),
  cancelApparelTask: vi.fn(),
}))
vi.mock('../api', () => api)
vi.mock('@/plugins/media-library/components', () => ({
  AuthImage: ({ alt }: { alt: string }) => <img alt={alt} />,
}))
vi.mock('@/plugins/media-library/hooks', () => ({
  useMediaAssets: () => ({
    data: {
      list: Array.from({ length: 10 }, (_, index) => ({
        ID: index + 1,
        name: `素材${index + 1}`,
        width: 800,
        height: 1200,
      })),
    },
    isLoading: false,
    isError: false,
  }),
  useUploadMediaAssets: () => ({ isPending: false, mutateAsync: vi.fn() }),
}))

// 换姿势的真实契约形状：源图 1-5 张、参考图 0-5 张、合计上限 8、最多出 5 张。
const catalog: ApparelOperationCatalog = {
  operations: [
    {
      operation: 'pose_change',
      title: '模特换姿势',
      description: '同一模特、同一服装换一组姿势',
      slots: [
        {
          role: 'source',
          title: '源图',
          hint: '已经穿好服装的模特图',
          required: true,
          minCount: 1,
          maxCount: 5,
        },
        {
          role: 'reference',
          title: '姿势参考图',
          hint: '可选',
          required: false,
          minCount: 0,
          maxCount: 5,
        },
      ],
      defaultOutputCount: 5,
      maxOutputCount: 5,
      maxTotalInputs: 8,
      outputWidth: 1024,
      outputHeight: 1536,
      constraintPreview: '保持花色与版型不变',
    },
  ],
  availability: { generationAvailable: true, imageModel: '测试模型' },
}

const countPicker = () => screen.getByText('出图数量').parentElement as HTMLElement

/** 从素材库给第 slotIndex 个槽位选若干张图，绕开真实文件上传。 */
const pickFromLibrary = async (slotIndex: number, assetIds: number[]) => {
  await userEvent.click(screen.getAllByRole('button', { name: /素材库/ })[slotIndex])
  const dialog = await screen.findByRole('dialog')
  for (const id of assetIds) {
    await userEvent.click(within(dialog).getByRole('button', { name: `素材${id} 素材${id}` }))
  }
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
}

beforeEach(() => {
  vi.resetAllMocks()
  // 契约查询的 queryKey 带登录身份，没有 user 时 query 直接不启用，页面会退化成「加载失败」。
  useAuthStore.setState({
    user: {
      ID: 5,
      UUID: 'test-user',
      userName: 'test',
      nickName: '测试成员',
      headerImg: '',
      authorityId: 9527,
      authority: { authorityId: 9527, authorityName: '成员' },
      authorities: [],
      tenant_id: 1,
      org_id: 11,
    },
    token: null,
    isAuthenticated: true,
  })
  api.getApparelOperationList.mockResolvedValue(catalog)
  api.createApparelTask.mockResolvedValue({ ID: 77 })
  api.findApparelTask.mockResolvedValue({
    task: { ID: 77, outputCount: 2, outputWidth: 1024, outputHeight: 1536, resultCount: 0 },
    assets: [],
    results: [],
    canManage: true,
  })
})

describe('服饰工作台的出图数量与素材上限', () => {
  it('按契约上限渲染数量选项，默认选中契约默认值', async () => {
    renderWithProviders(<OperationWorkbench operation="pose_change" />)
    await screen.findByText('模特换姿势')

    const picker = countPicker()
    for (const option of ['1', '2', '3', '4', '5']) {
      expect(within(picker).getByRole('button', { name: option })).toBeTruthy()
    }
    // 上限来自后端契约，前端不得自己多给一个选项——多出来的那张只会是重复图。
    expect(within(picker).queryByRole('button', { name: '6' })).toBeNull()
    expect(within(picker).getByRole('button', { name: '5' }).getAttribute('aria-pressed')).toBe(
      'true'
    )
    expect(screen.getByRole('button', { name: /开始生成（5 张）/ })).toBeTruthy()
  })

  it('选了数量后提交，请求里必须带上用户选的张数', async () => {
    renderWithProviders(<OperationWorkbench operation="pose_change" />)
    await screen.findByText('模特换姿势')

    await userEvent.click(within(countPicker()).getByRole('button', { name: '2' }))
    expect(screen.getByRole('button', { name: /开始生成（2 张）/ })).toBeTruthy()

    await pickFromLibrary(0, [1])
    await userEvent.click(screen.getByRole('button', { name: /开始生成（2 张）/ }))

    await waitFor(() => expect(api.createApparelTask).toHaveBeenCalledTimes(1))
    expect(api.createApparelTask.mock.calls[0][0]).toMatchObject({
      operation: 'pose_change',
      outputCount: 2,
      assets: [{ role: 'source', assetIds: [1] }],
    })
  })

  it('合计张数超过契约上限时禁止提交，不把注定失败的任务发给后端', async () => {
    renderWithProviders(<OperationWorkbench operation="pose_change" />)
    await screen.findByText('模特换姿势')

    // 5 + 4 = 9 > 8：两个槽位单独看都合法，只有合计才越界。
    await pickFromLibrary(0, [1, 2, 3, 4, 5])
    expect(screen.queryByText('素材超出上限')).toBeNull()

    await pickFromLibrary(1, [6, 7, 8, 9])
    expect(await screen.findByText('素材超出上限')).toBeTruthy()

    const submit = screen.getByRole('button', { name: /开始生成/ }) as HTMLButtonElement
    expect(submit.disabled).toBe(true)
    await userEvent.click(submit)
    expect(api.createApparelTask).not.toHaveBeenCalled()
  })
})

afterEach(() => {
  useAuthStore.setState({ user: null, token: null, isAuthenticated: false })
})
