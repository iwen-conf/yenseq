# Implementation Plan

- task_name: v0.5-settlement-voucher-upload
- generated_at: 2026-03-23T14:09:00+08:00

## Goal

- 为结算凭证补齐真实文件上传能力。
- 让上传后的内部凭证能在结算页安全打开，并随收付款登记一起写入交易。

## Scope

- 后端新增上传目录配置、本地落盘、上传接口和受控下载接口。
- 前端新增凭证文件上传、移除和打开能力。
- 补齐单测和 E2E，覆盖收款与付款两条上传路径。

## Steps

1. 增加上传目录配置和结算附件存储控制器。
2. 注册结算附件上传 / 下载路由。
3. 前端新增上传 API、打开内部凭证 helper 和结算页上传交互。
4. 补齐回归并执行 `make verify`。

## Risks

- 若内部附件直接用裸链接打开，Bearer Token 无法自动带上，请求会失败。
- 若不限制文件类型和大小，上传路径容易被滥用。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除结算附件上传接口和前端上传入口。
- 文档回滚：从任务记录和 arc 交付物移除本轮上传能力描述。

## Verification Plan

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/helpers.test.ts src/workspace/hooks/useSettlementWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "create sales outbound and register receipt|register payable payment for supplier ledger"`
- `make verify`
