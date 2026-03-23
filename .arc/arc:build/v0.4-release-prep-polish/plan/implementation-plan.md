# Implementation Plan

- task_name: v0.4-release-prep-polish
- generated_at: 2026-03-23T11:20:00+08:00

## Goal

- 补齐 CloudPSI v0.4 提审截图自动化中的登录页缺口。
- 重新执行发布准备链路，确保截图、测试、构建和文档保持一致。

## Scope

- 调整 Playwright 截图脚本，新增 `00-login.png`。
- 同步 `docs/release-prep` 的产物清单和使用说明。
- 更新任务记录与交付报告，保留回归证据。

## Steps

1. 修改 `ui/e2e/capture.spec.ts`，在登录态前捕获登录页截图。
2. 更新发布文档，明确自动截图产物从 11 张扩展到 12 张。
3. 执行 `make release-prep`。
4. 将验证结果写回任务记录和交付档案。

## Risks

- 登录页等待条件若过于宽松，截图可能落在骨架态或错误页。
- `make release-prep` 依赖 Playwright 浏览器安装和本机构建环境，外部依赖异常会导致整链失败。

## Rollback

- 代码回滚：对本次变更执行 `git revert`。
- 产物回滚：删除 `docs/release-prep/generated/00-login.png` 并恢复对应文档条目。

## Verification Plan

- `make release-prep`
