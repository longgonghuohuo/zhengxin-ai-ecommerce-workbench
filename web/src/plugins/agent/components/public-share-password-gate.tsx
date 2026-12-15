/**
 * 免登录分享口令门
 * 当对外分享被设为「口令访问」且尚未通过校验时展示。
 * 校验成功后，password 通过 onUnlocked 回传给父级暂存（state + sessionStorage）。
 */
import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Lock, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { verifyShareAccess } from '../api/public-chat'

interface PublicSharePasswordGateProps {
  shareCode: string
  agentName?: string | null
  agentAvatar?: string | null
  onUnlocked: (password: string) => void
}

export function PublicSharePasswordGate({
  shareCode,
  agentName,
  agentAvatar,
  onUnlocked,
}: PublicSharePasswordGateProps) {
  const [password, setPassword] = useState('')

  const verifyMutation = useMutation({
    mutationFn: () => verifyShareAccess(shareCode, password),
    onSuccess: () => {
      onUnlocked(password)
    },
  })

  const errorMessage =
    verifyMutation.error instanceof Error ? verifyMutation.error.message : '口令错误，请重试'

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault()
    if (!password.trim() || verifyMutation.isPending) return
    verifyMutation.mutate()
  }

  const isImageAvatar = Boolean(
    agentAvatar &&
      (agentAvatar.startsWith('http') || agentAvatar.startsWith('/') || agentAvatar.length > 10)
  )

  return (
    <div className="flex min-h-[100dvh] items-center justify-center bg-muted/20 px-4">
      <Card className="w-full max-w-sm">
        <CardHeader className="items-center space-y-3 text-center">
          <div className="flex h-14 w-14 items-center justify-center rounded-full bg-primary/10">
            {agentAvatar ? (
              isImageAvatar ? (
                <img
                  src={agentAvatar}
                  alt={agentName || 'Agent'}
                  className="h-full w-full rounded-full object-cover"
                />
              ) : (
                <span className="text-2xl">{agentAvatar}</span>
              )
            ) : (
              <Lock className="h-6 w-6 text-primary" />
            )}
          </div>
          <CardTitle className="text-xl">需要访问口令</CardTitle>
          <CardDescription>
            {agentName ? `「${agentName}」` : '该分享'}已开启口令保护，请输入口令后访问
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form className="space-y-3" onSubmit={handleSubmit}>
            <Input
              type="password"
              autoFocus
              value={password}
              placeholder="请输入访问口令"
              onChange={(event) => {
                setPassword(event.target.value)
                if (verifyMutation.isError) verifyMutation.reset()
              }}
            />
            {verifyMutation.isError && (
              <p className="text-sm text-destructive">{errorMessage}</p>
            )}
            <Button
              type="submit"
              className="w-full"
              disabled={!password.trim() || verifyMutation.isPending}
            >
              {verifyMutation.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              进入
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
