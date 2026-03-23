# Implementation Brief: v0.5-type-rbac

- generated_at: 2026-03-23T17:05:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进权限细化，当前阶段把录单 / 提交能力从业务域级继续拆到单据类型级。
- notes:
  - 现有矩阵已经支持采购、销售、库存三组录单 / 提交权限。
  - 当前目标是进一步拆到采购入库、采购退货、销售出库、销售退货、盘点、调整六类单据。
  - 需要兼容旧业务域配置，不能让已保存矩阵在升级后失真。
- scope_hint:
  - 后端：共享权限模型、六类 create / submit 路由与 service
  - 前端：控制台矩阵列、页面能力判断、聊天提交映射
  - 验证：局部回归与全量 `make verify`
