import { useEffect, useState, useRef, forwardRef, useImperativeHandle } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import { toast } from 'sonner'
import { Light as SyntaxHighlighter } from 'react-syntax-highlighter'
import { vs2015 as vscDarkPlus, vs as vs } from 'react-syntax-highlighter/dist/esm/styles/hljs'
import go from 'react-syntax-highlighter/dist/esm/languages/hljs/go'
import typescript from 'react-syntax-highlighter/dist/esm/languages/hljs/typescript'
import javascript from 'react-syntax-highlighter/dist/esm/languages/hljs/javascript'
import json from 'react-syntax-highlighter/dist/esm/languages/hljs/json'

SyntaxHighlighter.registerLanguage('go', go)
SyntaxHighlighter.registerLanguage('typescript', typescript)
SyntaxHighlighter.registerLanguage('javascript', javascript)
SyntaxHighlighter.registerLanguage('json', json)
import { useTheme } from '@/store/layout.store'
import {
  File as FileIcon,
  Folder,
  FolderOpen,
  Copy,
  Search,
  Download,
  Maximize2,
} from 'lucide-react'
// 简单的 cn 函数实现
const cn = (...classes: (string | undefined | null | boolean)[]) => {
  return classes.filter(Boolean).join(' ')
}

interface FileNode {
  name: string
  path: string
  type: 'file' | 'folder'
  children?: FileNode[]
  content?: string
}

interface ModernPreviewCodeDialogProps {
  previewCode: Record<string, string>
  isAdd?: boolean
}

export interface ModernPreviewCodeDialogRef {
  selectText: () => void
  copy: () => void
}

const createKey = [
  'enter.go',
  'gorm_biz.go',
  'router_biz.go',
  'api',
  'router',
  'initialize',
  'gen.go',
]

export const ModernPreviewCodeDialog = forwardRef<
  ModernPreviewCodeDialogRef,
  ModernPreviewCodeDialogProps
>(({ previewCode, isAdd = false }, ref) => {
  const [selectedFile, setSelectedFile] = useState<string>('')
  const [expandedFolders, setExpandedFolders] = useState<Set<string>>(new Set())
  const [searchTerm, setSearchTerm] = useState('')
  const [fileTree, setFileTree] = useState<FileNode[]>([])
  const [filteredCode, setFilteredCode] = useState<Record<string, string>>({})
  const codeRef = useRef<HTMLDivElement | null>(null)
  const theme = useTheme()

  // 构建文件树结构
  const buildFileTree = (files: Record<string, string>): FileNode[] => {
    const tree: FileNode[] = []
    const folderMap: Record<string, FileNode> = {}

    Object.entries(files).forEach(([path, content]) => {
      const parts = path.split('/')
      let currentPath = ''

      parts.forEach((part, index) => {
        const isLast = index === parts.length - 1
        const parentPath = currentPath
        currentPath = currentPath ? `${currentPath}/${part}` : part

        if (isLast) {
          // 这是文件
          const fileNode: FileNode = {
            name: part,
            path: currentPath,
            type: 'file',
            content,
          }

          if (parentPath) {
            // 添加到父文件夹
            if (!folderMap[parentPath]) {
              // 父文件夹不存在，创建它
              const parentParts = parentPath.split('/')
              const parentName = parentParts[parentParts.length - 1]
              folderMap[parentPath] = {
                name: parentName,
                path: parentPath,
                type: 'folder',
                children: [],
              }
            }
            folderMap[parentPath].children!.push(fileNode)
          } else {
            // 根级文件
            tree.push(fileNode)
          }
        } else {
          // 这是文件夹
          if (!folderMap[currentPath]) {
            const folderNode: FileNode = {
              name: part,
              path: currentPath,
              type: 'folder',
              children: [],
            }
            folderMap[currentPath] = folderNode

            if (parentPath && folderMap[parentPath]) {
              folderMap[parentPath].children!.push(folderNode)
            } else if (!parentPath) {
              tree.push(folderNode)
            }
          }
        }
      })
    })

    // 递归排序：文件夹在前，文件在后，按名称排序
    const sortTree = (nodes: FileNode[]): FileNode[] => {
      return nodes
        .sort((a, b) => {
          if (a.type !== b.type) {
            return a.type === 'folder' ? -1 : 1
          }
          return a.name.localeCompare(b.name)
        })
        .map((node) => ({
          ...node,
          children: node.children ? sortTree(node.children) : undefined,
        }))
    }

    return sortTree(tree)
  }

  useEffect(() => {
    // 过滤代码
    const filtered: Record<string, string> = {}
    for (const key in previewCode) {
      if (isAdd && createKey.some((createKeyItem) => key.includes(createKeyItem))) {
        continue
      }
      filtered[key] = previewCode[key]
    }
    setFilteredCode(filtered)

    // 构建文件树
    const tree = buildFileTree(filtered)
    setFileTree(tree)

    // 默认展开所有文件夹并选择第一个文件
    const allFolders = new Set<string>()
    const findAllFolders = (nodes: FileNode[]) => {
      nodes.forEach((node) => {
        if (node.type === 'folder') {
          allFolders.add(node.path)
          if (node.children) {
            findAllFolders(node.children)
          }
        }
      })
    }
    findAllFolders(tree)
    setExpandedFolders(allFolders)

    // 选择第一个文件
    const firstFile = Object.keys(filtered)[0]
    if (firstFile && !selectedFile) {
      setSelectedFile(firstFile)
    }
  }, [previewCode, isAdd])

  const getFileLanguage = (filename: string): string => {
    const ext = filename.split('.').pop()?.toLowerCase()
    switch (ext) {
      case 'go':
        return 'go'
      case 'js':
      case 'jsx':
        return 'javascript'
      case 'ts':
      case 'tsx':
        return 'typescript'
      case 'vue':
        return 'javascript'
      case 'html':
        return 'html'
      case 'css':
        return 'css'
      case 'json':
        return 'json'
      case 'yaml':
      case 'yml':
        return 'yaml'
      case 'sql':
        return 'sql'
      case 'md':
        return 'markdown'
      default:
        return 'text'
    }
  }

  const getFileIcon = () => {
    return <FileIcon className="h-4 w-4 text-primary" />
  }

  const toggleFolder = (path: string) => {
    const newExpanded = new Set(expandedFolders)
    if (newExpanded.has(path)) {
      newExpanded.delete(path)
    } else {
      newExpanded.add(path)
    }
    setExpandedFolders(newExpanded)
  }

  const selectText = () => {
    if (!codeRef.current) return

    if (window.getSelection) {
      const selection = window.getSelection()
      const range = document.createRange()
      range.selectNodeContents(codeRef.current)
      selection?.removeAllRanges()
      selection?.addRange(range)
    }
  }

  const copy = () => {
    if (selectedFile && filteredCode[selectedFile]) {
      navigator.clipboard.writeText(filteredCode[selectedFile])
      toast.success('代码已复制到剪贴板')
    }
  }

  const downloadFile = () => {
    if (selectedFile && filteredCode[selectedFile]) {
      const blob = new Blob([filteredCode[selectedFile]], { type: 'text/plain' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = selectedFile.split('/').pop() || 'code.txt'
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
      toast.success('文件下载成功')
    }
  }

  // 暴露方法给父组件
  useImperativeHandle(
    ref,
    () => ({
      selectText,
      copy,
    }),
    [selectedFile]
  )

  // 渲染文件树节点
  const renderTreeNode = (node: FileNode, depth = 0) => {
    const isFolder = node.type === 'folder'
    const isExpanded = expandedFolders.has(node.path)
    const isSelected = selectedFile === node.path
    const paddingLeft = depth * 16 + 8

    // 搜索过滤
    if (searchTerm && !node.name.toLowerCase().includes(searchTerm.toLowerCase())) {
      // 如果是文件夹，检查是否有子文件匹配
      if (isFolder && node.children) {
        const hasMatchingChild = node.children.some(
          (child) =>
            child.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
            (child.type === 'folder' &&
              child.children?.some((grandChild) =>
                grandChild.name.toLowerCase().includes(searchTerm.toLowerCase())
              ))
        )
        if (!hasMatchingChild) return null
      } else {
        return null
      }
    }

    return (
      <div key={node.path}>
        <div
          className={cn(
            'flex items-center gap-2 py-1 px-2 hover:bg-accent cursor-pointer text-sm',
            isSelected && 'bg-accent'
          )}
          style={{ paddingLeft }}
          onClick={() => {
            if (isFolder) {
              toggleFolder(node.path)
            } else {
              setSelectedFile(node.path)
            }
          }}
        >
          {isFolder ? (
            isExpanded ? (
              <FolderOpen className="h-4 w-4 text-yellow-500" />
            ) : (
              <Folder className="h-4 w-4 text-yellow-500" />
            )
          ) : (
            getFileIcon()
          )}
          <span className="truncate flex-1">{node.name}</span>
          {!isFolder && (
            <Badge variant="outline" className="text-xs">
              {getFileLanguage(node.name)}
            </Badge>
          )}
        </div>
        {isFolder && isExpanded && node.children && (
          <div>{node.children.map((child) => renderTreeNode(child, depth + 1))}</div>
        )}
      </div>
    )
  }

  return (
    <div className="flex flex-col lg:flex-row h-[calc(100vh-110px)]">
      {/* 左侧文件树 */}
      <div className="w-full lg:w-80 h-[300px] lg:h-full border-r lg:border-r border-b lg:border-b-0 bg-muted/50">
        <div className="p-3 border-b">
          <div className="relative">
            <Search className="absolute left-2 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索文件..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="pl-8"
            />
          </div>
        </div>
        <ScrollArea className="h-[calc(100%-60px)]">
          <div className="p-2">{fileTree.map((node) => renderTreeNode(node))}</div>
        </ScrollArea>
      </div>

      {/* 右侧代码查看器 */}
      <div className="flex-1 flex flex-col">
        {/* 工具栏 */}
        {selectedFile && (
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between p-3 border-b bg-muted/30 gap-2">
            <div className="flex items-center gap-2 min-w-0 flex-1">
              {getFileIcon()}
              <span className="font-medium text-sm truncate flex-1" title={selectedFile}>
                {selectedFile}
              </span>
              <Badge variant="secondary" className="text-xs flex-shrink-0">
                {getFileLanguage(selectedFile)}
              </Badge>
            </div>
            <div className="flex items-center gap-1 sm:gap-2 flex-shrink-0">
              <Button size="sm" variant="outline" onClick={copy} className="text-xs sm:text-sm">
                <Copy className="h-3 w-3 sm:h-4 sm:w-4 sm:mr-1" />
                <span className="hidden sm:inline">复制</span>
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={downloadFile}
                className="text-xs sm:text-sm"
              >
                <Download className="h-3 w-3 sm:h-4 sm:w-4 sm:mr-1" />
                <span className="hidden sm:inline">下载</span>
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={selectText}
                className="text-xs sm:text-sm"
              >
                <Maximize2 className="h-3 w-3 sm:h-4 sm:w-4 sm:mr-1" />
                <span className="hidden sm:inline">全选</span>
              </Button>
            </div>
          </div>
        )}

        {/* 代码内容 */}
        <div className="flex-1 overflow-hidden">
          {selectedFile && filteredCode[selectedFile] ? (
            <div ref={codeRef} className="h-full overflow-y-auto">
              <SyntaxHighlighter
                language={getFileLanguage(selectedFile)}
                style={theme === 'dark' ? vscDarkPlus : vs}
                showLineNumbers
                customStyle={{
                  margin: 0,
                  fontSize: '13px',
                  lineHeight: '1.6',
                  height: '100%',
                }}
                codeTagProps={{
                  style: {
                    fontSize: '13px',
                    lineHeight: '1.6',
                  },
                }}
              >
                {filteredCode[selectedFile]}
              </SyntaxHighlighter>
            </div>
          ) : (
            <div className="flex items-center justify-center h-full text-muted-foreground">
              <div className="text-center">
                <FileIcon className="h-12 w-12 mx-auto mb-4 opacity-50" />
                <p>选择一个文件来查看代码</p>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
})

ModernPreviewCodeDialog.displayName = 'ModernPreviewCodeDialog'
