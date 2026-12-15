export interface AvatarUploadProps {
  value?: string
  onChange?: (url: string) => void
  onRemove?: () => void
  className?: string
  size?: 'sm' | 'md' | 'lg'
  disabled?: boolean
  placeholder?: string
}
