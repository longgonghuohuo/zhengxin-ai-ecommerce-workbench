import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { StandaloneRecruitmentApp } from './standalone-recruitment-app'

vi.mock('../formal', () => ({
  FormalRecruitmentWorkspace: () => <div>正式招聘工作台内容</div>,
}))

describe('招聘工作台独立入口', () => {
  it('打开即显示正式工作台，不出现登录输入', () => {
    render(<StandaloneRecruitmentApp />)

    expect(screen.getByText('正式招聘工作台内容')).toBeInTheDocument()
    expect(screen.getByText('测试环境，请勿上传真实简历或录音')).toBeInTheDocument()
    expect(screen.queryByLabelText(/密码|验证码|账号/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /登录/ })).not.toBeInTheDocument()
  })
})
