## What

- 新增库存汇总和库存流水 Excel 导出
- 为库存页接入两个导出按钮
- 补齐控制器测试、页面单测和浏览器下载回归

## Why

- 兑现 `roadmap` 的库存流水导出条目，让库存模块具备正式下载交付能力

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
