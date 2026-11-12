# 18 · 当前前端基线检查

本文件用于验收 `ui/` 的当前 React 前端基线，避免旧框架、旧入口或旧注入链路重新进入仓库。

## 1. 目录基线

`ui/src/` 是唯一前端源码入口：

```text
ui/
├── index.html
├── package.json
├── package-lock.json
├── vite.config.ts
├── tsconfig.json
├── tsconfig.app.json
├── tsconfig.node.json
├── playwright.config.ts
├── e2e/
└── src/
    ├── main.tsx
    ├── app/
    ├── components/
    ├── features/
    ├── lib/
    ├── styles/
    └── types/
```

## 2. 依赖基线

- UI 入口使用 React 19 + TypeScript。
- 构建使用 Vite + React SWC。
- 样式使用 Tailwind CSS v4 与 shadcn/ui 组件源码。
- UI 状态使用 Zustand，服务端缓存使用 TanStack Query。
- 表单使用 React Hook Form + Zod。
- 路由使用 React Router。

## 3. 清理验收

- [ ] `ui/package.json` 不包含旧框架依赖。
- [ ] `ui/package-lock.json` 不包含旧框架包。
- [ ] `ui/vite.config.ts` 不包含旧框架插件、define 或 alias。
- [ ] `ui/src/` 只包含当前 React 源码。
- [ ] 仓库不含 `lzc-manifest.yml`、`package.yml`、`lazycat-injects/`。
- [ ] `build.sh` 不复制前端注入脚本。
- [ ] 仓库不包含文件选择器运行时脚本。
- [ ] `npm run typecheck` 无 error。
- [ ] `npm run build` 通过。

## 4. 验证命令

```bash
cd ui
npm run typecheck
npm run build
```

仓库级残留扫描：

```bash
rg -n -i "old framework|legacy frontend|file chooser inject" .
```
