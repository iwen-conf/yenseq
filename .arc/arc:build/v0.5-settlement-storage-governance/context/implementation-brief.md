# Implementation Brief: v0.5-settlement-storage-governance

- generated_at: 2026-03-23T14:18:00+08:00
- project_path: /Users/iluwen/Documents/Code/Lazycat/Projects/cloudpsi
- input_source: 用户继续推进项目收尾，当前阶段补齐本地凭证目录的清理与容量治理。
- notes:
  - 结算凭证真实上传已经可用，但上传目录还缺少清理和容量约束。
  - 这轮目标是避免本地目录无限增长，同时不影响“先上传再登记”的录单节奏。
  - 方案采用“过期孤儿文件清理 + 总容量阈值拒绝上传”。
- scope_hint:
  - 后端：`wire.go`、`settlement_attachment.go`
  - 验证：controller 测试、`make verify`
