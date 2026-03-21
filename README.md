# CloudPSI（cloudpsi）

交互式问答录单的进销库存管理系统，面向小团队的基础进销存场景，当前版本聚焦：

- 采购入库、销售出库、盘点、调整四类单据闭环
- 库存台账与库存流水对账
- 基础审核流、审计日志与结算台账
- 交互式问答录单 + 后台工作台协同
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

## 构建打包（懒猫云）

```bash
sh build.sh
```

构建产物输出到 `dist/`：

- `dist/backend`：Linux amd64 后端二进制
- `dist/web/`：前端静态文件

## 文档

见 `docs/README.md`（推荐阅读顺序）、`docs/naming.md`（名称/代号/包名/端口等标识冻结）和 `docs/release-prep/v0.4-lite.md`（提审摘要）。
