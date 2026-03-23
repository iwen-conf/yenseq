# Implementation Plan

- task_name: v0.5-admin-console
- generated_at: 2026-03-23T14:47:00+08:00

## Goal

- 为 CloudPSI 增加一个真正可配置的高级管理控制台。
- 让权限矩阵和预警策略持久化，并在工作台和 Dashboard 中生效。

## Scope

- 新增系统设置模型和控制台读写接口。
- 新增控制台 tab、权限矩阵页面和预警策略配置。
- 让前端能力判断和 Dashboard 预警读取控制台配置。

## Steps

1. 新增系统设置模型和控制台接口。
2. 让 Dashboard 预警读取控制台策略。
3. 新增前端控制台页面与 workspace hook。
4. 把前端能力判断改为“静态 guardrail 与矩阵配置的交集”。
5. 补齐单测与 E2E，再执行 `make verify`。

## Risks

- 若直接让矩阵越过后端 guardrail，容易产生“前端可见但后端拒绝”或反向安全风险。
- 若把所有预警都默认关闭，会削弱老板视角的演示效果。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除控制台 tab、系统设置接口和 Dashboard 策略读取。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/navigation.test.ts src/workspace/hooks/useAdminConsoleWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "admin console updates dashboard alert policies"`
- `make verify`
