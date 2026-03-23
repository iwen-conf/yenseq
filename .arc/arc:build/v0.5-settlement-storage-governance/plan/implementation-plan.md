# Implementation Plan

- task_name: v0.5-settlement-storage-governance
- generated_at: 2026-03-23T14:18:00+08:00

## Goal

- 为本地凭证目录补齐生命周期清理和容量限制。
- 保证上传路径在长期运行下不会无限膨胀。

## Scope

- 新增上传目录容量和孤儿文件宽限期配置。
- 服务启动时执行一次清理，上传前再执行一次清理。
- 超过容量阈值时拒绝新的凭证上传。

## Steps

1. 为上传配置增加目录容量与孤儿宽限期。
2. 识别结算交易已引用的内部凭证文件。
3. 清理过期孤儿文件并在上传前检查目录总容量。
4. 补齐 controller 测试并执行 `make verify`。

## Risks

- 如果宽限期太短，用户“先上传后登记”时可能误删待提交文件。
- 如果没有容量约束，本地目录会持续增长，最终影响应用可用性。

## Rollback

- 代码回滚：对本次提交执行 `git revert`。
- 功能回滚：移除上传目录治理逻辑和相关配置。
- 文档回滚：从任务记录和 arc 交付物移除本轮描述。

## Verification Plan

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `make verify`
