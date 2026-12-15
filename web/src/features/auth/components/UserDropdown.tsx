import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { User, Settings, LogOut, Shield, Mail, Phone, ChevronDown } from 'lucide-react'
import { useAuthStore } from '@/store/auth.store'
import type { UserDropdownProps } from '../types'

export function UserDropdown({ user, onLogout, onProfile, onSettings }: UserDropdownProps) {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)

  const handleProfile = () => {
    setOpen(false)
    if (onProfile) {
      onProfile()
    } else {
      navigate('/profile')
    }
  }

  const handleLogout = () => {
    setOpen(false)
    onLogout()
  }

  // 获取用户名首字母作为头像fallback
  const getInitials = (name: string) => {
    return name
      .split(' ')
      .map((n) => n[0])
      .join('')
      .toUpperCase()
      .slice(0, 2)
  }

  return (
    <DropdownMenu open={open} onOpenChange={setOpen}>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" className="relative h-10 w-auto px-2 rounded-full hover:bg-accent">
          <div className="flex items-center gap-2">
            <Avatar className="h-8 w-8">
              <AvatarImage src={user.headerImg} alt={user.nickName} />
              <AvatarFallback className="text-xs">
                {getInitials(user.nickName || user.userName)}
              </AvatarFallback>
            </Avatar>
            <div className="hidden md:flex flex-col items-start">
              <span className="text-sm font-medium">{user.nickName || user.userName}</span>
              <span className="text-xs text-muted-foreground">
                {user.authority?.authorityName || '普通用户'}
              </span>
            </div>
            <ChevronDown className="h-4 w-4 text-muted-foreground" />
          </div>
        </Button>
      </DropdownMenuTrigger>

      <DropdownMenuContent className="w-80" align="end" forceMount>
        {/* 用户信息头部 */}
        <DropdownMenuLabel className="font-normal">
          <div className="flex flex-col space-y-3 p-2">
            <div className="flex items-center gap-3">
              <Avatar className="h-12 w-12">
                <AvatarImage src={user.headerImg} alt={user.nickName} />
                <AvatarFallback>{getInitials(user.nickName || user.userName)}</AvatarFallback>
              </Avatar>
              <div className="flex flex-col space-y-1">
                <p className="text-sm font-medium leading-none">{user.nickName || user.userName}</p>
                <p className="text-xs leading-none text-muted-foreground">@{user.userName}</p>
              </div>
            </div>

            {/* 权限标签 */}
            <div className="flex items-center gap-2">
              <Shield className="h-3 w-3 text-muted-foreground" />
              <Badge variant="secondary" className="text-xs">
                {user.authority?.authorityName || '普通用户'}
              </Badge>
            </div>

            {/* 联系信息 */}
            <div className="space-y-1">
              {user.email && (
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <Mail className="h-3 w-3" />
                  <span>{user.email}</span>
                </div>
              )}
              {user.phone && (
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <Phone className="h-3 w-3" />
                  <span>{user.phone}</span>
                </div>
              )}
            </div>
          </div>
        </DropdownMenuLabel>

        <DropdownMenuSeparator />

        {/* 菜单项 */}
        <DropdownMenuItem onClick={handleProfile} className="cursor-pointer">
          <User className="mr-2 h-4 w-4" />
          <span>个人资料</span>
        </DropdownMenuItem>

        <DropdownMenuSeparator />

        <DropdownMenuItem
          onClick={handleLogout}
          className="cursor-pointer text-red-600 focus:text-red-600"
        >
          <LogOut className="mr-2 h-4 w-4" />
          <span>退出登录</span>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

/**
 * 简化版用户头像组件
 * 只显示头像，点击触发下拉菜单
 */
export function UserAvatar() {
  const user = useAuthStore((state) => state.user)
  const logout = useAuthStore((state) => state.logout)

  if (!user) {
    return null
  }

  return <UserDropdown user={user} onLogout={logout} />
}
