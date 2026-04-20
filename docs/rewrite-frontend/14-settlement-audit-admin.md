# 14 · 结算 / 审计 / 管理控制台

## 1. 结算与对账 `/settlement`

### 1.1 子路由

| 路由 | 用途 |
|------|------|
| `/settlement/receivables` | 应收台账（客户） |
| `/settlement/payables` | 应付台账（供应商） |
| `/settlement/reconciliations/customers` | 客户对账汇总 |
| `/settlement/reconciliations/suppliers` | 供应商对账汇总 |

### 1.2 应收 / 应付列表

- 表格列：台账号（隐式）/ 对手方 / 源单类型与单号 / 发生时间 / 到期 / 应收（应付）/ 已结 / 未结 / 状态
- 筛选：状态（`OPEN` / `PARTIAL` / `CLOSED`）、对手方关键字
- 行点击 → 抽屉：详情 + 收/付款登记 + 流水列表

### 1.3 收款 / 付款登记

- 抽屉内部：`LedgerDetail` + `TransactionsList` + `RegisterForm`
- 表单字段：金额（小于未结余额）+ 备注 + 附件
- 提交：`POST /settlements/receivables/:id/receipts`（应收）或 `payables/:id/payments`（应付），**必须幂等 key**
- 成功后：invalidateQueries：`receivables` / `payables` / `transactions` / `reconciliation` / `audit-logs` / `dashboard.overview`

### 1.4 附件上传

- 单次一份，2~3MB 限制；接受 `image/*,application/pdf`
- 前端先调 `POST /settlements/attachments` 拿 `url`，再把 `url` 一起提交给登记接口
- 附件预览：`openSettlementAttachment` 打开新窗口（图片 / PDF 直接预览）；不支持的类型触发下载

### 1.5 对账汇总

- 数据：`CounterpartySummary[]`
- 展示：对手方 + 净未结（应收未结 - 应付未结）+ 三组金额（应收/应付/净）+ 打开台账数量
- 导出：`exportCustomerReconciliation` / `exportSupplierReconciliation`（Excel）

### 1.6 UI 细节

- 金额展示加 `tabular-nums`
- 未结列红字（应收）/ 橙字（应付） 加粗
- 交易流水按时间倒序；每条附件点击弹预览

### 1.7 权限

- 查看：`view_settlement`
- 登记收/付款：`manage_settlement`（通常 owner / admin）
- 导出：`export_reports`

## 2. 审计日志 `/admin/audit-logs`

### 2.1 列表

- 列：时间 / 操作人 / 动作 / 目标对象（doc_type + doc_no） / 摘要 / 详情
- 过滤：`doc_type`（仅允许当前用户"可见"的单据类型）、关键字
- 可展开：点击行展开 `detail_json`（JSON 美化视图，**只读**）

### 2.2 权限

`view_audit`（owner / admin / auditor）

### 2.3 导出

MVP 不提供（后端未提供 export 接口）；若后端后续提供，再加导出按钮。

### 2.4 视觉

- 每种 `action` 给一个细颜色 chip：create / update / submit / approve / cancel / receive / pay / login / role_change
- 时间用相对时间（"3 分钟前"）+ tooltip 绝对时间

## 3. 管理控制台 `/admin/console`

### 3.1 顶部信息

- 当前配置谁改过、何时改过（`updated_by` / `updated_at`）

### 3.2 Tab 1：权限矩阵

- 行：每个权限点（`AdminConsolePermissionProfile` 的每个 bool 字段）
- 列：每个角色（owner / admin / buyer / seller / warehouse_clerk / auditor）
- 每格一个 Switch；owner 列**不允许关**（UI 禁用 + tooltip 说明）
- 顶部"重置为默认"按钮 → 加载 `lib/rbac/role-matrix.ts` 的默认值
- 保存：`PATCH /admin-console`，成功后 invalidateQueries

**大量 Switch 的性能**：用虚拟列表或分组折叠（"基础操作" / "改价相关" / "退货相关" / "结算" / "审计" / "成员"），每组默认折叠展开一组。

### 3.3 Tab 2：告警阈值

- `low_stock_enabled`（开关）
- `pending_review_enabled`（开关）
- `settlement_overdue_enabled`（开关）
- `settlement_overdue_grace_days`（数值，1~60）

### 3.4 写入与冲突

- 若两人同时改，后端返回 `CONFLICT`；前端 Dialog："别的管理员刚刚也改过，要覆盖吗 / 重新加载"
- 所有改动走 AlertDialog 二次确认（"这会影响所有员工的权限"）

### 3.5 权限

`manage_users`（owner / admin）

## 4. 用户与角色 `/admin/users`

### 4.1 列表

- 列：昵称 / 邮箱 / 角色（badge）/ 状态（启用/禁用）/ 最近登录 / 操作
- 搜索：keyword
- 分页：MVP 可无

### 4.2 操作

- 新建成员（抽屉）：邮箱、昵称、初始角色、初始密码
- 修改角色：下拉 + 确认
- 启用/禁用：Switch + 确认
- 重置密码：弹窗生成临时密码（前端展示，用户需复制给同事）
- owner 不可被操作（UI 禁用 + tooltip）

### 4.3 权限

`manage_users`

### 4.4 防误操作

- 禁用自己：禁止（owner 无法禁用自己；admin 禁用自己需严重警告）
- 修改自己的角色：禁止

## 5. 共同技术要点

- **AlertDialog + 幂等**：所有后台操作走二次确认；mutation 注入幂等 key
- **Loading skeleton**：后台列表加载时用 `TableSkeleton`（8 行占位）
- **Error fallback**：失败时显示"重试"按钮，错误详情可展开
- **成功后反馈**：Toast + 数据自动刷新

## 6. 可测性 test ids

- 权限矩阵：`perm-matrix.<role>.<permission>`
- 告警：`alert-policy.<key>`
- 用户列表行：`user-row.<email>`
- 操作按钮：`user-row.<email>.<intent>`（role/status/reset-password）

## 7. 设计语言

老板和管理员视角更容忍"稠密"：

- 表格密度 `compact`
- 字号比员工区略小 (base=0.9)
- 使用更多分组折叠代替大片空间
- 多留一列"上次更新时间 / 更新人"
