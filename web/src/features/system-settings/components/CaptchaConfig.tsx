/**
 * 验证码配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import type { SystemConfig } from '../types'

interface CaptchaConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function CaptchaConfigComponent({ form }: CaptchaConfigProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <FormField
          control={form.control}
          name="captcha.key-long"
          render={({ field }) => (
            <FormItem>
              <FormLabel>字符长度</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min="4"
                  max="6"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="captcha.img-width"
          render={({ field }) => (
            <FormItem>
              <FormLabel>图片宽度</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="captcha.img-height"
          render={({ field }) => (
            <FormItem>
              <FormLabel>图片高度</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  {...field}
                  onChange={(e) => field.onChange(Number(e.target.value))}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
    </div>
  )
}
