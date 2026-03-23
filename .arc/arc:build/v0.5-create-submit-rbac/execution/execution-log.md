# Execution Log

## 2026-03-23

- 扩展权限矩阵，新增 `create_documents / submit_documents`。
- create / submit 路由改接动态权限中间件。
- 文档 service 通过 context 读取 actor role 并在 create / submit 时校验矩阵。
- 控制器为 create / submit 和聊天提交注入 actor role 上下文。
- 前端录单按钮、提交审核按钮和聊天确认提交按钮按权限隐藏或禁用。
- `make verify` 全量通过。
