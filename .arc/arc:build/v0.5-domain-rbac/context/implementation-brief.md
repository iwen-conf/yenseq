# Implementation Brief: v0.5-domain-rbac

- generated_at: 2026-03-23T16:49:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进权限细化，当前阶段从通用录单 / 提交能力下沉到按业务域分组的矩阵能力。
- notes:
  - 当前系统已经分离了录单、提交、审核、作废、导出等能力。
  - 当前缺口是录单 / 提交仍然按通用能力控制，无法区分采购、销售、库存。
  - 这轮目标是拆成采购、销售、库存三组。
- scope_hint:
  - 后端：共享权限模型、create / submit 路由与 service 分组化
  - 前端：控制台矩阵列、页面能力判断、聊天提交映射
  - 验证：局部回归、全量 `make verify`
