import service from '@/lib/axios'

/** @主体：会话输入框可 @ 的生成主体(来自 ai_image_gen 主体库，组织级) */
export interface MentionSubject {
  ID: number
  name: string
  coverUrl?: string
}

/**
 * 拉取可 @ 的主体(仅启用态，前 50 个)。
 * 供聊天输入框 @浮层使用；无权限/接口异常时静默返回空数组(不阻断聊天)。
 */
export const getMentionSubjects = async (): Promise<MentionSubject[]> => {
  try {
    // donNotShowError：casbin 未授权(非888角色)会返回 code!=0，拦截器默认弹「权限不足」toast——
    // 主体浮层是可选增强，无权限就静默降级为空，绝不能每次进聊天页都弹错
    const res: { list?: MentionSubject[] } = await service.get('/aiImageGen/subject/listSubject', {
      params: { page: 1, pageSize: 50, status: 1 },
      donNotShowError: true,
    } as Parameters<typeof service.get>[1])
    return res?.list ?? []
  } catch {
    return []
  }
}
