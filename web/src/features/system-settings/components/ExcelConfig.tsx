/**
 * Excel配置组件
 */

import React from 'react'
import { UseFormReturn } from 'react-hook-form'
import { Input } from '@/components/ui/input'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import type { SystemConfig } from '../types'

interface ExcelConfigProps {
  form: UseFormReturn<SystemConfig>
}

export function ExcelConfigComponent({ form }: ExcelConfigProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <FormField
          control={form.control}
          name="excel.dir"
          render={({ field }) => (
            <FormItem>
              <FormLabel>合成目标地址</FormLabel>
              <FormControl>
                <Input placeholder="请输入合成目标地址" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>
    </div>
  )
}
