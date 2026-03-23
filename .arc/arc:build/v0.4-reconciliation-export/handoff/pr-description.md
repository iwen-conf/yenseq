## What

- 新增客户 / 供应商对账单 Excel 导出
- 扩展结算摘要字段并同步结算页展示
- 补齐控制器测试、前端单测和浏览器下载回归

## Why

- 兑现 `roadmap` v0.4 的关键财务能力，让结算页从“能查余额”升级到“能交付报表”

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
