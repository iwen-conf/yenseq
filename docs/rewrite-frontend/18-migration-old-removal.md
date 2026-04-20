# 18 · 旧前端删除与迁移

## 1. 清单

### 1.1 要删除（用户已同意）

```
ui/src/                               # 旧 Vue 源码 + api.ts
├── api.ts                             ❌ 删（但先 copy 类型到 @/types/api.ts）
├── index.css                          ❌ 删（全部 Tailwind class 一起丢）
├── workspace/                         ❌ 删（里面的 helpers/test 均 Vue 特定）
│   ├── helpers.ts / helpers.test.ts
│   ├── liveSync.ts / liveSync.test.ts
│   ├── navigation.ts / navigation.test.ts
│   ├── print.ts / print.test.ts
│   ├── types.ts
│   └── hooks/
└── test/                              ❌ 删（Vue 的测试基建）

ui/src-vue/                           # 旧 Vue 第二入口
├── admin-defaults.ts                  ❌ 删（但先保留 RBAC 默认 matrix 到 @/lib/rbac/role-matrix.ts）
├── app.ts                             ❌ 删
├── main.ts                            ❌ 删
├── page-constants.ts                  ❌ 删
├── pages/*.ts                         ❌ 删
└── stores/**                          ❌ 删
```

### 1.2 要保留 / 重写

```
ui/
├── e2e/                               ✅ 保留目录；测试文件按新 UI 重写
├── index.html                         ✅ 保留（需改 root id 与 meta）
├── package.json                       ♻️ 重写 dependencies / devDependencies
├── package-lock.json                  ♻️ 重新生成（npm install）
├── playwright.config.ts               ✅ 保留（必要时调 baseURL）
├── tsconfig.json / tsconfig.app.json / tsconfig.node.json   ♻️ 调严格化
└── vite.config.ts                     ♻️ 重写（Vue → React + SWC）
```

### 1.3 要**参考**再删（知识迁移）

| 旧文件 | 迁移目标 |
|--------|----------|
| `ui/src/api.ts`（1421 行） | 拆到 `@/lib/api/resources/*.ts` + `@/types/api.ts` |
| `ui/src/index.css` 的自定义 CSS var / 组件样式 | 合并到 `@/styles/globals.css`（`@theme`）+ shadcn 组件样式 |
| `ui/src-vue/admin-defaults.ts` 的 RBAC 默认值 | `@/lib/rbac/role-matrix.ts` |
| `ui/src-vue/stores/modules/state.ts` 的 shell state 结构 | `@/lib/stores/shell-store.ts`（只抄概念，不抄字段） |
| `ui/src/workspace/liveSync.ts` 的 SSE 重连策略 | `@/lib/api/resources/live-sync.ts` |
| `ui/src/workspace/print.ts` 的打印样式逻辑 | `@/lib/print.ts` + `@media print` CSS |
| `ui/e2e/capture.spec.ts` 的截图脚本骨架 | 新 E2E 保留但选择器全改 testid |

## 2. 迁移步骤（建议顺序）

1. **冻结旧前端**：在 `ui/src.vue.bak/`（或分支）备份一次，便于随时回看。*不提交到 main*，只临时在工作区。
2. **引入新依赖**：修改 `package.json`（见 [02](./02-tech-stack.md)），`npm install`。确认 `npm run build` 可以跑到 "找不到入口" 这一步。
3. **重写 vite.config.ts、tsconfig**：跑通 `npm run typecheck`（空工程）。
4. **搭骨架**：`main.tsx` + `providers.tsx` + `router.tsx` + 一个空 `AppShell` + `LoginPage`，让 `npm run dev` 能打开登录页。
5. **初始化 shadcn**：`npx shadcn@latest init` → 选 Tailwind v4 → 写入 `components.json`。按 [02](./02-tech-stack.md) 的清单 `add` 组件。
6. **API 客户端迁移**：把 `ui/src/api.ts` 的**类型**原样复制到 `@/types/api.ts` 做首个快照；然后按资源拆 `@/lib/api/resources/*.ts`，**不保留旧 axios 实例**（换 `@/lib/api/client.ts`）。
7. **按 M1 → M5 做业务模块**（见 [19](./19-task-breakdown.md)）。
8. **删除旧前端**：所有 feature 可跑起来后，`git rm -r ui/src ui/src-vue`（及 `src.vue.bak/`）。
9. **重写 E2E**：`e2e/*.spec.ts` 全部重写为新 testid，`capture.spec.ts` 保证 `make capture-screenshots` 可用。
10. **一次 `make verify`** 全绿后收尾。

## 3. 删除命令

```bash
# 建议分两步，防止误删
git rm -rf ui/src-vue
git rm    ui/src/api.ts ui/src/index.css
git rm -rf ui/src/workspace ui/src/test
# 为新代码留空目录（新建首个 ts/tsx 后 git 自然识别）
```

## 4. 风险点

- **类型丢失**：旧 `api.ts` 有 1400+ 行联合类型，拆散时要保证完整；用 `tsc --noEmit` 全量 check。
- **权限默认值不一致**：`admin-defaults.ts` 里若与后端 `/admin-console` 初始值有差异，以后端返回值为准；默认值只是"点击重置"兜底。
- **SSE 连接文本化**：`liveSync.ts` 里的重连 backoff、消息 parse 逻辑需精确迁移；别漏 `keepalive` 字段。
- **打印样式**：`print.ts` 的 DOM 克隆策略在 React 下需要换成 `useReactToPrint` 或自写 iframe clone；MVP 可先不做，标为后续。
- **e2e 选择器完全失效**：旧脚本按 `[data-v-…]` 或 Element Plus class 定位，全部失效；必须重写。

## 5. 验证

- `git status`：只剩新 React 代码 + 配置；无裸 `.vue` / `useStore` / `defineComponent` 出现。
- `grep -r "vue" ui/src` 应为空（排除 `legacy-vue` 命名注释）。
- `grep -r "from 'pinia'" ui/src` 应为空。
- `grep -r "element-plus" ui/src` 应为空。
- `npm run build` 产物 ≤ 1.5MB（压缩后 < 400KB gzipped）。
- `dist/web/index.html` 中含 Vite 注入的 React bundle。
- 懒猫本地安装测试：`make install` 后访问 `cloudpsi.<box>.lzc.app` 能完整登录并录一张单据。

## 6. 回滚

若出现不可预见的上线问题：

1. 停止新版 lpk 安装（`lzc-cli app uninstall cloudpsi`）
2. 安装 `cloudpsi-0.4.0.lpk`（仓库内备份）
3. 数据库不受影响，用户体验退回到 Vue 旧版
4. 在开发分支修复后重新提审

## 7. 迁移完成检查清单

- [ ] `ui/src-vue/` 不存在
- [ ] `ui/src/api.ts`、`ui/src/index.css`、`ui/src/workspace/`、`ui/src/test/` 不存在
- [ ] `ui/package.json` 无 Vue/Element Plus/Pinia 依赖
- [ ] `ui/vite.config.ts` 无 Vue 相关 define/alias
- [ ] `ui/src/` 顶层有 `main.tsx`、`app/`、`features/`、`components/`、`lib/`、`styles/`、`types/`
- [ ] `npm run typecheck` 无 error
- [ ] `npm run test` 全绿
- [ ] `npm run build` 产物 ≤ 1.5MB
- [ ] `npm run test:e2e` 主路径 100%
- [ ] `make verify` 通过
