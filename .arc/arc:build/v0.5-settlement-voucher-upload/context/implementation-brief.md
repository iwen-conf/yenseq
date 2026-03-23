# Implementation Brief: v0.5-settlement-voucher-upload

- generated_at: 2026-03-23T14:09:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进 roadmap，当前阶段补齐结算凭证真实文件上传与受控访问。
- notes:
  - 结算页已支持凭证元数据录入，但之前还不能上传真实文件。
  - 当前目标是在不引入对象存储的前提下，先完成本地落盘、接口上传和受控打开。
  - 这轮要覆盖收款与付款两条路径。
- scope_hint:
  - 后端：`wire.go`、`settlement_attachment.go`、结算路由
  - 前端：`api.ts`、`useSettlementWorkspace.ts`、`SettlementPage`
  - 验证：Go controller test、Vitest、Playwright、`make verify`
