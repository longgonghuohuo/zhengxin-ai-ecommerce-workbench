import { Globe, Key, Code, Settings } from 'lucide-react'
import { ApiDocumentationConfig } from '@/components/api-documentation'
import { createApiEndpoint, createCurlExample } from '@/components/api-documentation/utils'

export function createAgentApiDocumentationConfig(agentUuid: string, baseUrl: string): ApiDocumentationConfig {
  return {
    title: '对话型应用 API',
    description: '你可以用支持 OpenAI 格式的客户端或第三方应用来对话，可集成于各种大模型 AI 等。',
    baseUrl,
    sections: [
      {
        id: 'overview',
        title: '概览',
        icon: Globe,
        description: '本 API 完全兼容 OpenAI 格式，你可以使用任何支持 OpenAI API 的客户端库来集成。',
        endpoints: [
          createApiEndpoint({
            id: 'base-url',
            title: '基础 URL',
            method: 'GET',
            path: '',
            description: `API 的基础访问地址：${baseUrl}`,
            curlExample: `# API 基础地址\n${baseUrl}`
          })
        ]
      },
      {
        id: 'authentication',
        title: '认证',
        icon: Key,
        description: 'API 使用 Bearer Token 进行认证。在所有请求的 Authorization 头中包含你的 API 密钥。',
        endpoints: [
          createApiEndpoint({
            id: 'auth-header',
            title: '认证头格式',
            method: 'GET',
            path: '*',
            description: '所有 API 请求都应在 Authorization HTTP Header 中包含您的 API 密钥。强烈建议在生产环境中通过后端代理的方式来调用，以免 API 密钥泄露。',
            curlExample: '# 认证头格式\nAuthorization: Bearer YOUR_API_KEY'
          })
        ]
      },
      {
        id: 'chat-completions',
        title: '聊天完成',
        icon: Code,
        description: '创建会话消息，支持流式和非流式响应。',
        endpoints: [
          createApiEndpoint({
            id: 'chat-completions',
            title: '创建聊天完成',
            method: 'POST',
            path: '/chat/completions',
            description: '创建会话消息，支持流式和非流式响应。',
            parameters: [
              {
                name: 'model',
                type: 'string',
                required: true,
                description: `模型 ID：${agentUuid}`
              },
              {
                name: 'messages',
                type: 'array',
                required: true,
                description: '对话消息列表'
              },
              {
                name: 'stream',
                type: 'boolean',
                required: false,
                description: '是否启用流式响应'
              }
            ],
            curlExample: createCurlExample({
              method: 'POST',
              path: '/chat/completions',
              data: {
                model: agentUuid,
                messages: [
                  {
                    role: 'user',
                    content: 'Hello, how are you?'
                  }
                ],
                stream: true
              }
            })
          })
        ]
      },
      {
        id: 'session-management',
        title: '会话管理',
        icon: Settings,
        description: '管理和查询对话会话的相关 API。',
        endpoints: [
          createApiEndpoint({
            id: 'get-sessions-list',
            title: '获取会话列表',
            method: 'GET',
            path: '/getSessionsList',
            description: '获取用户的所有对话会话。',
            curlExample: createCurlExample({
              method: 'GET',
              path: '/getSessionsList'
            })
          }),
          createApiEndpoint({
            id: 'get-session-messages',
            title: '获取会话消息',
            method: 'GET',
            path: '/getSessionMessagesList',
            description: '获取指定会话的消息历史。',
            parameters: [
              {
                name: 'session_id',
                type: 'string',
                required: true,
                description: '会话ID'
              }
            ],
            curlExample: createCurlExample({
              method: 'GET',
              path: '/getSessionMessagesList',
              queryParams: {
                session_id: 'SESSION_ID'
              }
            })
          }),
          createApiEndpoint({
            id: 'update-session',
            title: '更新会话',
            method: 'POST',
            path: '/updateSession',
            description: '更新会话信息，如标题等。',
            parameters: [
              {
                name: 'sessionId',
                type: 'string',
                required: true,
                description: '会话ID'
              },
              {
                name: 'title',
                type: 'string',
                required: false,
                description: '会话标题'
              }
            ],
            curlExample: createCurlExample({
              method: 'POST',
              path: '/updateSession',
              data: {
                sessionId: 'SESSION_ID',
                title: 'New Session Title'
              }
            })
          }),
          createApiEndpoint({
            id: 'delete-session',
            title: '删除会话',
            method: 'DELETE',
            path: '/deleteSession',
            description: '删除指定的会话及其所有消息。',
            parameters: [
              {
                name: 'sessionId',
                type: 'string',
                required: true,
                description: '要删除的会话ID'
              }
            ],
            curlExample: createCurlExample({
              method: 'DELETE',
              path: '/deleteSession',
              data: {
                sessionId: 'SESSION_ID'
              }
            })
          })
        ]
      }
    ]
  }
}