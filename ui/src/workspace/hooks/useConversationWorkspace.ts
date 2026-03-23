import { createSignal } from 'solid-js'

import {
  cancelConversation,
  commitConversation,
  createConversation,
  getErrorMessage,
  sendMessage,
  type ConversationCommitResult,
  type Draft,
} from '../../api'

type ChatItem = { role: 'user' | 'assistant'; text: string }

type UseConversationWorkspaceOptions = {
  setPageBusy: (value: boolean) => void
  setPageError: (value: string) => void
  setPageNotice?: (value: string) => void
  onCommitted: (result: ConversationCommitResult) => Promise<void>
  formatCommitStatus: (status: string) => string
}

export function useConversationWorkspace(options: UseConversationWorkspaceOptions) {
  const [conversationId, setConversationId] = createSignal('')
  const [chat, setChat] = createSignal<ChatItem[]>([])
  const [draft, setDraft] = createSignal<Draft | null>(null)
  const [chatInput, setChatInput] = createSignal('入库')

  async function ensureConversation() {
    if (conversationId()) return conversationId()
    const data = await createConversation()
    setConversationId(data.conversation_id)
    setChat([])
    setDraft(null)
    return data.conversation_id
  }

  async function sendChatMessage() {
    const text = chatInput().trim()
    if (!text) return
    const id = await ensureConversation()
    options.setPageBusy(true)
    setChat((items) => [...items, { role: 'user', text }])
    setChatInput('')
    try {
      const data = await sendMessage(id, text)
      setDraft(data.draft)
      setChat((items) => [...items, { role: 'assistant', text: data.reply.text }])
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法发送消息'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function commitChat() {
    if (!conversationId()) return
    options.setPageBusy(true)
    try {
      const result = await commitConversation(conversationId())
      setChat((items) => [
        ...items,
        { role: 'assistant', text: `已提交：${result.doc_no}（${options.formatCommitStatus(result.status)}）` },
      ])
      await options.onCommitted(result)
      options.setPageNotice?.(`问答录单已提交：${result.doc_no}`)
    } catch (error) {
      options.setPageError(getErrorMessage(error, '暂时无法提交当前会话'))
    } finally {
      options.setPageBusy(false)
    }
  }

  async function cancelChatConversation() {
    if (!conversationId()) return
    await cancelConversation(conversationId())
    resetConversation()
  }

  function resetConversation() {
    setConversationId('')
    setChat([])
    setDraft(null)
  }

  function draftSummary() {
    const current = draft()
    if (!current) return null
    return {
      intent: current.intent,
      slots: Object.entries(current.slots || {}),
      lines: current.lines || [],
    }
  }

  return {
    conversationId,
    chat,
    draft,
    chatInput,
    setChatInput,
    ensureConversation,
    sendChatMessage,
    commitChat,
    cancelChatConversation,
    resetConversation,
    draftSummary,
  }
}
