# CloudPSI（cloudpsi）

交互式问答录单的进销库存管理系统（MVP：单仓、禁止负库存、不做成本估值）。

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

见 `docs/README.md`（推荐阅读顺序）与 `docs/naming.md`（名称/代号/包名/端口等标识冻结）。

