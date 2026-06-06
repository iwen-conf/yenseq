import { api } from '../client'
import { unwrap, type Envelope } from '../envelope'

export interface ConversationCreateResult {
  conversation_id: string
}

export interface ConversationOption {
  id: string
  label: string
}

export interface ConversationReply {
  type: string
  text: string
  options?: ConversationOption[]
}

export interface ConversationDraft {
  intent: string
  slots: Record<string, unknown>
  lines?: Record<string, unknown>[]
  meta?: Record<string, unknown>
}

export interface ConversationMessageResult {
  reply: ConversationReply
  draft: ConversationDraft
}

export interface ConversationCommitResult {
  doc_type: string
  doc_id: string
  doc_no: string
  status: string
}

export const conversationsApi = {
  create: async () => {
    const res = await api.post<Envelope<ConversationCreateResult>>('/conversations')
    return unwrap(res.data)
  },

  sendMessage: async (conversationId: string, text: string) => {
    const res = await api.post<Envelope<ConversationMessageResult>>(
      `/conversations/${encodeURIComponent(conversationId)}/messages`,
      { text },
    )
    return unwrap(res.data)
  },

  commit: async (conversationId: string) => {
    const res = await api.post<Envelope<{ result: ConversationCommitResult }>>(
      `/conversations/${encodeURIComponent(conversationId)}/actions/commit`,
    )
    return unwrap(res.data).result
  },

  cancel: async (conversationId: string) => {
    const res = await api.post<Envelope<Record<string, never>>>(
      `/conversations/${encodeURIComponent(conversationId)}/actions/cancel`,
    )
    return unwrap(res.data)
  },
}
