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

> 删除：Vue 的 `__VUE_*__` define、`vue` alias。新增：`react-swc`、`vite-tsconfig-paths`。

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

- `cloudpsi-0.4.0.lpk` 已在项目根（Vue 版本），保留作为上线失败的紧急回滚包。
- 新版本每次 `make build` 产出 `cloudpsi.lpk`，**归档**到 `docs/release-prep/generated/`（或自建 `artifacts/`）。
- 回滚：懒猫微服管理页手动卸载新 lpk → 安装上一版本 lpk。

## 12. 本地开发流程

1. `cd backend && go run .`（后端 :8115）
2. `cd ui && npm install`（首次）
3. `cd ui && npm run dev`（前端 :3000，自动 proxy /api → :8115）
4. 开浏览器 `http://localhost:3000`
5. 登录：本地账号 / OIDC（取决于 `GET /auth/options`）

## 13. 升级旧数据

无。后端数据库、字段、枚举不变；新前端只是替换展示层。升级路径 = 只替换 `dist/web/`。
