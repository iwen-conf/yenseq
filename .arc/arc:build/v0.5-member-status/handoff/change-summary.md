# Change Summary

- task_name: v0.5-member-status
- generated_at: 2026-03-23T21:15:00+08:00

## What Changed

- 成员页新增账号启用 / 停用
- 停用账号后无法继续登录
- owner / self 的关键边界已加规则保护
- 服务测试、auth 测试、页面测试和浏览器停用回归已补齐
- 提审材料同步加入成员停用能力

## Why

- 继续补齐后台管理能力，让成员治理从“可看可改角色”升级到“可控账号可用性”

## Validation

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`

## Next Steps

1. 继续补成员邀请流程。
2. 若需要更完整的审计闭环，可给成员状态变更补审计记录。
3. 可继续补供应商 / 客户导入模板下载。
