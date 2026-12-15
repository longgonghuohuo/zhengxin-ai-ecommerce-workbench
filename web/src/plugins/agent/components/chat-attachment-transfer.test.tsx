import { fireEvent, render, screen, cleanup, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { TooltipProvider } from '@/components/ui/tooltip'
import { AttachmentInteraction } from './attachment-interaction'
import { ContextMenu, ContextMenuTrigger, ContextMenuContent, ContextMenuItem } from '@/components/ui/context-menu'
import { ATTACHMENT_MIME, readAttachmentTransfer, attachmentHtml } from '../utils/attachment-transfer'
import { openAgentChatStream, uploadFileDirectlyToQiniu } from '../api'
import { ShadcnChatInput } from './shadcn-chat-input'

vi.mock('./tool-call-output', () => ({ HIDDEN_TOOL_NAMES: new Set() }))
vi.mock('../hooks/use-chat-sse', () => ({ prettyAgentName: (s: string) => s }))
vi.mock('./model-effort-selector', () => ({ ModelEffortSelector: () => null }))
vi.mock('../api', () => ({ uploadFileDirectlyToQiniu: vi.fn().mockResolvedValue('https://files.example/new.png'), openAgentChatStream: vi.fn(async function* () { yield { event: 'done', data: {} } }), getAgentMessageHistory: vi.fn().mockResolvedValue([]) }))
vi.mock('@tanstack/react-query', async (original) => ({
  ...await original<typeof import('@tanstack/react-query')>(),
  useQuery: () => ({ data: undefined }),
}))

afterEach(cleanup)
const mount = () => render(<MemoryRouter future={{ v7_startTransition: true, v7_relativeSplatPath: true }}><QueryClientProvider client={new QueryClient()}><TooltipProvider>
  <ShadcnChatInput agent={{ ID: 1, uuid: 'test', name: '测试' }} sessionId="" />
</TooltipProvider></QueryClientProvider></MemoryRouter>)
const mountExpandable = () => render(<MemoryRouter future={{ v7_startTransition: true, v7_relativeSplatPath: true }}><QueryClientProvider client={new QueryClient()}><TooltipProvider>
  <ShadcnChatInput agent={{ ID: 1, uuid: 'test', name: '测试' }} sessionId="" focusExpandable />
</TooltipProvider></QueryClientProvider></MemoryRouter>)

const transfer = (values: Record<string, string>, files: File[] = []) => ({
  types: Object.keys(values), files, items: [], getData: (type: string) => values[type] || '',
})

describe('chat attachment reuse', () => {
  it('expands on focus and keeps a typed draft visible after blur', () => {
    mountExpandable()
    const textbox = screen.getByRole('textbox')
    const composer = textbox.closest('[data-composer-state]')
    expect(composer).toHaveAttribute('data-composer-state', 'compact')
    fireEvent.focus(textbox)
    expect(composer).toHaveAttribute('data-composer-state', 'expanded')
    fireEvent.change(textbox, { target: { value: '保留这段草稿' } })
    fireEvent.blur(textbox)
    expect(composer).toHaveAttribute('data-composer-state', 'expanded')
  })
  it('collapses again when an empty composer loses focus', () => {
    mountExpandable()
    const textbox = screen.getByRole('textbox')
    const composer = textbox.closest('[data-composer-state]')
    fireEvent.focus(textbox)
    fireEvent.blur(textbox)
    expect(composer).toHaveAttribute('data-composer-state', 'compact')
  })
  it('accepts an image dragged from chat history even without local Files', () => {
    mount()
    fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: transfer({
      'text/uri-list': 'https://files.example/product.png',
      'text/html': '<img src="https://files.example/product.png" alt="产品.png">',
    }) })
    expect(screen.getByText('产品.png')).toBeInTheDocument()
  })
  it('pastes a copied document as an attachment without inserting its URL as text', () => {
    mount()
    const payload = encodeURIComponent(JSON.stringify({ url: 'https://files.example/brief.pdf', name: '需求.pdf', type: 'application/pdf' }))
    fireEvent.paste(screen.getByRole('textbox'), { clipboardData: transfer({
      'text/html': `<a data-nuwa-attachment="${payload}" href="https://files.example/brief.pdf">需求.pdf</a>`,
      'text/plain': 'https://files.example/brief.pdf',
    }) })
    expect(screen.getByText('需求.pdf')).toBeInTheDocument()
    expect(screen.getByRole('textbox')).toHaveValue('')
  })
})


describe('attachment context menu and data transport', () => {
  const attachment = { url: 'https://files.example/设计.pdf', name: '设计.pdf', type: 'application/pdf' }
  it('provides a copy menu without opening the parent delete-message menu', () => {
    render(<ContextMenu><ContextMenuTrigger><AttachmentInteraction attachment={attachment}>
      <button>历史文档</button>
    </AttachmentInteraction></ContextMenuTrigger><ContextMenuContent><ContextMenuItem>删除消息</ContextMenuItem></ContextMenuContent></ContextMenu>)
    fireEvent.contextMenu(screen.getByText('历史文档'))
    expect(screen.getByRole('menuitem', { name: '复制文件' })).toBeInTheDocument()
    expect(screen.queryByRole('menuitem', { name: '删除消息' })).not.toBeInTheDocument()
  })
  it('transfers filename and media type from draggable document to another input', () => {
    const values: Record<string, string> = {}
    const data = { ...transfer(values), setData: (type: string, value: string) => { values[type] = value } }
    render(<AttachmentInteraction attachment={attachment}><button>拖文件</button></AttachmentInteraction>)
    fireEvent.dragStart(screen.getByText('拖文件'), { dataTransfer: data })
    expect(JSON.parse(values[ATTACHMENT_MIME])).toEqual(attachment)
    cleanup()
    mount()
    fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: transfer(values) })
    expect(screen.getByText('设计.pdf')).toBeInTheDocument()
  })
  it('accepts references on the window only once and resets the drop overlay', () => {
    mount()
    const data = transfer({ [ATTACHMENT_MIME]: JSON.stringify(attachment) })
    fireEvent.dragEnter(window, { dataTransfer: data })
    fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: data })
    expect(screen.getAllByText('设计.pdf')).toHaveLength(1)
    expect(screen.queryByText('拖拽文件到此处')).not.toBeInTheDocument()
    expect(screen.queryByText('松开即添加到对话')).not.toBeInTheDocument()
  })
  it.each(['javascript:alert(1)', 'file:///etc/passwd', 'data:text/html,test'])('rejects unsafe URL %s', url => {
    expect(readAttachmentTransfer(transfer({ [ATTACHMENT_MIME]: JSON.stringify({ ...attachment, url }) }) as unknown as DataTransfer, 'drop')).toBeNull()
  })
  it('keeps ordinary text and URL paste as text', () => {
    const data = transfer({ 'text/plain': attachment.url, 'text/html': '<a href="https://files.example/x">link</a>' })
    expect(readAttachmentTransfer(data as unknown as DataTransfer, 'paste')).toBeNull()
  })
  it('preserves names containing HTML metacharacters without creating HTML elements', () => {
    const special = { ...attachment, name: '<img src=x onerror=alert(1)>.pdf' }
    const html = attachmentHtml(special)
    expect(new DOMParser().parseFromString(html, 'text/html').querySelector('img')).toBeNull()
    expect(readAttachmentTransfer(transfer({ 'text/html': html }) as unknown as DataTransfer, 'paste')).toEqual(special)
  })
  it('keeps image restrictions when reusing references', () => {
    render(<MemoryRouter future={{ v7_startTransition: true, v7_relativeSplatPath: true }}><QueryClientProvider client={new QueryClient()}><TooltipProvider>
      <ShadcnChatInput agent={{ ID: 1, uuid: 'test', name: '测试' }} sessionId="" defaultModel={{ vision: false } as never} />
    </TooltipProvider></QueryClientProvider></MemoryRouter>)
    fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: transfer({ [ATTACHMENT_MIME]: JSON.stringify({ ...attachment, name: '禁止.png', type: 'image/png' }) }) })
    expect(screen.queryByText('禁止.png')).not.toBeInTheDocument()
  })
})


it('sends the original image and document URLs with their names, without another upload', async () => {
  mount()
  for (const ref of [
    { url: 'https://files.example/original.png', name: '原图.png', type: 'image/png' },
    { url: 'https://files.example/original.pdf', name: '资料.pdf', type: 'application/pdf' },
  ]) fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: transfer({ [ATTACHMENT_MIME]: JSON.stringify(ref) }) })
  fireEvent.click(screen.getByRole('button', { name: '发送消息' }))
  await waitFor(() => expect(openAgentChatStream).toHaveBeenCalled())
  const payload = vi.mocked(openAgentChatStream).mock.calls[0][0]
  expect(payload.content).toEqual([
    { type: 'image_url', text: '', name: '原图.png', image_url: { URL: 'https://files.example/original.png' } },
    { type: 'file_url', text: '', name: '资料.pdf', file_url: { URL: 'https://files.example/original.pdf' } },
  ])
  expect(uploadFileDirectlyToQiniu).not.toHaveBeenCalled()
})

it('still uploads local files dropped from the desktop', async () => {
  const createObjectURL = vi.fn().mockReturnValue('blob:local')
  Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true })
  mount()
  fireEvent.drop(screen.getByRole('textbox'), { dataTransfer: transfer({}, [new File(['hello'], '本地.txt', { type: 'text/plain' })]) })
  expect(screen.getByText('本地.txt')).toBeInTheDocument()
  await waitFor(() => expect(screen.queryByText('上传中')).not.toBeInTheDocument())
  expect(uploadFileDirectlyToQiniu).toHaveBeenCalledOnce()
})
