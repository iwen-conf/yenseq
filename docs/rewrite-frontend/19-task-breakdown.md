# 19 · 任务拆分与里程碑

> 颗粒度：每个任务控制在 1~2 个工作日可完成，便于分批 Review。验收标准写在"DoD"（Definition of Done）。

## M0 · 脚手架（1~2 天）

| 任务 | DoD |
|------|-----|
| T0.1 清理旧前端（`ui/src`、`ui/src-vue`、旧 style） | `git status` 只剩空 `ui/src/` + 配置 |
| T0.2 重写 `package.json` 依赖清单（React 19 + 所有新库） | `npm install` 无严重错误；`npm ls` peer 合理 |
| T0.3 重写 `vite.config.ts`、`tsconfig.*`（严格化） | `npm run typecheck` 空工程通过 |
| T0.4 初始化 shadcn（`init` + `add` 首批组件） | `src/components/ui/` 含 button、dialog、form、table 等 |
| T0.5 搭 `main.tsx` + `providers.tsx` + `router.tsx` 最小骨架 | `npm run dev` 访问 `/` 可见占位页面 |
| T0.6 搭 Auth shell、App shell、404 / 403 页 | `/`、`/login`、`/xxx` 导航均可 |
| T0.7 API client + auth store + `RequireAuth` + login/register/OIDC callback | 本地账号登录 → 进入 `/dashboard` 占位 |

**里程碑 DoD**：本地登录 + 未登录拦截 + 基础壳 + 空看板跑通。

## M1 · 主数据 & 库存（3~4 天）

| 任务 | DoD |
|------|-----|
| T1.1 `@/lib/api/resources/master-data.ts` + hooks | list/detail/create/update/import 全接口可调 |
| T1.2 商品列表 + 新建 / 编辑 / 导入模板 / 导入 | 能录入商品并在表格中看到 |
| T1.3 供应商 / 客户 / 仓库 同构实现 | 四个主数据页完整 |
| T1.4 `AmountInput` / `AmountDisplay` / `DateTimeDisplay` / `StatusPill` | 单测绿 |
| T1.5 `DataTable` 通用组件（分页/密度/空态/骨架） | 商品/供应商等列表用它 |
| T1.6 库存查询页 `/inventory` + 抽屉查看流水 | 搜索 + 导出 Excel 可用 |
| T1.7 库存流水页 `/inventory/movements` + 虚拟滚动 + 导出 | 1000+ 条流畅 |

## M2 · 单据闭环（5~6 天）

| 任务 | DoD |
|------|-----|
| T2.1 `@/lib/api/resources/purchase-inbound.ts` + hooks + schema | 单测覆盖 |
| T2.2 采购入库：列表 / 详情 / 新建 / 提交 / 审核 / 作废 / 导出 | E2E 通过 |
| T2.3 销售出库（含库存不足处理 Dialog） | E2E 通过 |
| T2.4 采购退货 / 销售退货（需要选源单、按源行回传） | E2E 通过 |
| T2.5 盘点单（按仓库 pre-fill 商品 + on-hand）| E2E 通过 |
| T2.6 调整单（正负红绿视觉）| E2E 通过 |
| T2.7 单据详情共用：`PageHeader`、`StatusPill`、`Timeline`、`ActionBar`、`AuditStrip` | 所有单据一致 |
| T2.8 全局幂等 key 注入（regex 白名单）| `/approve` 断网重试不重复落账 |

## M3 · 对话录单 + 看板（3~4 天）

| 任务 | DoD |
|------|-----|
| T3.1 `conversation-store` + `ChatPane` + `DraftPanel` + `CommitPreviewDialog` | 手动跑对话顺畅 |
| T3.2 与 `/conversations` 三接口对接 + 持久化草稿 | 刷新页面草稿还在 |
| T3.3 命令面板 `⌘K`（新建、搜索、快捷指令） | 常用意图 1~2 击可触发 |
| T3.4 看板 `/dashboard`：4 张 KPI + 趋势 + 热销 + 预警 + 最近单据 | 接口全绿、count-up 动画 |
| T3.5 运营报表导出 | blob 下载 |

## M4 · 结算 / 审计 / 管理（3~4 天）

| 任务 | DoD |
|------|-----|
| T4.1 应收 / 应付列表 + 抽屉详情 + 流水 | 全接口对接 |
| T4.2 收款 / 付款登记（含附件上传、幂等） | E2E 通过 |
| T4.3 客户 / 供应商对账汇总 + 导出 | Excel 可下载 |
| T4.4 审计日志 + 展开 JSON | 过滤/搜索 OK |
| T4.5 成员与角色（新建 / 改角色 / 启停 / 重置密码） | 防自禁用/改自身角色 |
| T4.6 管理控制台 RBAC 矩阵 + 告警阈值 | 保存后其它页面按钮状态即时变化 |
| T4.7 CONFLICT 处理（管理控制台）| Dialog 提示 + 重拉策略 |

## M5 · 打磨（2~3 天）

| 任务 | DoD |
|------|-----|
| T5.1 无障碍：focus ring / aria / 对比度全面过一遍（Axe） | 无 critical 违规 |
| T5.2 文案审校：过一遍 `locales/zh-CN.ts` | 无英文残留 |
| T5.3 动效 reduced-motion 路径校验 | 设置里关闭动效后仍可用 |
| T5.4 性能：路由懒加载、chunk 大小 | 首屏 JS gzipped ≤ 400KB |
| T5.5 E2E 全套绿 + `capture-screenshots` 重拍 | 提审素材更新 |
| T5.6 `make verify` 通过 + 本地 `make install` 验证 | lpk 可装可登 |
| T5.7 文档收尾：更新 `README.md`、`docs/release-prep/*` | 提审/发布可落地 |

## 依赖图（关键顺序）

```
M0 → M1.1~1.5 → M2 → M3 → M4 → M5
         │        │       │
         ├────────┴───────┘
         │
         └─→ M1.6~1.7（可与 M2 并行）
```

## 任务颗粒度建议

每个任务 commit 一次以上。推荐 commit 风格：

- `feat(ui): scaffold react entry & providers`
- `feat(ui/auth): implement local login with OIDC fallback`
- `feat(ui/master-data): products list + import`
- `refactor(ui): extract DataTable from docs list`
- `test(ui): add conversation state machine coverage`
- `chore(ui): remove legacy Vue sources`

## 阻塞点识别（提前暴露）

- **后端是否暴露 `live-sync`** → 若延后，dashboard 走 auto-poll；不阻塞 M3
- **OIDC 回调 payload 与当前 hash 参数一致性** → 需 M0 先联调一次
- **仓库 API（POST/PATCH）是否可写** → 影响 M1.3；若只读，就把 `/warehouses` 新建入口隐藏
- **后端 `audit-logs` 是否支持按 `doc_type` 精准过滤** → 影响 M4.4；需提前 curl 验一次

## 验收总清单（Exit to Production）

- [ ] 全部 M0~M5 任务 DoD 满足
- [ ] `npm run typecheck` 0 error
- [ ] `npm run lint` 0 error / 0 warn（严格）
- [ ] `npm run test` 全绿，覆盖率：format/schema/hooks ≥ 80%
- [ ] `npm run test:e2e` 主路径 100% 绿
- [ ] 首屏 JS（gzipped）≤ 400KB
- [ ] Axe 无 critical 违规
- [ ] `make build` 产出 `cloudpsi.lpk`；本地安装成功；非 admin 账号登录验证权限 OK
- [ ] `docs/rewrite-frontend/` 与实际代码一致（偏差要标注在 README 决策速查表）
