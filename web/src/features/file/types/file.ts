// ================= 文件管理基础类型 =================

/**
 * 文件信息
 */
export interface NuwaFile {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  url: string
  tag: string
  key: string
  classId: number
}

/**
 * 文件分类
 */
export interface FileCategory {
  ID: number
  CreatedAt: string
  UpdatedAt: string
  name: string
  pid: number
  children?: FileCategory[]
}

/**
 * 文件上传响应
 */
export interface FileUploadResponse {
  file: {
    url: string
    name: string
    size: number
    type: string
    path: string
    key: string
    classId: number
  }
}

// ================= 文件管理请求/响应类型 =================

/**
 * 文件列表请求参数
 */
export interface FileListRequest {
  page: number
  pageSize: number
  keyword?: string
  classId?: number
}

/**
 * 文件列表响应
 */
export interface FileListResponse {
  list: NuwaFile[]
  total: number
  page: number
  pageSize: number
}

/**
 * 删除文件请求
 */
export interface DeleteFileRequest {
  ID: number
}

/**
 * 编辑文件名请求
 */
export interface EditFileNameRequest {
  ID: number
  name: string
  url: string
  tag: string
  key: string
  classId: number
}

/**
 * URL导入项
 */
export interface ImportUrlItem {
  name: string
  url: string
  classId: number
  tag: string
  key: string
}

/**
 * URL导入请求
 */
export interface ImportUrlRequest extends Array<ImportUrlItem> {}

/**
 * 文件分类请求
 */
export interface CategoryRequest {
  ID?: number
  pid: number
  name: string
}

/**
 * 删除分类请求
 */
export interface DeleteCategoryRequest {
  id: number
}

// ================= 文件管理UI类型 =================

/**
 * 搜索参数
 */
export interface FileSearchParams {
  keyword?: string
  classId: number
}

/**
 * 分页参数
 */
export interface FilePaginationParams {
  page: number
  pageSize: number
  total: number
}

/**
 * 文件管理状态
 */
export interface FileManagementState {
  // 文件列表
  files: NuwaFile[]
  loading: boolean

  // 分页
  pagination: FilePaginationParams

  // 搜索
  searchParams: FileSearchParams

  // 分类
  categories: FileCategory[]
  categoriesLoading: boolean

  // 选中的分类
  selectedCategory: FileCategory | null

  // 对话框状态
  categoryDialogVisible: boolean
  categoryFormData: CategoryRequest

  // 操作方法
  fetchFiles: (params?: Partial<FileListRequest>) => Promise<void>
  fetchCategories: () => Promise<void>
  deleteFile: (file: NuwaFile) => Promise<void>
  editFileName: (file: NuwaFile, newName: string) => Promise<void>
  importUrls: (urls: string, classId: number) => Promise<void>
  addCategory: (category: CategoryRequest) => Promise<void>
  editCategory: (category: CategoryRequest) => Promise<void>
  deleteCategory: (id: number) => Promise<void>

  // UI 操作
  setSearchKeyword: (keyword: string) => void
  setSelectedCategory: (category: FileCategory | null) => void
  setPage: (page: number) => void
  setPageSize: (pageSize: number) => void
  openCategoryDialog: (category?: FileCategory) => void
  closeCategoryDialog: () => void
}

/**
 * 文件上传组件属性
 */
export interface FileUploadProps {
  classId: number
  onSuccess: () => void
  accept?: string
  maxSize?: number
  multiple?: boolean
}

/**
 * 文件预览组件属性
 */
export interface FilePreviewProps {
  file: NuwaFile
  size?: 'small' | 'medium' | 'large'
}

/**
 * 文件操作按钮属性
 */
export interface FileActionProps {
  file: NuwaFile
  onEdit: (file: NuwaFile, newName: string) => void
  onDelete: (file: NuwaFile) => void
  onDownload: (file: NuwaFile) => void
}

/**
 * 分类树组件属性
 */
export interface CategoryTreeProps {
  categories: FileCategory[]
  selectedId: number
  onSelect: (category: FileCategory) => void
  onAdd: (parentCategory: FileCategory) => void
  onEdit: (category: FileCategory) => void
  onDelete: (id: number) => void
  loading?: boolean
}

/**
 * 分类表单属性
 */
export interface CategoryFormProps {
  visible: boolean
  categories: FileCategory[]
  initialData?: CategoryRequest
  onSubmit: (data: CategoryRequest) => void
  onCancel: () => void
}
