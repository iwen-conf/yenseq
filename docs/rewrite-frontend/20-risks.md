# 20 · 风险与回滚

## 1. 风险清单（严重度 P0/P1/P2，P0 最严重）

| # | 风险 | 严重度 | 影响 | 缓解 |
|---|------|--------|------|------|
| R1 | React 19 + 部分库（Testing Library、某些 shadcn 变体）peer 不兼容 | P1 | 安装报错 / 运行时 warning | 锁版本、必要时 `--legacy-peer-deps`；issue 追踪到新版再升 |
| R2 | shadcn `@latest` 默认模板仍是 Tailwind v3 | P1 | `init` 时生成冲突的 `globals.css` | 用 `@canary` 或手工改 `components.json` 的 `tailwind.version`；必要时自写 `globals.css` |
| R3 | 1400+ 行旧 API 类型迁移遗漏字段 | P1 | 某些页面运行时 `undefined` / 类型不符 | 用 `tsc --noEmit` + 手动对比 `ui/src/api.ts` 的 export；MSW 返回完整 fixture |
| R4 | OIDC 回调参数含 hash 与 query 两套（历史兼容） | P1 | 登录无法完成 | 新 `consumeOIDCCallback` 保留 camelCase / snake_case 两套 key；添加单测覆盖全部变体 |
| R5 | 后端 `live-sync` 行为差异 | P2 | 看板/列表不能实时刷新 | 落 auto-poll fallback；live-sync 做 feature flag 开关 |
| R6 | 幂等 key regex 不够严 / 漏单 | P0 | 审核重复落账，库存错乱 | 写单测枚举所有写操作；上线前用"断网重试"演练一次 |
| R7 | TanStack Query v5 的 `onError` 默认已移除 | P1 | 全局 toast 错失 | 在 QueryCache/MutationCache 的 `onError` 上挂全局错误处理 |
| R8 | 表单 `cnyAmount` 的 `.transform` 导致 `input`/`output` 类型不一致 | P2 | `useForm` 报类型错误 | Schema 导出 `z.input` / `z.output` 两套类型；表单用 `input`，提交用 `output` |
| R9 | 虚拟滚动导致某些表格测试选择器不稳定 | P2 | E2E 随机失败 | testid 永远在 DOM 里；滚动定位后再断言 |
| R10 | Vite 7 + `@tailwindcss/vite` 最新版组合偶发 HMR 失效 | P2 | 开发效率下降 | 需要时回退到 Vite 6；issue tracker 监控 |
| R11 | 懒猫微服 lpk 静态资源路径变化 | P0 | 上线后 404 | 产物路径保持 `dist/web/`；`index.html` 中 Vite 生成相对 base；在懒猫预览环境先装一次验证 |
| R12 | 非技术用户无法理解 "幂等 key 冲突" 之类技术英文 | P1 | 老板投诉 | 错误码 → 文案全表映射（[09](./09-ux-non-technical.md) §4）；MVP 不出现英文错误 |
| R13 | 全局 `prefers-reduced-motion` 忽略 | P2 | 动效部分无法关闭 | 封装 `<FadeIn>`、`<CountUp>` 等统一读 `useReducedMotion` |
| R14 | Sonner toast 与 shadcn 内置 toast 重复 | P2 | UI 不一致 | 只保留 Sonner；shadcn `toaster.tsx` 内部改为 re-export Sonner |
| R15 | RBAC 矩阵字段新增 / 后端先行 | P1 | 前端矩阵展示不全 | PermissionProfile 用 `Record<string, boolean>` 动态渲染，未知 key 附加在"其他"组 |
| R16 | 看板 KPI 数据 `cents`/百分比误用 | P1 | 展示 100 倍偏差 | 单测覆盖所有 `formatCNY` / `fromBps`；代码审查时强制双人看 |
| R17 | Lazycat 平台 OIDC issuer 变更 | P1 | OIDC 登录失败 | 后端 `LAZYCAT_AUTH_OIDC_*` 环境变量由平台注入；前端只消费 hash，不影响 |
| R18 | 对话 commit 成功但 UI 超时显示失败 | P1 | 用户二次提交 | commit mutation `onMutate` 锁按钮；同幂等 key retry；收到结果就清 draft 并跳详情 |
| R19 | 大量 RBAC Switch 导致首次渲染慢 | P2 | 管理控制台卡顿 | 分组折叠；虚拟化；useDeferredValue |
| R20 | i18n 折叠点实现不干净，后续接 i18next 困难 | P2 | 双语迁移成本高 | 所有文案必须走 `useText('key')` 或 `t('key')`，禁止组件内硬编码中文（MVP 内部 `useText` 直接查 `zh-CN.ts`） |

## 2. 关键回滚点

### 2.1 M0 失败（脚手架跑不起来）

- 动作：保留 Vue 旧前端不动，所有改动在 feature 分支
- 回滚：`git restore .` + 删除新依赖；后端不受影响

### 2.2 M1~M4 中任一阶段失败

- 动作：保持旧 Vue 前端可继续打包（直到 M5 才物理删除旧代码）
- 回滚：合并时只合已完成模块，未完成的模块 wrap 在 route 层但隐藏入口

### 2.3 M5 上线后发现严重问题

- 回滚：安装历史 `cloudpsi-0.4.0.lpk`（仓库内备份 Vue 版本）
- 数据：无迁移，DB schema 未变；立即退回不丢数据

## 3. 监控与诊断

MVP 不引入前端监控 SDK，但预留接入面：

- `src/app/error-boundary.tsx` 有 `onError(err, info)` hook
- `window.addEventListener('unhandledrejection', ...)` 全局捕获
- 开发期：React Query Devtools 可以看缓存、失效时间线
- 生产期：`console.error` 输出统一前缀 `[cloudpsi]`，便于懒猫微服日志检索

## 4. 性能预警阈值

| 指标 | 阈值 | 超过后动作 |
|------|------|-----------|
| 首屏 JS 压缩大小 | > 400KB | 分析 chunk，调整 lazy 切分 |
| 首屏 FCP（本地懒猫微服） | > 2s | 看 provider/路由层是否阻塞 |
| 单据列表首次渲染 | > 500ms | 降低列数 / 虚拟滚动 |
| 看板首屏 API 等待 | > 1.5s | 拆成多个并发 query |

## 5. 安全

| 点 | 控制 |
|----|------|
| XSS | React 天然转义；禁止 `dangerouslySetInnerHTML`（审计日志也必须走安全展示） |
| CSRF | 走 Authorization Bearer，不依赖 cookie；不引入 `withCredentials` |
| 敏感信息 | `clear()` 清 Zustand 的 `accessToken`/`refreshToken`；`localStorage` 里只放 token，不放 PII |
| 输入过滤 | 所有表单由 Zod 校验；金额下限为 0，数量下限为 1 |
| 打印 | `iframe print` 时把 token 从 URL 移除；不把 authorization 暴露到 DOM |

## 6. 已知限制

- 不做 PWA / Service Worker（懒猫微服环境不需要）
- 不做多语言切换按钮（仅中文）
- 不做多租户切换（单组织）
- 不做个人设置中心的完整形态（只做主题/语言两项）

## 7. 变更管理

- 本目录任何文档的变更必须同步到 `README.md` 的决策速查表或对应章节
- 代码 PR 描述必须引用本目录的决策（如 `refer docs/rewrite-frontend/06-state-management.md §1.2`），便于 review
- 任何背离决策的实施必须先更新文档、再提交代码

---

**完毕。** 审阅意见可以写在每个文档底部的"本节异议"区或单独开 PR。
