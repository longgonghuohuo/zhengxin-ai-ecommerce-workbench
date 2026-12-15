/**
 * 个人中心模块自定义hooks
 */

import { useState, useCallback } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import * as profileAPI from '../api'
import type {
  ChangePasswordRequest,
  UpdateProfileRequest,
  ChangePhoneRequest,
  ChangeEmailRequest,
  UserSkill,
} from '../types'

/**
 * 个人信息管理Hook
 */
export function useProfile() {
  const queryClient = useQueryClient()

  // 获取个人信息
  const {
    data: profile,
    isLoading,
    error,
    refetch,
  } = useQuery({
    queryKey: ['profile'],
    queryFn: profileAPI.getProfile,
    staleTime: 5 * 60 * 1000, // 5分钟
  })

  // 更新个人信息
  const updateMutation = useMutation({
    mutationFn: profileAPI.updateProfile,
    onSuccess: () => {
      toast.success('个人信息更新成功')
      queryClient.invalidateQueries({ queryKey: ['profile'] })
    },
    onError: (error: Error) => {
      toast.error(`更新失败: ${error.message}`)
    },
  })

  return {
    profile,
    isLoading,
    error,
    refetch,
    updateProfile: updateMutation.mutate,
    isUpdating: updateMutation.isPending,
  }
}

/**
 * 密码管理Hook
 */
export function usePasswordManagement() {
  const [isDialogOpen, setIsDialogOpen] = useState(false)

  const changePasswordMutation = useMutation({
    mutationFn: profileAPI.changePassword,
    onSuccess: () => {
      toast.success('密码修改成功')
      setIsDialogOpen(false)
    },
    onError: (error: Error) => {
      toast.error(`密码修改失败: ${error.message}`)
    },
  })

  const changePassword = useCallback(
    (data: ChangePasswordRequest) => {
      changePasswordMutation.mutate(data)
    },
    [changePasswordMutation]
  )

  return {
    isDialogOpen,
    setIsDialogOpen,
    changePassword,
    isChanging: changePasswordMutation.isPending,
  }
}

/**
 * 手机号管理Hook
 */
export function usePhoneManagement() {
  const [isDialogOpen, setIsDialogOpen] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const queryClient = useQueryClient()

  // 发送验证码
  const sendCodeMutation = useMutation({
    mutationFn: (phone: string) =>
      profileAPI.sendVerificationCode({
        target: phone,
        type: 'phone',
      }),
    onSuccess: () => {
      toast.success('验证码发送成功')
      // 开始倒计时
      setCountdown(60)
      const timer = setInterval(() => {
        setCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer)
            return 0
          }
          return prev - 1
        })
      }, 1000)
    },
    onError: (error: Error) => {
      toast.error(`验证码发送失败: ${error.message}`)
    },
  })

  // 修改手机号
  const changePhoneMutation = useMutation({
    mutationFn: profileAPI.changePhone,
    onSuccess: () => {
      toast.success('手机号修改成功')
      setIsDialogOpen(false)
      queryClient.invalidateQueries({ queryKey: ['profile'] })
    },
    onError: (error: Error) => {
      toast.error(`手机号修改失败: ${error.message}`)
    },
  })

  return {
    isDialogOpen,
    setIsDialogOpen,
    countdown,
    sendCode: sendCodeMutation.mutate,
    changePhone: changePhoneMutation.mutate,
    isSendingCode: sendCodeMutation.isPending,
    isChanging: changePhoneMutation.isPending,
  }
}

/**
 * 邮箱管理Hook
 */
export function useEmailManagement() {
  const [isDialogOpen, setIsDialogOpen] = useState(false)
  const [countdown, setCountdown] = useState(0)
  const queryClient = useQueryClient()

  // 发送验证码
  const sendCodeMutation = useMutation({
    mutationFn: (email: string) =>
      profileAPI.sendVerificationCode({
        target: email,
        type: 'email',
      }),
    onSuccess: () => {
      toast.success('验证码发送成功')
      // 开始倒计时
      setCountdown(60)
      const timer = setInterval(() => {
        setCountdown((prev) => {
          if (prev <= 1) {
            clearInterval(timer)
            return 0
          }
          return prev - 1
        })
      }, 1000)
    },
    onError: (error: Error) => {
      toast.error(`验证码发送失败: ${error.message}`)
    },
  })

  // 修改邮箱
  const changeEmailMutation = useMutation({
    mutationFn: profileAPI.changeEmail,
    onSuccess: () => {
      toast.success('邮箱修改成功')
      setIsDialogOpen(false)
      queryClient.invalidateQueries({ queryKey: ['profile'] })
    },
    onError: (error: Error) => {
      toast.error(`邮箱修改失败: ${error.message}`)
    },
  })

  return {
    isDialogOpen,
    setIsDialogOpen,
    countdown,
    sendCode: sendCodeMutation.mutate,
    changeEmail: changeEmailMutation.mutate,
    isSendingCode: sendCodeMutation.isPending,
    isChanging: changeEmailMutation.isPending,
  }
}

/**
 * 用户统计Hook
 */
export function useUserStats() {
  const {
    data: stats,
    isLoading,
    error,
  } = useQuery({
    queryKey: ['userStats'],
    queryFn: profileAPI.getUserStats,
    staleTime: 10 * 60 * 1000, // 10分钟
  })

  return {
    stats,
    isLoading,
    error,
  }
}

/**
 * 用户活动Hook
 */
export function useUserActivities() {
  const {
    data: activities = [],
    isLoading,
    error,
  } = useQuery({
    queryKey: ['userActivities'],
    queryFn: profileAPI.getUserActivities,
    staleTime: 5 * 60 * 1000, // 5分钟
  })

  return {
    activities,
    isLoading,
    error,
  }
}

/**
 * 用户技能Hook
 */
export function useUserSkills() {
  const queryClient = useQueryClient()

  const {
    data: skills = [],
    isLoading,
    error,
  } = useQuery({
    queryKey: ['userSkills'],
    queryFn: profileAPI.getUserSkills,
    staleTime: 10 * 60 * 1000, // 10分钟
  })

  // 添加技能
  const addSkillMutation = useMutation({
    mutationFn: profileAPI.addSkill,
    onSuccess: () => {
      toast.success('技能添加成功')
      queryClient.invalidateQueries({ queryKey: ['userSkills'] })
    },
    onError: (error: Error) => {
      toast.error(`技能添加失败: ${error.message}`)
    },
  })

  // 删除技能
  const removeSkillMutation = useMutation({
    mutationFn: profileAPI.removeSkill,
    onSuccess: () => {
      toast.success('技能删除成功')
      queryClient.invalidateQueries({ queryKey: ['userSkills'] })
    },
    onError: (error: Error) => {
      toast.error(`技能删除失败: ${error.message}`)
    },
  })

  return {
    skills,
    isLoading,
    error,
    addSkill: addSkillMutation.mutate,
    removeSkill: removeSkillMutation.mutate,
    isAdding: addSkillMutation.isPending,
    isRemoving: removeSkillMutation.isPending,
  }
}
