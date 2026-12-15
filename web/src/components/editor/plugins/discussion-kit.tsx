'use client'

import type { TComment } from '@/components/ui/comment'

import { createPlatePlugin } from 'platejs/react'

import { BlockDiscussion } from '@/components/ui/block-discussion'

export interface TDiscussion {
  id: string
  comments: TComment[]
  createdAt: Date
  isResolved: boolean
  userId: string
  documentContent?: string
}

const discussionsData: TDiscussion[] = []

const avatarUrl = (seed: string) => `https://api.dicebear.com/9.x/glass/svg?seed=${seed}`

const usersData: Record<string, { id: string; avatarUrl: string; name: string; hue?: number }> = {
  alice: {
    id: 'alice',
    avatarUrl: avatarUrl('alice6'),
    name: '用户',
  },
}

// This plugin is purely UI. It's only used to store the discussions and users data
export const discussionPlugin = createPlatePlugin({
  key: 'discussion',
  options: {
    currentUserId: 'alice',
    discussions: discussionsData,
    users: usersData,
  },
})
  .configure({
    render: { aboveNodes: BlockDiscussion },
  })
  .extendSelectors(({ getOption }) => ({
    currentUser: () => getOption('users')[getOption('currentUserId')],
    user: (id: string) => getOption('users')[id],
  }))

export const DiscussionKit = [discussionPlugin]
