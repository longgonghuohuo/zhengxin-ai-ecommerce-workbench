import * as React from 'react'
import type { Value } from 'platejs'
import {
  BlockquotePlugin,
  BoldPlugin,
  H1Plugin,
  H2Plugin,
  H3Plugin,
  ItalicPlugin,
  UnderlinePlugin,
  StrikethroughPlugin,
  CodePlugin,
} from '@platejs/basic-nodes/react'
// import { ListPlugin } from '@platejs/list/react';
import { LinkPlugin } from '@platejs/link/react'
import { ImagePlugin } from '@platejs/media/react'
import { Plate, usePlateEditor } from 'platejs/react'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'
import { useAuthStore } from '@/store/auth.store'

// 导入评论相关插件
import { CommentKit } from '@/components/editor/plugins/comment-kit'
import { SuggestionKit } from '@/components/editor/plugins/suggestion-kit'
import { DiscussionKit } from '@/components/editor/plugins/discussion-kit'
import { FloatingToolbarKit } from '@/components/editor/plugins/floating-toolbar-kit'
import { CommentToolbarButton } from '@/components/ui/comment-toolbar-button'
import { SuggestionToolbarButton } from '@/components/ui/suggestion-toolbar-button'

import { Editor, EditorContainer } from '@/components/ui/editor'
import { FixedToolbar } from '@/components/ui/fixed-toolbar'
import { MarkToolbarButton } from '@/components/ui/mark-toolbar-button'
import { ToolbarButton } from '@/components/ui/toolbar'
import { BlockquoteElementStatic } from '@/components/ui/blockquote-node-static'
import { HeadingElementStatic } from '@/components/ui/heading-node-static'
import { ImageElement } from '@/components/ui/media-image-node'

// 创建专用的标题组件
const H1Element = (props: any) => <HeadingElementStatic variant="h1" {...props} />
const H2Element = (props: any) => <HeadingElementStatic variant="h2" {...props} />
const H3Element = (props: any) => <HeadingElementStatic variant="h3" {...props} />

interface PlateRichEditorProps {
  value?: string
  onChange?: (value: string) => void
  placeholder?: string
  className?: string
  disabled?: boolean
  showToolbar?: boolean
  // 评论功能
  enableComments?: boolean
  currentUserId?: string
  field?: {
    value?: string
    onChange?: (value: string) => void
  }
}

const PlateRichEditor: React.FC<PlateRichEditorProps> = ({
  value = '',
  onChange,
  placeholder = '请输入内容...',
  className,
  disabled = false,
  showToolbar = true,
  enableComments = false,
  currentUserId = 'default-user',
  field,
}) => {
  const fieldValue = field?.value !== undefined ? field.value : value
  const fieldOnChange = field?.onChange || onChange

  // 图片上传处理函数
  const uploadImage = React.useCallback(
    async (dataUrlOrFile: string | ArrayBuffer | File): Promise<string> => {
      let file: File

      // 处理不同的输入类型
      if (dataUrlOrFile instanceof File) {
        file = dataUrlOrFile
      } else {
        // 处理 dataUrl 或 ArrayBuffer，转换为 File
        let dataUrl: string
        if (dataUrlOrFile instanceof ArrayBuffer) {
          // ArrayBuffer 转 base64
          const uint8Array = new Uint8Array(dataUrlOrFile)
          const binaryString = uint8Array.reduce(
            (data, byte) => data + String.fromCharCode(byte),
            ''
          )
          dataUrl = `data:image/png;base64,${btoa(binaryString)}`
        } else {
          dataUrl = dataUrlOrFile as string
        }

        // dataUrl 转 File
        const response = await fetch(dataUrl)
        const blob = await response.blob()
        file = new File([blob], 'pasted-image.png', { type: blob.type })
      }

      const formData = new FormData()
      formData.append('file', file)

      try {
        // 获取token
        const authStore = useAuthStore?.getState?.()
        const token = authStore?.token || localStorage.getItem('token') || ''

        const response = await fetch('/api/fileUploadAndDownload/upload?noSave=1', {
          method: 'POST',
          headers: {
            'x-token': token,
          },
          body: formData,
        })

        const result = await response.json()

        if (result.code === 0 && result.data?.file?.url) {
          return result.data.file.url
        } else {
          throw new Error(result.msg || '上传失败')
        }
      } catch (error) {
        console.error('图片上传失败:', error)
        toast.error('图片上传失败')
        throw error
      }
    },
    []
  )

  // 解析初始值
  const initialValue: Value = React.useMemo(() => {
    if (!fieldValue) {
      return [
        {
          type: 'p',
          children: [{ text: '' }],
        },
      ]
    }

    try {
      return JSON.parse(fieldValue)
    } catch {
      // 如果解析失败，处理纯文本 - 支持换行符
      const lines = fieldValue.split('\n')
      return lines.map((line) => ({
        type: 'p',
        children: [{ text: line }],
      }))
    }
  }, [fieldValue])

  // 动态构建插件列表
  const plugins = React.useMemo(() => {
    const basePlugins = [
      BoldPlugin,
      ItalicPlugin,
      UnderlinePlugin,
      StrikethroughPlugin,
      CodePlugin,
      H1Plugin.withComponent(H1Element),
      H2Plugin.withComponent(H2Element),
      H3Plugin.withComponent(H3Element),
      BlockquotePlugin.withComponent(BlockquoteElementStatic),
      // ListPlugin,
      LinkPlugin,
      ImagePlugin.extend({
        options: {
          uploadImage,
        },
      }).withComponent(ImageElement),
    ]

    // 根据配置添加评论插件 (不添加建议插件)
    const collaborationPlugins = []
    if (enableComments) {
      collaborationPlugins.push(...DiscussionKit)
      collaborationPlugins.push(...CommentKit)
      // 添加浮动工具栏以支持选中文本后的评论功能
      collaborationPlugins.push(...FloatingToolbarKit)
      // 注意：不添加 SuggestionKit 以禁用建议功能
    }

    return [...basePlugins, ...collaborationPlugins]
  }, [enableComments, uploadImage])

  // 创建编辑器实例
  const editor = usePlateEditor({
    plugins,
    // 使用 value 工厂函数，每次重新计算
    value: () => initialValue,
  })

  // 当 fieldValue 变化时更新编辑器内容
  React.useEffect(() => {
    if (editor && fieldValue !== undefined) {
      const currentValue = JSON.stringify(editor.children)
      const newValue = JSON.stringify(initialValue)

      if (currentValue !== newValue) {
        editor.tf.setValue(initialValue)
      }
    }
  }, [editor, fieldValue, initialValue])

  // 处理图片文件选择
  const handleImageUpload = React.useCallback(
    async (event: React.ChangeEvent<HTMLInputElement>) => {
      const files = event.target.files
      if (!files || files.length === 0) return

      const file = files[0]
      if (!file.type.startsWith('image/')) {
        toast.error('请选择图片文件')
        return
      }

      try {
        const url = await uploadImage(file)
        // 直接插入图片节点
        editor.tf.insertNodes([
          {
            type: 'img',
            url,
            alt: file.name,
            children: [{ text: '' }],
          },
        ])
        toast.success('图片插入成功')
      } catch (error) {
        console.error('图片上传失败:', error)
        toast.error('图片上传失败')
      } finally {
        // 清空input值，允许重复选择同一文件
        if (event.target) {
          event.target.value = ''
        }
      }
    },
    [uploadImage, editor]
  )

  const editorContent = (
    <>
      <Plate
        editor={editor}
        onChange={({ value }) => {
          const serializedValue = JSON.stringify(value)
          fieldOnChange?.(serializedValue)
        }}
      >
        {showToolbar && !disabled && (
          <FixedToolbar className="flex justify-start gap-1 rounded-t-lg border-b p-2 bg-secondary">
            <ToolbarButton onClick={() => editor.tf.h1.toggle()}>H1</ToolbarButton>
            <ToolbarButton onClick={() => editor.tf.h2.toggle()}>H2</ToolbarButton>
            <ToolbarButton onClick={() => editor.tf.h3.toggle()}>H3</ToolbarButton>
            <ToolbarButton onClick={() => editor.tf.blockquote.toggle()}>Quote</ToolbarButton>
            <div className="w-px h-6 bg-muted mx-1" />
            <MarkToolbarButton nodeType="bold" tooltip="粗体 (⌘+B)">
              B
            </MarkToolbarButton>
            <MarkToolbarButton nodeType="italic" tooltip="斜体 (⌘+I)">
              I
            </MarkToolbarButton>
            <MarkToolbarButton nodeType="underline" tooltip="下划线 (⌘+U)">
              U
            </MarkToolbarButton>
            <MarkToolbarButton nodeType="strikethrough" tooltip="删除线">
              S
            </MarkToolbarButton>
            <MarkToolbarButton nodeType="code" tooltip="行内代码">
              Code
            </MarkToolbarButton>
            <div className="w-px h-6 bg-muted mx-1" />
            {/* <ToolbarButton onClick={() => editor.tf.toggleList?.({ type: 'ul' })}>• List</ToolbarButton>
            <ToolbarButton onClick={() => editor.tf.toggleList?.({ type: 'ol' })}>1. List</ToolbarButton> */}
            <ToolbarButton onClick={() => document.getElementById('image-upload-input')?.click()}>
              📷 图片
            </ToolbarButton>

            {/* 评论按钮 */}
            {enableComments && (
              <>
                <div className="w-px h-6 bg-muted mx-1" />
                <CommentToolbarButton />
              </>
            )}
            <div className="flex-1" />
            {initialValue.length > 1 && (
              <ToolbarButton
                className="px-2"
                onClick={() => editor.tf.setValue([{ type: 'p', children: [{ text: '' }] }])}
              >
                清空
              </ToolbarButton>
            )}
          </FixedToolbar>
        )}

        <EditorContainer
          className={cn(
            'relative min-h-[300px] w-full border bg-background px-3 py-2',
            showToolbar && !disabled ? 'rounded-b-md border-t-0' : 'rounded-md',
            'focus-within:ring-2 focus-within:ring-ring focus-within:ring-offset-2',
            disabled && 'cursor-not-allowed opacity-50'
          )}
        >
          <Editor
            placeholder={placeholder}
            readOnly={disabled}
            className="min-h-[280px] outline-none focus:outline-none"
          />
        </EditorContainer>
      </Plate>

      {/* 隐藏的图片上传input */}
      <input
        id="image-upload-input"
        type="file"
        accept="image/*"
        onChange={handleImageUpload}
        style={{ display: 'none' }}
      />
    </>
  )

  // 否则直接返回编辑器
  return <div className={cn('w-full', className)}>{editorContent}</div>
}

export default PlateRichEditor
