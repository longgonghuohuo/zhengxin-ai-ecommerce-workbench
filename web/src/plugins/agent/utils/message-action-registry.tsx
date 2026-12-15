import { Fragment, type ReactNode } from 'react'

export interface MessageActionContext {
  sessionId: string
  message: {
    messageID?: string
    content: string
    isUser: boolean
    isLoading?: boolean
    isStreaming?: boolean
  }
}

export interface MessageActionProvider {
  name: string
  render: (context: MessageActionContext) => ReactNode
}

const providers = new Map<string, MessageActionProvider>()

// Registering by stable name makes plugin bootstrap idempotent under Vite HMR.
export const registerMessageActionProvider = (provider: MessageActionProvider) => {
  if (!provider.name.trim()) throw new Error('message action provider name is required')
  providers.set(provider.name, provider)
}

export const getMessageActionProviders = () => Array.from(providers.values())

export const renderMessageActions = (context: MessageActionContext) =>
  getMessageActionProviders().map((provider) => (
    <Fragment key={provider.name}>{provider.render(context)}</Fragment>
  ))

export const clearMessageActionProvidersForTest = () => providers.clear()
