# Execution Log

- task_name: v0.4-release-prep-polish
- created_at: 2026-03-23T11:20:00+08:00

## Step 1

- modification:
  - 在 `ui/e2e/capture.spec.ts` 登录前新增登录页截图，输出 `00-login.png`
  - 同步 `docs/release-prep/screenshots.md` 和 `docs/release-prep/README.md`
- reason: 修正“截图清单要求 12 页，但自动采集只有 11 张”的交付偏差。
- risk: 登录页文案或首屏结构改动时，截图等待条件需要跟着维护。
- verification:
  - `make release-prep`

## Step 2

- modification:
  - 重跑完整发布准备流程并刷新 `docs/release-prep/generated/`
  - 将验证结果写入 `tasks/todo.md` 和本次交付档案
- reason: 让测试、构建和提审素材保持同一时间点的证据。
- risk: 当前整链依赖本地 Node、Go 与 Playwright 环境，CI 与本机环境若存在版本漂移，需要继续用 workflow 校验。
- verification:
  - `make release-prep`
