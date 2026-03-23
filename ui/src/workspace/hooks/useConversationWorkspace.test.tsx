import { render, waitFor } from '@solidjs/testing-library'
import { vi, describe, it, expect, beforeEach } from 'vitest'

const conversationApiMocks = vi.hoisted(() => ({
  createConversation: vi.fn(),
  sendMessage: vi.fn(),
  commitConversation: vi.fn(),
  cancelConversation: vi.fn(),
  getErrorMessage: vi.fn(),
}))

vi.mock('../../api', () => ({
  createConversation: conversationApiMocks.createConversation,
  sendMessage: conversationApiMocks.sendMessage,
  commitConversation: conversationApiMocks.commitConversation,
  cancelConversation: conversationApiMocks.cancelConversation,
  getErrorMessage: conversationApiMocks.getErrorMessage,
}))

import { useConversationWorkspace } from './useConversationWorkspace'

describe('useConversationWorkspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    conversationApiMocks.getErrorMessage.mockImplementation((error: unknown, fallback = '请求失败') =>
      error instanceof Error ? error.message : fallback,
    )
  })

  it('creates a conversation, sends a message, and exposes draft summary', async () => {
    conversationApiMocks.createConversation.mockResolvedValue({ conversation_id: 'conv-1' })
    conversationApiMocks.sendMessage.mockResolvedValue({
      reply: { text: '请确认客户', type: 'QUESTION' },
      draft: {
        intent: 'sales_outbound.create',
        slots: { customer_name: '零售客户' },
        lines: [{ product_name: '可乐', qty: 2, unit_price_cents: 500 }],
      },
    })

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const onCommitted = vi.fn().mockResolvedValue(undefined)
    let workspace!: ReturnType<typeof useConversationWorkspace>

    render(() => {
      workspace = useConversationWorkspace({
        setPageBusy,
        setPageError,
        onCommitted,
        formatCommitStatus: (status) => status,
      })
      return null
    })

    workspace.setChatInput('给零售客户出库')
    await workspace.sendChatMessage()

    expect(conversationApiMocks.createConversation).toHaveBeenCalledTimes(1)
    expect(conversationApiMocks.sendMessage).toHaveBeenCalledWith('conv-1', '给零售客户出库')
    expect(setPageBusy).toHaveBeenNthCalledWith(1, true)
    expect(setPageBusy).toHaveBeenLastCalledWith(false)
    expect(workspace.conversationId()).toBe('conv-1')
    expect(workspace.chat()).toEqual([
      { role: 'user', text: '给零售客户出库' },
      { role: 'assistant', text: '请确认客户' },
    ])
    expect(workspace.draftSummary()).toEqual({
      intent: 'sales_outbound.create',
      slots: [['customer_name', '零售客户']],
      lines: [{ product_name: '可乐', qty: 2, unit_price_cents: 500 }],
    })
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('commits and cancels a conversation', async () => {
    conversationApiMocks.createConversation.mockResolvedValue({ conversation_id: 'conv-2' })
    conversationApiMocks.sendMessage.mockResolvedValue({
      reply: { text: '信息已齐', type: 'CONFIRM' },
      draft: { intent: 'purchase_inbound.create', slots: {}, lines: [] },
    })
    conversationApiMocks.commitConversation.mockResolvedValue({
      doc_type: 'purchase_inbound',
      doc_id: 'doc-1',
      doc_no: 'PI-001',
      status: 'PENDING_REVIEW',
    })
    conversationApiMocks.cancelConversation.mockResolvedValue({})

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    const setPageNotice = vi.fn()
    const onCommitted = vi.fn().mockResolvedValue(undefined)
    let workspace!: ReturnType<typeof useConversationWorkspace>

    render(() => {
      workspace = useConversationWorkspace({
        setPageBusy,
        setPageError,
        setPageNotice,
        onCommitted,
        formatCommitStatus: (status) => `状态:${status}`,
      })
      return null
    })

    workspace.setChatInput('入库')
    await workspace.sendChatMessage()
    await workspace.commitChat()

    expect(conversationApiMocks.commitConversation).toHaveBeenCalledWith('conv-2')
    expect(onCommitted).toHaveBeenCalledWith({
      doc_type: 'purchase_inbound',
      doc_id: 'doc-1',
      doc_no: 'PI-001',
      status: 'PENDING_REVIEW',
    })
    expect(workspace.chat().at(-1)).toEqual({
      role: 'assistant',
      text: '已提交：PI-001（状态:PENDING_REVIEW）',
    })
    expect(setPageNotice).toHaveBeenCalledWith('问答录单已提交：PI-001')

    await workspace.cancelChatConversation()
    expect(conversationApiMocks.cancelConversation).toHaveBeenCalledWith('conv-2')
    expect(workspace.conversationId()).toBe('')
    expect(workspace.chat()).toEqual([])
    expect(workspace.draftSummary()).toBeNull()
    expect(setPageError).not.toHaveBeenCalled()
  })

  it('reports send failures through page error', async () => {
    conversationApiMocks.createConversation.mockResolvedValue({ conversation_id: 'conv-3' })
    conversationApiMocks.sendMessage.mockRejectedValue(new Error('网络错误'))

    const setPageBusy = vi.fn()
    const setPageError = vi.fn()
    let workspace!: ReturnType<typeof useConversationWorkspace>

    render(() => {
      workspace = useConversationWorkspace({
        setPageBusy,
        setPageError,
        onCommitted: vi.fn().mockResolvedValue(undefined),
        formatCommitStatus: (status) => status,
      })
      return null
    })

    workspace.setChatInput('查库存 可乐')
    await workspace.sendChatMessage()

    await waitFor(() => {
      expect(setPageError).toHaveBeenCalledWith('网络错误')
    })
  })
})
