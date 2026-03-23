## What

- 新增总览页经营报表 Excel 导出
- 复用 dashboard 统计 helper，统一接口与导出口径
- 补齐控制器测试、页面单测和浏览器下载回归

## Why

- 兑现 `roadmap` v0.4 的经营报表条目，让老板视角有直接可下载的报表交付

## Testing done

- `cd backend && go test ./...`
- `cd ui && npm test`
- `cd ui && npm run build`
- `cd ui && npm run test:e2e`
- `make verify`
