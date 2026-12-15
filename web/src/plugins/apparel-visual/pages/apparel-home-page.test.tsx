import { act, render, screen, waitFor } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import { expect, it } from 'vitest'
import { ApparelHomePage } from './apparel-home-page'

it('replaces the retired home route with product set without a back-button loop', async () => {
  const router = createMemoryRouter(
    [
      { path: '/before', element: <div>之前的页面</div> },
      { path: '/apparelVisual/home', element: <ApparelHomePage /> },
      { path: '/apparelVisual/productSet', element: <div>服饰商品套图</div> },
    ],
    { initialEntries: ['/before', '/apparelVisual/home'], initialIndex: 1 },
  )
  render(<RouterProvider router={router} />)
  await waitFor(() => expect(router.state.location.pathname).toBe('/apparelVisual/productSet'))
  expect(screen.getByText('服饰商品套图')).toBeInTheDocument()
  expect(screen.queryByText('服饰工作台')).not.toBeInTheDocument()
  await act(async () => { await router.navigate(-1) })
  expect(router.state.location.pathname).toBe('/before')
})
