import { registerMessageActionProvider } from '@/plugins/agent/utils/message-action-registry'
import { AnnotationMessageAction } from './components/annotation-message-action'

export const registerAnnotationAgent = () => {
  registerMessageActionProvider({
    name: 'annotation-agent',
    render: ({ sessionId, message }) => {
      if (message.isUser || message.isLoading || message.isStreaming) return null
      return (
        <AnnotationMessageAction
          sessionId={sessionId}
          messageID={message.messageID}
          messageText={message.content || '[非文本消息]'}
        />
      )
    },
  })
}
