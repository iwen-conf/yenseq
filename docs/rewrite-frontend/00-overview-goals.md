# 00 · 目标与范围

## 1. 为什么要重写

当前前端是 **Vue 3 + Element Plus + Pinia**，`ui/src/api.ts` 已经承载 80+ 个接口，`ui/src-vue/` 与 `ui/src/` 两套源码并存，`index.css` 积累 600+ 行自定义样式，继续演进会让 UI 一致性、表单体验、非技术用户友好度都受限。

用户明确要求替换成 **React 19 + Vite + Tailwind CSS + shadcn/ui + Zustand + TanStack Query + React Router + React Hook Form + Zod + Framer Motion**。这组合在：

- **交互组件一致性**：shadcn 原子组件 + Radix 可访问性底座；
- **表单体验**：RHF + Zod 做“输入即校验、提示即友好”；
- **服务端数据**：TanStack Query 的缓存 + 自动重试 + 乐观更新；
- **高视觉冲击的看板**：Framer Motion + Recharts + Tailwind tokens；

上拥有更强组合能力，也更适合 “老板演示厚重感 + 员工快录单轻盈感” 的双目标。

## 2. 目标（Goals）

1. **功能对齐**：覆盖当前后端 `/v1/*` 所有面向用户的接口（详见 [05-api-client.md](./05-api-client.md)），不回退。
2. **非计算机用户友好**：文案平实、字体大、操作反馈清楚、错误可挽回，参见 [09-ux-non-technical.md](./09-ux-non-technical.md)。
3. **对话式录单为核心**：保留 `/conversations` 的三件套（消息、commit、cancel），并加强“聊天区 + 草稿面板 + 确认摘要”的双视图。
4. **老板看板有视觉冲击**：KPI 卡、趋势曲线、热销排行、预警列表在大屏下呈现有“上得了台面”的专业感。
5. **可测试、可回滚、可打包**：Vitest + Playwright 覆盖核心路径；`dist/` 产物直接喂给懒猫 `lzc-manifest.yml` 打 lpk。
6. **代码简洁**：遵循全局 CLAUDE.md「精简高效，无冗余」，避免无谓抽象。

## 3. 非目标（Non-goals）

- 不扩业务模型：不做多仓隔离、不做成本估值、不做多币种、不做批次/序列号。
- 不引 LLM、不引 GraphQL、不引 SSR/Next.js，不改后端契约。
- 不做多语言：MVP 中文单语，留 `locales/` 结构以便后续扩展。
- 不改认证协议：仍用后端 OIDC + 本地登录 + 双 token。
- 不做桌面客户端 / 移动端原生壳（响应式 Web 即可）。

## 4. 成功标准（Exit Criteria）

| 维度 | 指标 |
|------|------|
| 功能 | 当前 `ui/src/api.ts` 中暴露的业务接口 100% 在新 UI 中可达，且 E2E 通过 |
| 体验 | 新手在 5 分钟内独立录完一张采购入库单（对话或表单） |
| 性能 | 首屏 JS 压缩后 ≤ 350 KB；看板首屏 FCP ≤ 1.5s（本地 Lazycat 微服环境） |
| 可访问性 | 主要页面 Axe 无 critical 违规；所有交互可键盘完成 |
| 可打包 | `make build` 产出 `cloudpsi.lpk` 能在懒猫微服本地安装并登录成功 |
| 代码 | TS `strict` 通过；ESLint 无 error；Vitest 全绿 |

## 5. 用户画像（Who）

| 角色 | 关注点 | UX 要点 |
|------|--------|---------|
| 老板（owner） | 看 BI、看审计、看风险 | 看板大屏要“贵”，审计要“全” |
| 管理员（admin） | 配置权限、管用户、看对账 | 后台 UI 要密、参数要多、操作要留痕 |
| 采购（buyer） | 录入库、查库存 | 对话/快捷表单，少点击、多预填 |
| 销售（seller） | 录出库、查客户 | 对话/快捷表单 + 欠款提醒 |
| 仓管（warehouse_clerk） | 盘点、调整、看流水 | 扫码/关键字补全友好 |
| 审计（auditor） | 只读所有单据、导出报表 | 搜索/筛选/导出优先 |

## 6. 与 `docs/` 现有业务文档的关系

本计划不改变业务模型与接口契约，它依赖并引用：

- `docs/requirements.md`：MVP 范围、非负库存策略、单仓决策
- `docs/conversation.md`：意图、槽位、追问策略
- `docs/domain.md`：单据/流水口径
- `docs/api.md`：REST 约定（前缀、时间、金额、幂等）
- `docs/permissions.md`：RBAC 矩阵
- `docs/roadmap.md`：BI 看板 + 审计 + 高级控制台是“卖点”

若业务口径有歧义，以 `docs/` 为准；本计划不 re-open 业务决策。

## 7. 交付物一览

- `ui/` 下全新的 React 源码（替换旧 `src/`、`src-vue/`）
- `dist/` 构建产物（懒猫打包用）
- `docs/rewrite-frontend/` 全部计划文档（本目录）
- `ui/e2e/` 重写为基于新 UI 选择器的 Playwright 脚本
- `Makefile`/`build.sh` 若需微调会在 [17-build-deploy.md](./17-build-deploy.md) 标注
