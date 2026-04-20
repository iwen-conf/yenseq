# 11 · 对话式录单模块

> 核心体验：**左边聊天，右边草稿**。左边引导用户一句话说清楚要干嘛，右边实时把结构化的单据画出来。确认前可以全盘回看。

## 1. 入口与布局

路由：`/chat`

```
┌─────────────────────────────────────────────────────────────────┐
│ 顶部条：意图切换（采购入库 / 销售出库 / 盘点 / 调整 / 查询）      │
├──────────────────────────────────────┬──────────────────────────┤
│                                      │                          │
│   聊天主区（ChatPane）               │   草稿面板（DraftPanel）  │
│   - 消息气泡（用户/系统）            │   - 顶部摘要（意图、对象、│
│   - 选项卡（候选客户/商品）          │     合计）               │
│   - 输入框 + 快捷按钮               │   - 明细行列表           │
│                                      │   - "提交"主按钮         │
│                                      │                          │
└──────────────────────────────────────┴──────────────────────────┘
```

响应式：`≥ lg` 两列；`< lg` 默认显示聊天，底部悬浮按钮"查看草稿"切到右边。

## 2. 状态流（前端）

```
    init                 有会话 id
 ─────────▶  draft  ────────────▶  submitting
    │          │                     │
    │          ▼                     ▼
    │     cancelled               committed
    │          │                     │
    └──────────┴─────────────────────┴──▶  done（清除并询问下一单）
```

存放在 `conversation-store.ts`（Zustand）：

```ts
export type ConversationPhase = 'init' | 'draft' | 'submitting' | 'committed' | 'cancelled'

interface ConversationStore {
  phase: ConversationPhase
  sessionId: string | null
  messages: ChatMessage[]
  draft: Draft | null
  pendingCommit: boolean
  error?: string
  reset: () => void
  hydrateFromStorage: () => void
}
```

**持久化**：仅在 `draft` 阶段持久化（防刷新丢），进入 `committed/cancelled` 后清除。

## 3. 与后端接口绑定

| 阶段 | 接口 |
|------|------|
| 开启会话 | `POST /conversations` |
| 发送消息 | `POST /conversations/:id/messages` → 得到 `{ reply, draft }` |
| 确认提交 | `POST /conversations/:id/actions/commit` （幂等） |
| 取消 | `POST /conversations/:id/actions/cancel` |

所有四步都用 TanStack Query Mutation，错误统一走 `getErrorMessage` 转中文。

## 4. 聊天气泡设计

### 4.1 类型

- `user.text`：用户自由输入
- `user.action`：用户点击选项（也作为一条可见消息，避免"点了不留痕"）
- `system.text`：后端的 `reply.text`
- `system.choices`：`reply.options` 的选项列表（按钮排版，点一下即作为 `user.action` 发送）
- `system.summary`：commit 前的"确认摘要"（特殊气泡，带"提交 / 取消 / 继续改"三按钮）
- `system.result`：commit 成功后的结果气泡（带"看单据详情"、"再录一张"）

### 4.2 组件示例

```tsx
function MessageBubble({ message }: { message: ChatMessage }) {
  if (message.type === 'system.choices') {
    return (
      <div className="flex flex-wrap gap-2 my-2">
        {message.options.map((opt, i) => (
          <Button key={opt.id} variant="soft" onClick={() => pick(opt)}>
            <span className="mr-2 text-foreground-muted">{i + 1}.</span>{opt.label}
          </Button>
        ))}
      </div>
    )
  }
  // ...
}
```

## 5. 快捷动作栏（输入框下方）

- `/新建采购入库`
- `/新建销售出库`
- `/盘点`
- `/查库存 `（自动聚焦，引导用户继续输入"可乐"）
- `/撤销上一步`（前端本地去掉最后一条 user.text；后端继续）
- `/取消本次`（调 cancel）

## 6. 草稿面板（右侧）

顶部：

- 意图 chip（"正在新建：采购入库"）
- 对象 chip（供应商/客户名）
- 仓库 chip
- 合计：`¥ 76.80`（若已有明细）、总件数

明细列表：

- 每行展示商品名 + 数量 + 单价（cents → 人民币）+ 小计
- 行内编辑：点数量/单价弹出 Popover 改值；点删除移除行
- 空态：大字"还没说明细呢，告诉我买了什么就行"

底部：

- **主 CTA**：`确认提交`（AlertDialog 二次确认 + "本次生成将更新库存，审核通过后不可还原"）
- **次级**：`取消这次录单`、`继续聊聊再说`
- **状态**：显示当前 `phase` 对应的小字（"等待你回复…"/"正在生成单据…"）

## 7. 对话消息的输入/输出契约

### 输入

```ts
interface SendMessageInput { conversationId: string; text: string }
```

### 输出

```ts
interface ChatReply {
  reply: {
    type: 'TEXT' | 'QUESTION' | 'CONFIRM' | 'RESULT' | 'ERROR'
    text: string
    options?: { id: string; label: string }[]
  }
  draft: Draft  // 与 ui/src/api.ts 中 Draft 同构
}
```

前端对 `reply.type` 的 UI 映射：

| type | UI |
|------|----|
| `TEXT` | 普通 system bubble |
| `QUESTION` | system.text + system.choices（按钮组） |
| `CONFIRM` | system.summary（右侧草稿同时高亮） |
| `RESULT` | system.result（附单号 + 进入详情） |
| `ERROR` | system 红字 + 提供"再试一次" |

## 8. 歧义与回退

- 歧义（同名商品/客户）：`QUESTION` + 3–5 个候选；允许用户在输入框再输入更精确描述。
- **撤销一步**：前端保留 `messages` 数组；"撤销"会把最近一条 user.text 隐藏并重发 `/messages` 的 `undo` 指令（后端有对应支持则直接用，否则前端 local undo 并清空后续 reply 到上一个 user.text）。
- **改单**：用户说"把可乐改成雪碧"，后端返回更新后的 `draft`；前端以 `draft.lines` 重渲染草稿面板。

## 9. `commit` 完成后的行为

1. 收到 `result`（`doc_type`, `doc_id`, `doc_no`, `status`）。
2. Toast：`采购入库单 PI-20260420-007 已保存并审核通过`。
3. 草稿面板切到 "已完成" 卡片，按钮变成 **「看单据详情」/「再录一张」**。
4. 侧栏/看板的 query invalidation：`queryKeys.purchaseInbound.all`、`queryKeys.inventory.all`、`queryKeys.dashboard.overview`、`queryKeys.auditLogs('')`。
5. 用户点"再录一张" → `conversation-store.reset()` → 新的 `POST /conversations`。

## 10. 离线与失败

- 发送消息失败（网络）：红色重试按钮附在用户消息右下角（常见于 3G/咖啡馆 WiFi 场景）。
- `commit` 失败：弹 Dialog 展示中文原因 + 建议；保持会话 `draft` 态，允许再试（幂等 key 复用同一个 UUID）。
- `PERMISSION_DENIED`：提示"你的权限不足以直接审核，草稿已保留，老板可以登录后批核"。

## 11. 命令面板（`⌘K`）兼容

- `⌘K` 弹 Command 面板，顶部输入框完全复用对话输入（同一个 `sendMessage`）。
- 支持快捷语法：
  - `入 可乐 24 瓶 @3.2 老王`
  - `出 纸巾 10 提 张三`
  - `盘 A仓 可乐 100`
  - `查 可乐`
- 空 input 时展示"最近单据"与"最近 5 个意图"。

## 12. 埋点（预留）

事件清单（MVP 不接第三方，先 console.log）：

- `conversation_started`
- `conversation_message_sent`
- `conversation_committed(doc_type, intent_ms)`
- `conversation_cancelled(reason)`
- `conversation_error(code)`

## 13. 可测性

- 聊天气泡 `data-testid="chat.bubble.<role>.<index>"`
- 选项 `data-testid="chat.option.<id>"`
- 草稿面板 `data-testid="draft.summary"` / `draft.line.<index>` / `draft.commit`
- E2E 主路径："打开 /chat → 输入快速指令 → 确认选项 → commit → 断言单据在列表中"
