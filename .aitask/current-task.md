# Current Task

Task ID: task_01KT3XH40P6HEQ818PRYVY9W7J
Title: ONC-Arch T14: casbin 授权引擎替换自研 scope
Skill: (none)
Delegated By: agt_01KSEN071035HMZFY7XXEY87Q6
Active Run: run_01KT8H8PN90W5ZBXXMH4QFFDAS

## Goal

建 support/authorization(casbin Contract:Checker/PolicyManager/Querier + static_policies + seed)；授权决策走 Contract 但效果须与现行 角色×admin_console 设置 完全平价；保留数据 ScopeResolver/ScopeMiddleware 用于行级 scoping

## Inputs

完整 brief: tasks/delegations/onc-arch-T14.md (必读)。ONC 参考: ONC/backend/internal/infrastructure/support/authorization/* 与 wire/controllers.go。cloudpsi: usecase/shared/admin_console.go 全部 EnsureContextAdminConsolePermission 调用点。前置: T13。最高风险。

## Constraints

交付 unified diff patch(a/ b/ 前缀)不直接改工作树；仅针对性改动零副作用；不碰前端与 src-vue；依据 repo 实际 file:line；与工具交互用英文；每步 go build ./... && go vet ./... && go test ./... 全绿；从 RUNNING 状态 submit 触发 review；须加 casbin/casbin/v2；有效权限平价是硬要求-须写 角色×资源×动作×admin_console设置 平价测试矩阵证明 allow/deny 不变；不照搬 ONC 的 course/teacher 策略；保留 ScopeResolver+ScopeMiddleware

## Acceptance Criteria

support/authorization 存在(casbin Contract+静态策略+seed)；决策走 Contract；ScopeMiddleware 仍做行级 scoping；平价测试矩阵通过；go build+vet+test 全绿贴输出；Open Questions 说明桥接方案(a/b)与任何无法 1:1 映射的权限组合

## Context

Read:

- .aitask/current-task.md
- .aitask/skills/(none).md

## Required Output

Write result to:

- .aitask/result.md

Then submit:

```bash
aitask task submit task_01KT3XH40P6HEQ818PRYVY9W7J --from .aitask/result.md
```
