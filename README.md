# CloudPSI（cloudpsi）

交互式问答录单的进销库存管理系统，面向小团队的基础进销存场景，当前版本聚焦：

- 采购入库、采购退货、销售出库、销售退货、盘点、调整闭环
- 库存台账与库存流水对账
- 基础审核流、审计日志、应收应付与收付款台账
- 交互式问答录单、查库存、查单据、聊天建档
- 老板视角工作台：经营趋势、预警、热销商品和最近单据
- Lazycat 微服 `OIDC` 统一登录 + 本地账号兜底

## 快速开始（本地开发）

后端：

```bash
cd backend
go run .
```

前端：

```bash
cd ui
npm install
npm run dev
```

## 实时同步

CloudPSI 当前只使用进程内 liveSync bus，适合同一实例内的页面实时联动。

说明：

- 前端统一连接 `/api/v1/sync/events`
- 同浏览器标签页走本地广播
- 同一后端实例内的不同会话走服务端 SSE

## 验证

统一执行：

```bash
make verify
```

提审素材：

```bash
make capture-screenshots
```

分项执行：

```bash
cd backend
go test ./...

cd ../ui
npm test
npm run build
npm run test:e2e
npm run capture:screenshots
```

## 构建打包（懒猫云）

```bash
sh build.sh
```

构建产物输出到 `dist/`：

- `dist/backend`：Linux amd64 后端二进制
- `dist/web/`：前端静态文件

## 文档

见 `docs/README.md`（推荐阅读顺序）、`docs/naming.md`（名称/代号/包名/端口等标识冻结）和 `docs/release-prep/README.md`（提审材料入口）。
