# Implementation Brief

- task_name: v0.5-conversation-price-rbac
- generated_at: 2026-03-23T18:05:00+08:00

## Background

- 采购 / 销售录单页已经接入改价权限和默认价兜底。
- 问答录单的 `SendMessage` 仍然不感知 actor role，草稿里可能显示自定义单价，提交时才被建单 service 改回默认价。
- 当前缺口集中在聊天草稿体验和证据层。

## Objective

- 让问答录单在草稿阶段就体现采购 / 销售改价权限。
- 保持 chat 草稿、提交结果和建单 service 的单价策略一致。
- 为 conversation 层补齐自动化回归。

## Constraints

- 不覆盖现有工作区累计改动。
- 继续复用现有动态 RBAC、默认价兜底和问答录单结构。
- 改动范围控制在 conversation controller / service、测试和任务记录。
