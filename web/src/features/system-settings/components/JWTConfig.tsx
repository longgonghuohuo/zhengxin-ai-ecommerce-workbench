/**
 * JWT配置组件
 */

import React, { useState } from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Shield, Key } from 'lucide-react'
import type { SystemConfig } from '../types'

interface JWTConfigProps {
  form: UseFormReturn<SystemConfig>
  onGenerateJWTKey: () => void
}

export function JWTConfigComponent({ form, onGenerateJWTKey }: JWTConfigProps) {
  const [showPassword, setShowPassword] = useState(false)

  return (
    <div className="space-y-6">
      <FormField
        control={form.control}
        name="jwt.signing-key"
        render={({ field }) => (
          <FormItem>
            <FormLabel className="flex items-center gap-2">
              <Shield className="h-4 w-4" />
              jwt签名
            </FormLabel>
            <div className="flex gap-2">
              <FormControl>
                <div className="relative flex-1">
                  <Input
                    type={showPassword ? 'text' : 'password'}
                    {...field}
                    placeholder="请输入jwt签名"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="absolute right-0 top-0 h-full px-3 py-2 hover:bg-transparent"
                    onClick={() => setShowPassword(!showPassword)}
                  >
                    {showPassword ? <Key className="h-4 w-4" /> : <Shield className="h-4 w-4" />}
                  </Button>
                </div>
              </FormControl>
              <Button type="button" variant="outline" onClick={onGenerateJWTKey}>
                生成
              </Button>
            </div>
            <FormMessage />
          </FormItem>
        )}
      />

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <FormField
          control={form.control}
          name="jwt.expires-time"
          render={({ field }) => (
            <FormItem>
              <FormLabel>有效期</FormLabel>
              <FormControl>
                <Input placeholder="请输入有效期" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="jwt.buffer-time"
          render={({ field }) => (
            <FormItem>
              <FormLabel>缓冲期</FormLabel>
              <FormControl>
                <Input placeholder="请输入缓冲期" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="jwt.issuer"
          render={({ field }) => (
            <FormItem>
              <FormLabel>签发者</FormLabel>
              <FormControl>
                <Input placeholder="请输入签发者" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
    </div>
  )
}
