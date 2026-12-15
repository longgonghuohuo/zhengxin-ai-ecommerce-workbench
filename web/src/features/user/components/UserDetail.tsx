import React from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { PencilIcon, KeyIcon } from 'lucide-react'
import type { NuwaUser } from '../types/user'

interface UserDetailProps {
  user: NuwaUser
  onEdit: (user: NuwaUser) => void
  onResetPassword: (user: NuwaUser) => void
}

export function UserDetail({ user, onEdit, onResetPassword }: UserDetailProps) {
  // 获取用户头像的首字母
  const getInitials = (name: string) => {
    return name ? name.charAt(0).toUpperCase() : '?'
  }

  // 格式化日期
  const formatDate = (dateString?: string) => {
    if (!dateString) return '未知'
    return new Date(dateString).toLocaleString('zh-CN')
  }

  return (
    <Card>
      <CardHeader className="pb-2">
        <div className="flex justify-between items-center">
          <div>
            <CardTitle>用户详情</CardTitle>
            <CardDescription>查看用户信息和权限</CardDescription>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" onClick={() => onEdit(user)}>
              <PencilIcon className="h-4 w-4 mr-1" />
              编辑
            </Button>
            <Button variant="outline" size="sm" onClick={() => onResetPassword(user)}>
              <KeyIcon className="h-4 w-4 mr-1" />
              重置密码
            </Button>
          </div>
        </div>
      </CardHeader>

      <CardContent>
        <div className="flex flex-col md:flex-row gap-6">
          {/* 用户基本信息 */}
          <div className="md:w-1/3 space-y-4">
            <div className="flex flex-col items-center">
              <Avatar className="h-24 w-24 mb-2">
                <AvatarImage src={user.headerImg} alt={user.nickName} />
                <AvatarFallback className="text-xl">{getInitials(user.nickName)}</AvatarFallback>
              </Avatar>
              <h3 className="text-lg font-medium">{user.nickName}</h3>
              <p className="text-sm text-muted-foreground">{user.userName}</p>
              <div className="mt-1">
                {user.enable === 1 ? (
                  <Badge variant="outline" className="bg-green-50 text-green-700 border-green-200">
                    正常
                  </Badge>
                ) : (
                  <Badge variant="outline" className="bg-red-50 text-red-700 border-red-200">
                    已冻结
                  </Badge>
                )}
              </div>
            </div>

            <div className="border rounded-md p-4 space-y-2">
              <h4 className="text-sm font-medium">联系方式</h4>
              <div className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
                <span className="text-muted-foreground">手机：</span>
                <span>{user.phone || '未设置'}</span>
                <span className="text-muted-foreground">邮箱：</span>
                <span>{user.email || '未设置'}</span>
              </div>
            </div>
          </div>

          {/* 用户详细信息 */}
          <div className="md:w-2/3 space-y-4">
            <div className="border rounded-md p-4">
              <h4 className="text-sm font-medium mb-2">基本信息</h4>
              <dl className="grid grid-cols-1 md:grid-cols-2 gap-x-4 gap-y-2 text-sm">
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">用户ID：</dt>
                  <dd>{user.ID}</dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">UUID：</dt>
                  <dd className="truncate">{user.UUID}</dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">用户名：</dt>
                  <dd>{user.userName}</dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">昵称：</dt>
                  <dd>{user.nickName}</dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">创建时间：</dt>
                  <dd>{formatDate(user.CreatedAt)}</dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">更新时间：</dt>
                  <dd>{formatDate(user.UpdatedAt)}</dd>
                </div>
              </dl>
            </div>

            <div className="border rounded-md p-4">
              <h4 className="text-sm font-medium mb-2">角色信息</h4>
              <dl className="grid grid-cols-1 gap-y-2 text-sm">
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">主要角色：</dt>
                  <dd>
                    <Badge variant="secondary">
                      {user.authority?.authorityName || `未知角色(${user.authorityId})`}
                    </Badge>
                  </dd>
                </div>
                <div className="grid grid-cols-[120px_1fr]">
                  <dt className="text-muted-foreground">所有角色：</dt>
                  <dd className="flex flex-wrap gap-1">
                    {user.authorities && user.authorities.length > 0 ? (
                      user.authorities.map((auth) => (
                        <Badge key={auth.authorityId} variant="outline">
                          {auth.authorityName}
                        </Badge>
                      ))
                    ) : (
                      <span className="text-muted-foreground">无</span>
                    )}
                  </dd>
                </div>
              </dl>
            </div>

            {user.originSetting && Object.keys(user.originSetting).length > 0 && (
              <div className="border rounded-md p-4">
                <h4 className="text-sm font-medium mb-2">用户配置</h4>
                <pre className="text-xs bg-muted p-2 rounded-md overflow-x-auto">
                  {JSON.stringify(user.originSetting, null, 2)}
                </pre>
              </div>
            )}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
