import { Show, createMemo, createSignal, For } from 'solid-js'
import {
  clearTokens,
  commitConversation,
  createConversation,
  getInventory,
  login,
  register,
  sendMessage,
  setTokens,
} from './api'

type ChatItem = { role: 'user' | 'assistant'; text: string }

export default function App() {
  const [email, setEmail] = createSignal('demo@example.com')
  const [password, setPassword] = createSignal('password123')
  const [nickname, setNickname] = createSignal('demo')

  const [tokenReady, setTokenReady] = createSignal(false)
  const [authError, setAuthError] = createSignal('')

  const [conversationId, setConversationId] = createSignal('')
  const [chat, setChat] = createSignal<ChatItem[]>([])
  const [draft, setDraft] = createSignal<any>(null)

  const [inventory, setInventory] = createSignal<
    { product_id: string; product_name: string; on_hand_qty: number }[]
  >([])
  const [inventoryError, setInventoryError] = createSignal('')

  const [input, setInput] = createSignal('入库')
  const [busy, setBusy] = createSignal(false)

  const canChat = createMemo(() => tokenReady() && conversationId() && !busy())

  async function onRegister() {
    setBusy(true)
    setAuthError('')
    try {
      const data = await register(email(), password(), nickname())
      setTokens(data.access_token, data.refresh_token)
      setTokenReady(true)
    } catch (e: any) {
      setAuthError(e?.response?.data?.error?.message || e?.message || 'register failed')
    } finally {
      setBusy(false)
    }
  }

  async function onLogin() {
    setBusy(true)
    setAuthError('')
    try {
      const data = await login(email(), password())
      setTokens(data.access_token, data.refresh_token)
      setTokenReady(true)
    } catch (e: any) {
      setAuthError(e?.response?.data?.error?.message || e?.message || 'login failed')
    } finally {
      setBusy(false)
    }
  }

  async function onLogout() {
    clearTokens()
    setTokenReady(false)
    setConversationId('')
    setChat([])
    setDraft(null)
    setInventory([])
  }

  async function onNewConversation() {
    setBusy(true)
    try {
      const data = await createConversation()
      setConversationId(data.conversation_id)
      setChat([])
      setDraft(null)
    } finally {
      setBusy(false)
    }
  }

  async function onRefreshInventory() {
    setBusy(true)
    setInventoryError('')
    try {
      const data = await getInventory()
      setInventory(data.items)
    } catch (e: any) {
      setInventoryError(e?.response?.data?.error?.message || e?.message || 'inventory failed')
    } finally {
      setBusy(false)
    }
  }

  async function onSend() {
    const text = input().trim()
    if (!text || !conversationId()) return
    setBusy(true)
    setChat((c) => [...c, { role: 'user', text }])
    setInput('')
    try {
      const data = await sendMessage(conversationId(), text)
      setDraft(data.draft)
      setChat((c) => [...c, { role: 'assistant', text: data.reply.text }])
    } finally {
      setBusy(false)
    }
  }

  async function onCommit() {
    if (!conversationId()) return
    setBusy(true)
    try {
      const data = await commitConversation(conversationId())
      setChat((c) => [...c, { role: 'assistant', text: `已生成单据：${data.result.doc_no}` }])
      await onRefreshInventory()
    } finally {
      setBusy(false)
    }
  }

  return (
    <div class="h-full flex flex-col">
      <header class="border-b border-white/10 bg-white/5 px-4 py-3 flex items-center gap-3">
        <div class="font-semibold">CloudPSI（最简骨架）</div>
        <div class="text-xs text-white/60">/api/v1 → localhost:8115</div>
        <div class="ml-auto flex items-center gap-2">
          <Show
            when={tokenReady()}
            fallback={<span class="text-xs text-white/60">未登录</span>}
          >
            <button
              class="text-xs rounded-md px-2 py-1 bg-white/10 hover:bg-white/15"
              disabled={busy()}
              onClick={onLogout}
            >
              退出
            </button>
          </Show>
        </div>
      </header>

      <main class="flex-1 grid grid-cols-1 lg:grid-cols-3 gap-3 p-3">
        <section class="lg:col-span-1 border border-white/10 rounded-xl bg-white/5 p-3">
          <div class="font-medium mb-2">登录 / 注册</div>
          <div class="space-y-2">
            <label class="block text-xs text-white/70">
              邮箱
              <input
                class="mt-1 w-full rounded-md bg-black/30 border border-white/10 px-3 py-2 outline-none"
                value={email()}
                onInput={(e) => setEmail(e.currentTarget.value)}
              />
            </label>
            <label class="block text-xs text-white/70">
              密码（至少 8 位）
              <input
                class="mt-1 w-full rounded-md bg-black/30 border border-white/10 px-3 py-2 outline-none"
                type="password"
                value={password()}
                onInput={(e) => setPassword(e.currentTarget.value)}
              />
            </label>
            <label class="block text-xs text-white/70">
              昵称（注册用）
              <input
                class="mt-1 w-full rounded-md bg-black/30 border border-white/10 px-3 py-2 outline-none"
                value={nickname()}
                onInput={(e) => setNickname(e.currentTarget.value)}
              />
            </label>
            <div class="flex gap-2">
              <button
                class="flex-1 rounded-md px-3 py-2 bg-emerald-500/80 hover:bg-emerald-500 text-sm font-medium"
                disabled={busy()}
                onClick={onRegister}
              >
                注册
              </button>
              <button
                class="flex-1 rounded-md px-3 py-2 bg-sky-500/80 hover:bg-sky-500 text-sm font-medium"
                disabled={busy()}
                onClick={onLogin}
              >
                登录
              </button>
            </div>
            <Show when={authError()}>
              <div class="text-xs text-red-300 bg-red-500/10 border border-red-400/20 rounded-md px-2 py-1">
                {authError()}
              </div>
            </Show>
          </div>

          <div class="mt-4 pt-4 border-t border-white/10 space-y-2">
            <div class="font-medium">会话</div>
            <button
              class="w-full rounded-md px-3 py-2 bg-white/10 hover:bg-white/15 text-sm"
              disabled={!tokenReady() || busy()}
              onClick={onNewConversation}
            >
              新建会话
            </button>
            <div class="text-xs text-white/60 break-all">conversation_id: {conversationId() || '-'}</div>
          </div>
        </section>

        <section class="lg:col-span-2 border border-white/10 rounded-xl bg-white/5 p-3 flex flex-col min-h-[360px]">
          <div class="flex items-center gap-2 mb-2">
            <div class="font-medium">交互式问答（MVP 占位）</div>
            <button
              class="ml-auto text-xs rounded-md px-2 py-1 bg-white/10 hover:bg-white/15"
              disabled={!canChat()}
              onClick={onCommit}
              title="当前后端 commit 为占位：只生成单号，不落账"
            >
              确认提交
            </button>
          </div>

          <div class="flex-1 overflow-auto rounded-lg bg-black/30 border border-white/10 p-3 space-y-2">
            <For each={chat()}>
              {(m) => (
                <div class={m.role === 'user' ? 'text-right' : 'text-left'}>
                  <div
                    class={
                      'inline-block max-w-[90%] rounded-lg px-3 py-2 text-sm ' +
                      (m.role === 'user'
                        ? 'bg-sky-500/30 border border-sky-400/20'
                        : 'bg-white/10 border border-white/10')
                    }
                  >
                    {m.text}
                  </div>
                </div>
              )}
            </For>
            <Show when={chat().length === 0}>
              <div class="text-xs text-white/60">
                先登录 → 新建会话 → 输入“入库”开始体验最小对话流。
              </div>
            </Show>
          </div>

          <div class="mt-2 flex gap-2">
            <input
              class="flex-1 rounded-md bg-black/30 border border-white/10 px-3 py-2 outline-none"
              value={input()}
              disabled={!tokenReady() || !conversationId() || busy()}
              onInput={(e) => setInput(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') onSend()
              }}
              placeholder="例如：入库 / 可乐 24 3.2 / 老王 / 确认"
            />
            <button
              class="rounded-md px-4 py-2 bg-white/10 hover:bg-white/15 text-sm"
              disabled={!tokenReady() || !conversationId() || busy()}
              onClick={onSend}
            >
              发送
            </button>
          </div>
        </section>

        <section class="lg:col-span-3 border border-white/10 rounded-xl bg-white/5 p-3">
          <div class="font-medium mb-2">当前草稿（draft）</div>
          <pre class="m-0 text-xs overflow-auto rounded-lg bg-black/30 border border-white/10 p-3">
            {draft() ? JSON.stringify(draft(), null, 2) : '（暂无）'}
          </pre>
        </section>

        <section class="lg:col-span-3 border border-white/10 rounded-xl bg-white/5 p-3">
          <div class="flex items-center gap-2 mb-2">
            <div class="font-medium">库存（on-hand）</div>
            <button
              class="ml-auto text-xs rounded-md px-2 py-1 bg-white/10 hover:bg-white/15"
              disabled={!tokenReady() || busy()}
              onClick={onRefreshInventory}
            >
              刷新
            </button>
          </div>
          <Show when={inventoryError()}>
            <div class="text-xs text-red-300 bg-red-500/10 border border-red-400/20 rounded-md px-2 py-1 mb-2">
              {inventoryError()}
            </div>
          </Show>
          <div class="overflow-auto rounded-lg bg-black/30 border border-white/10">
            <table class="w-full text-sm">
              <thead class="text-xs text-white/60">
                <tr>
                  <th class="text-left p-2">商品</th>
                  <th class="text-right p-2">库存</th>
                </tr>
              </thead>
              <tbody>
                <For each={inventory()}>
                  {(it) => (
                    <tr class="border-t border-white/10">
                      <td class="p-2">{it.product_name}</td>
                      <td class="p-2 text-right tabular-nums">{it.on_hand_qty}</td>
                    </tr>
                  )}
                </For>
                <Show when={inventory().length === 0}>
                  <tr class="border-t border-white/10">
                    <td class="p-2 text-xs text-white/60" colSpan={2}>
                      （暂无库存记录）
                    </td>
                  </tr>
                </Show>
              </tbody>
            </table>
          </div>
        </section>
      </main>
    </div>
  )
}
