# cloudpsi 前端重写计划 · 总览索引

> 用 **React 19 + Vite + Tailwind CSS 4 + shadcn/ui + Zustand + TanStack Query + React Router + React Hook Form + Zod + Framer Motion** 完整替换现有 Vue 3 + Element Plus 前端，覆盖后端 `/v1/*` 所有接口，并把「交互式问答录单」与「老板经营看板」作为两个核心卖点。目标是面向非计算机用户足够友好。

## 文档索引（阅读顺序）

| 序号 | 文档 | 说明 |
|------|------|------|
| -- | [README.md](./README.md) | 导航与决策速查（本文件） |
| 00 | [00-overview-goals.md](./00-overview-goals.md) | 目标、范围、成功标准、用户画像、非目标 |
| 01 | [01-decisions.md](./01-decisions.md) | 关键决策速查（包管理器、严格模式、分发方式） |
| 02 | [02-tech-stack.md](./02-tech-stack.md) | 技术栈清单：库版本、职责、替代方案 |
| 03 | [03-architecture.md](./03-architecture.md) | 分层架构、模块边界、数据流 |
| 04 | [04-project-structure.md](./04-project-structure.md) | `src/` 目录结构、命名、路径别名 |
| 05 | [05-api-client.md](./05-api-client.md) | API 层拆包、类型、拦截器、错误/幂等/下载/OIDC |
| 06 | [06-state-management.md](./06-state-management.md) | Zustand / TanStack Query / URL 状态分工 |
| 07 | [07-routing-auth.md](./07-routing-auth.md) | 路由树、守卫、OIDC、双 token、403/404 |
| 08 | [08-ui-design-system.md](./08-ui-design-system.md) | Tailwind tokens、shadcn 清单、主题、可访问性 |
| 09 | [09-ux-non-technical.md](./09-ux-non-technical.md) | 非技术用户 UX 原则与文案库 |
| 10 | [10-forms-validation.md](./10-forms-validation.md) | RHF + Zod 规范、单据表单模板 |
| 11 | [11-conversation-module.md](./11-conversation-module.md) | 对话式录单 UI、状态机、草稿面板 |
| 12 | [12-dashboard-bi.md](./12-dashboard-bi.md) | 看板大屏、KPI、趋势、热销、预警 |
| 13 | [13-documents-inventory.md](./13-documents-inventory.md) | 单据/库存/流水/导出 |
| 14 | [14-settlement-audit-admin.md](./14-settlement-audit-admin.md) | 结算 / 审计 / 管理控制台 / RBAC 矩阵 |
| 15 | [15-animations.md](./15-animations.md) | Framer Motion 使用策略 |
| 16 | [16-testing.md](./16-testing.md) | 单测 / 组件测试 / E2E / MSW |
| 17 | [17-build-deploy.md](./17-build-deploy.md) | Vite 构建、环境变量、懒猫打包、CI |
| 18 | [18-migration-old-removal.md](./18-migration-old-removal.md) | 旧前端删除清单、迁移步骤、回滚 |
| 19 | [19-task-breakdown.md](./19-task-breakdown.md) | 任务拆分、里程碑、依赖、验收标准 |
| 20 | [20-risks.md](./20-risks.md) | 风险清单、严重度、缓解 |

## 决策速查（Executive Summary）

| 维度 | 选择 | 备注 |
|------|------|------|
| 框架 | React 19 + TypeScript strict | 启用 `strict`、`noUncheckedIndexedAccess`、`exactOptionalPropertyTypes` |
| 构建 | Vite 6/7 | 沿用当前 Vite 主版本线，Node ≥ 20.19 |
| 样式 | Tailwind CSS v4 | 沿用当前 `@tailwindcss/vite` 零配置管道 |
| 组件库 | shadcn/ui（copy 模式） | 源码入仓于 `src/components/ui/`，不上锁 |
| 状态 | Zustand 4 + TanStack Query v5 | Zustand 管 UI/会话/草稿；Query 管所有服务端缓存 |
| 路由 | React Router v7（data router） | `createBrowserRouter` + loader/action 最小化用 |
| 表单 | React Hook Form + Zod + `@hookform/resolvers` | 所有可提交表单走 zod resolver |
| 动效 | Framer Motion 12 | 尊重 `prefers-reduced-motion`；动效克制 |
| 图表 | Recharts | 轻量、可主题化；看板 + 流水趋势 |
| 图标 | lucide-react | 与 shadcn 生态一致 |
| 日期 | date-fns | 按 RFC3339 UTC 解析，按本地展示 |
| 数值 | 原生 `Intl.NumberFormat` + 自写 `cents` 辅助 | 后端所有金额 `*_cents`，前端展示人民币 |
| HTTP | Axios 1.x | 保留当前拦截器风格：`Authorization`、`401→refresh`、幂等头 |
| Schema 生成 | 手工维护 types（MVP） | 后续可迁 openapi-typescript；现在以手写为准 |
| 包管理器 | npm（沿用 package-lock.json） | 避免大改团队本地工具链 |
| 测试 | Vitest + Testing Library + Playwright + MSW | 保留现有 e2e/ 样例，改写为新 UI 选择器 |
| 国际化 | 中文单语（保留 i18n 折叠点） | MVP 不引 i18next，但文案集中到 `locales/zh-CN.ts` |
| 目录入口 | `ui/src/` 全部重写 | 按用户要求直接删除旧前端 |

## 非目标

- 不迁多语言、不引 LLM、不引 GraphQL、不引 SSR、不引 Redux。
- 不扩业务范围（结算币种、多仓隔离、序列号批次等仍按现有后端口径）。
- 不替换后端 API（字段、路径、鉴权协议保持不变）。

## 顶层里程碑

1. **M0 · 脚手架打通**：Vite + React + TS + Tailwind + shadcn + Router + Query + Axios 骨架跑通 `/auth/options`、登录、`/me`。
2. **M1 · 主数据 + 库存只读**：商品/供应商/客户/仓库/库存查询/流水/导出。
3. **M2 · 单据闭环**：采购入库/退货、销售出库/退货、盘点、调整全生命周期（创建 → 提交 → 审核 → 作废 → 导出）。
4. **M3 · 对话式录单 + 看板**：会话 UI + 草稿面板、老板大屏（KPI/趋势/热销/预警）。
5. **M4 · 结算 / 审计 / 管理控制台**：应收应付、对账、附件、审计日志、RBAC 矩阵、高级参数。
6. **M5 · 打磨**：E2E 对照、性能/可访问性/动效润色、懒猫 lpk 打包验证、上线回滚。

详见 [19-task-breakdown.md](./19-task-breakdown.md)。

## 约束与继承

- 金额统一 `*_cents`；时间统一 RFC3339 UTC。
- 所有落账接口必须携带 `Idempotency-Key`。
- OIDC 统一登录优先，本地登录兜底；`401` 自动 refresh；refresh 失败清 token 跳登录。
- 懒猫云 `lzc-manifest.yml` 打包入口仍为 `dist/`，构建产物路径不变。
- Lazycat / 懒猫平台规范与现有流程不变。

---

**阅读建议**：审阅计划时可先看 `00 → 01 → 03 → 19`，掌握「为什么做、做什么、怎么拆」，再深入细节文档。
