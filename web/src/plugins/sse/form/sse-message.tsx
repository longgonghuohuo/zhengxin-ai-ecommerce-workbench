import React, { useState, useEffect, useCallback } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useToast } from '@/hooks/use-toast'
import { ArrowLeft, Save } from 'lucide-react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { createSSEMessage, updateSSEMessage, findSSEMessage } from '../api/sse-message'
import type { SSEMessage, MessageType } from '../types/sse-message'
import { MESSAGE_TYPE_OPTIONS } from '../types/sse-message'

interface SSEMessageFormProps {
  className?: string
}

export const SSEMessageForm: React.FC<SSEMessageFormProps> = ({ className }) => {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { toast } = useToast()

  const [btnLoading, setBtnLoading] = useState<boolean>(false)
  const [type, setType] = useState<'create' | 'update'>('create')
  const [formData, setFormData] = useState<SSEMessage>({
    title: '',
    content: '',
    type: 'primary',
    senderId: 0,
    recipientId: 0,
  })

  // 表单验证
  const validateForm = () => {
    if (!formData.title?.trim()) {
      toast({
        title: '错误',
        description: '请输入消息标题',
        variant: 'destructive',
      })
      return false
    }

    if (!formData.content?.trim()) {
      toast({
        title: '错误',
        description: '请输入消息内容',
        variant: 'destructive',
      })
      return false
    }

    if (!formData.type) {
      toast({
        title: '错误',
        description: '请选择消息类型',
        variant: 'destructive',
      })
      return false
    }

    return true
  }

  // 初始化方法
  const init = useCallback(async () => {
    const id = searchParams.get('id')

    if (id) {
      try {
        const response = await findSSEMessage({ ID: parseInt(id) })
        setFormData(response)
        setType('update')
      } catch (error) {
        console.error('获取消息详情失败:', error)
        toast({
          title: '错误',
          description: '获取消息详情失败',
          variant: 'destructive',
        })
      }
    } else {
      setType('create')
    }
  }, [searchParams, toast])

  // 保存按钮
  const handleSave = async () => {
    if (!validateForm()) return

    try {
      setBtnLoading(true)

      switch (type) {
        case 'create':
          await createSSEMessage(formData)
          break
        case 'update':
          await updateSSEMessage(formData)
          break
        default:
          await createSSEMessage(formData)
          break
      }

      toast({
        title: '成功',
        description: '保存成功',
      })
      // 可以根据需要决定是否返回上一页
      // navigate(-1)
    } catch (error) {
      console.error('保存失败:', error)
      toast({
        title: '错误',
        description: '保存失败',
        variant: 'destructive',
      })
    } finally {
      setBtnLoading(false)
    }
  }

  // 返回按钮
  const handleBack = () => {
    navigate(-1)
  }

  useEffect(() => {
    init()
  }, [init])

  return (
    <div className={`p-6 ${className || ''}`}>
      <Card className="max-w-2xl mx-auto">
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-2xl">SSE消息表单</CardTitle>
              <CardDescription className="mt-2">
                {type === 'create' ? '创建新的SSE消息事件' : '编辑SSE消息事件'}
              </CardDescription>
            </div>
            <Button variant="outline" onClick={handleBack}>
              <ArrowLeft className="w-4 h-4 mr-2" />
              返回
            </Button>
          </div>
        </CardHeader>

        <CardContent className="space-y-6">
          <div className="space-y-2">
            <Label htmlFor="title">
              标题 <span className="text-red-500">*</span>
            </Label>
            <Input
              id="title"
              value={formData.title || ''}
              onChange={(e) => setFormData({ ...formData, title: e.target.value })}
              placeholder="请输入消息标题"
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="content">
              内容 <span className="text-red-500">*</span>
            </Label>
            <Textarea
              id="content"
              rows={6}
              value={formData.content || ''}
              onChange={(e) => setFormData({ ...formData, content: e.target.value })}
              placeholder="请输入消息内容"
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="type">
              消息类型 <span className="text-red-500">*</span>
            </Label>
            <Select
              value={formData.type}
              onValueChange={(value: MessageType) => setFormData({ ...formData, type: value })}
            >
              <SelectTrigger>
                <SelectValue placeholder="选择消息类型" />
              </SelectTrigger>
              <SelectContent>
                {MESSAGE_TYPE_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label htmlFor="recipientId">接收者ID</Label>
            <Input
              id="recipientId"
              type="number"
              min={0}
              value={formData.recipientId || ''}
              onChange={(e) =>
                setFormData({ ...formData, recipientId: parseInt(e.target.value) || 0 })
              }
              placeholder="请输入接收者ID，留空为广播消息"
            />
            <p className="text-sm text-muted-foreground">留空或为0时发送广播消息给所有用户</p>
          </div>

          <div className="flex gap-3 pt-4">
            <Button onClick={handleSave} disabled={btnLoading} className="flex-1">
              <Save className="w-4 h-4 mr-2" />
              {btnLoading ? '保存中...' : '保存'}
            </Button>
            <Button variant="outline" onClick={handleBack}>
              取消
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

export default SSEMessageForm
