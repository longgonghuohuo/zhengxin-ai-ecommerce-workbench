import React from 'react'
import { useForm } from 'react-hook-form'
import { Form, FormControl, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { SearchIcon, RefreshCwIcon } from 'lucide-react'

interface UserSearchValues {
  username?: string
  nickname?: string
  phone?: string
  email?: string
}

interface UserSearchProps {
  onSearch: (values: UserSearchValues) => void
  isLoading?: boolean
}

export function UserSearch({ onSearch, isLoading = false }: UserSearchProps) {
  // 创建表单
  const form = useForm<UserSearchValues>({
    defaultValues: {
      username: '',
      nickname: '',
      phone: '',
      email: '',
    },
  })

  // 处理搜索
  const handleSubmit = (values: UserSearchValues) => {
    // 过滤掉空字符串
    const filteredValues = Object.fromEntries(
      Object.entries(values).filter(([_, value]) => value && value.trim() !== '')
    )

    onSearch(filteredValues as UserSearchValues)
  }

  // 重置搜索
  const handleReset = () => {
    form.reset()
    onSearch({})
  }

  return (
    <div className="bg-muted/40 p-4 rounded-md mb-6">
      <Form {...form}>
        <form onSubmit={form.handleSubmit(handleSubmit)}>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-4">
            <FormField
              control={form.control}
              name="username"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>用户名</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入用户名" {...field} disabled={isLoading} />
                  </FormControl>
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="nickname"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>昵称</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入昵称" {...field} disabled={isLoading} />
                  </FormControl>
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="phone"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>手机号</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入手机号" {...field} disabled={isLoading} />
                  </FormControl>
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>邮箱</FormLabel>
                  <FormControl>
                    <Input placeholder="请输入邮箱" {...field} disabled={isLoading} />
                  </FormControl>
                </FormItem>
              )}
            />
          </div>

          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={handleReset} disabled={isLoading}>
              <RefreshCwIcon className="h-4 w-4 mr-1" />
              重置
            </Button>
            <Button type="submit" disabled={isLoading}>
              <SearchIcon className="h-4 w-4 mr-1" />
              查询
            </Button>
          </div>
        </form>
      </Form>
    </div>
  )
}
