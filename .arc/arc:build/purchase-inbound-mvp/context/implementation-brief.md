# Implementation Brief: purchase-inbound-mvp

- generated_at: 2026-03-12T06:36:46.255815+00:00
- project_path: /Users/iluwen/Documents/Code/lazycat/cloudpsi
- input_source: 用户指令（2026-03-12）：继续完成 cloudpsi；按“最简单可用”推进，实现采购入库闭环（落账 + 库存台账），并保留对话式录单入口。
- notes:
  - 当前仓库已具备：docs + naming 冻结、Go backend 骨架（auth + conversation stub）、SolidJS UI 骨架（聊天联调页）、lzc 打包脚本。
  - 本次目标：打通 Milestone 1 —— “采购入库闭环”，以库存流水为准生成库存查询；对话 commit 从占位升级为真实落库。
  - 最简约束：单仓、禁止负库存（出库未实现）、不做成本估值（仅保留 unit_cost_cents 字段）。
- scope_hint:
  - 主要修改：`backend/internal/**`（新增实体/仓库/用例/控制器/路由）
  - 次要修改：`ui/src/**`（可选：增加库存/单据查询入口）
  - 文档按需补充：`docs/*`
