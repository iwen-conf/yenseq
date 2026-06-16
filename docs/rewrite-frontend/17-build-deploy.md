# 17 · 构建与部署

## 1. 现状与约束（不改）

- 产物结构：`dist/backend`（Go 可执行文件）+ `dist/web/`（前端静态资源）
- `lzc-manifest.yml` 路由：
  - `/ → file:///lzcapp/pkg/content/web`
  - `/api/ → exec://8115,/lzcapp/pkg/content/backend --db /lzcapp/var/backend.db`
- `build.sh` 流程：后端 cross-compile → 前端 `npm install && npm run build`
- `Makefile` 已有：`build`、`install`、`ui-test`、`ui-build`、`ui-e2e`、`capture-screenshots`、`verify`

**本次重写不改变打包目录与 manifest**；所有修改都在 `ui/` 内部。

## 2. Vite 配置（重写后）

```ts
// ui/vite.config.ts
import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react-swc'
import tailwindcss from '@tailwindcss/vite'
import tsconfigPaths from 'vite-tsconfig-paths'

export default defineConfig({
  plugins: [react(), tailwindcss(), tsconfigPaths()],
  build: {
    outDir: '../dist/web',
    emptyOutDir: true,
    target: 'es2022',
    sourcemap: false,
    chunkSizeWarningLimit: 600,
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8115',
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/api/, ''),
      },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
    exclude: ['e2e/**', 'node_modules/**', 'dist/**'],
    css: true,
    globals: false,
  },
})
```

> 当前 Vite 配置使用 React SWC 与路径别名插件，不需要额外框架 define 或 alias。

## 3. 环境变量

`.env.development`：

```
VITE_API_BASE_URL=/api/v1
```

`.env.production`：

```
VITE_API_BASE_URL=/api/v1
```

> 开发期 dev proxy 已把 `/api` 重写成无前缀打到 `http://localhost:8115`；后端路由仍带 `/v1/…`。确认后端端口与现有 8115 一致；若有变更，统一在 dev proxy 更新。

## 4. `package.json` 脚本

```jsonc
{
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "preview": "vite preview",
    "typecheck": "tsc -b --noEmit",
    "lint": "eslint . --max-warnings=0",
    "format": "prettier --write .",
    "test": "vitest run",
    "test:watch": "vitest",
    "test:coverage": "vitest run --coverage",
    "test:e2e": "playwright test",
    "capture:screenshots": "playwright test e2e/capture.spec.ts"
  }
}
```

## 5. `tsconfig.app.json`（严格化示例）

```jsonc
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "jsx": "react-jsx",
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "exactOptionalPropertyTypes": true,
    "verbatimModuleSyntax": true,
    "noFallthroughCasesInSwitch": true,
    "noImplicitOverride": true,
    "lib": ["ES2022", "DOM", "DOM.Iterable"],
    "types": ["vite/client", "@tanstack/react-query", "node"],
    "baseUrl": ".",
    "paths": { "@/*": ["src/*"] }
  },
  "include": ["src"]
}
```

## 6. 产物路径与检查

- `dist/web/index.html`、`dist/web/assets/*.js`、`.css`
- `dist/backend`（Go 构建，维持不变）
- `build.sh` 无需改动（仍是 `cd ui && npm install && npm run build`）

## 7. 懒猫 lpk 打包

```
make verify           # 本地先跑：单测 + 前端 build + e2e
make release-prep     # 产出截图（若需提审）
make build            # lzc-cli project build -o cloudpsi.lpk
make install          # 本地懒猫微服安装
```

首次打包需要本地有 `lzc-cli`；若没有，参考 `docs/release-prep/developer-center-checklist-v0.5.0.md` 的要求。

## 8. 版本号与缓存

- `index.html` 不缓存；`assets/*.[hash].js|.css` 带 Vite 自动生成的 hash，永久缓存
- 若升级后 `service worker` 或 PWA（MVP 不做）导致缓存顽固，直接清除 `lzcapp:cloudpsi:*` 即可

## 9. 前端错误上报（MVP 占位）

- `src/app/error-boundary.tsx`：捕获 render error → `console.error` → 将来接 Sentry/自建
- `window.onerror` / `window.onunhandledrejection`：全局 catch，显示 `ErrorState`，**不出 stack** 给用户
- 日志字段：`userId`、`userRole`、`path`、`errorCode`、`errorMessage`

## 10. CI / Gitea Actions（可选）

现有仓库在 `.gitea/` 有 Actions 目录。若启用：

```yaml
# .gitea/workflows/ui.yml（示意）
name: ui
on: [push]
jobs:
  ui-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: '20.19' }
      - run: cd ui && npm ci
      - run: cd ui && npm run typecheck
      - run: cd ui && npm run lint
      - run: cd ui && npm run test
      - run: cd ui && npm run build
```

## 11. 回滚策略

- `cloudpsi-0.4.0.lpk` 已在项目根，保留作为上线失败的紧急回滚包。
- 新版本每次 `make build` 产出 `cloudpsi.lpk`，**归档**到 `docs/release-prep/generated/`（或自建 `artifacts/`）。
- 回滚：懒猫微服管理页手动卸载新 lpk → 安装上一版本 lpk。

## 12. 本地开发流程

1. `cd backend && go run .`（后端 :8115）
2. `cd ui && npm install`（首次）
3. `cd ui && npm run dev`（前端 :3000，自动 proxy /api → :8115）
4. 开浏览器 `http://localhost:3000`
5. 登录：本地账号 / OIDC（取决于 `GET /auth/options`）

## 13. 升级旧数据

当前版本支持从旧 CloudPSI SQLite 数据库迁移式升级。包名、子域名和数据库路径保持不变：

- `package`: `cloud.lazycat.app.cloudpsi`
- `application.subdomain`: `cloudpsi`
- SQLite 路径：`/_lzc/files/home/cloudpsi/backend.db`
- 上传附件：`/_lzc/files/home/cloudpsi/uploads`
- 备份归档：`/_lzc/files/home/cloudpsi/backups`
- 旧版本 `/lzcapp/var/backend.db` 升级时需要先备份，再迁移到懒猫文件区

升级时 Lazycat 会按同一应用包替换 lpk；后端启动后先执行当前 schema 初始化，再在 seed 运行后执行 `bootstrap.BackfillLegacyData`：

1. 补旧商品分类：由旧 `products.category_name` 生成 `product_categories` 并回填 `products.category_id`。
2. 补旧默认仓库归属：如果存在旧 `wh_default`，创建 `org_legacy_default` / `store_legacy_default`，并给旧非全局角色用户补 `user_store_memberships`。
3. 补旧单据金额：由旧行项目 `qty * unit_price_cents` 回填 `line_subtotal_cents`、`line_total_cents`、单据汇总金额和 `due_at`。
4. 补旧数据域：按 `warehouse_id` 回填进销存单据和库存流水的 `store_id` / `org_node_id`。

验证入口：

```bash
cd backend && go test ./internal/bootstrap -run TestBackfillLegacyDataMigratesV04SQLiteData -count=1
make build
lzc-cli lpk lint cloudpsi.lpk
```
