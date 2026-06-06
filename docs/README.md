# cloudpsi 文档目录

本目录是 `cloudpsi`（进销存管理系统，交互式问答）第一阶段交付：**先把需求、领域模型、对话流程与 API 约定写清楚**，再进入代码实现。

## 推荐阅读顺序

1. `requirements.md`：产品目标与范围（先对齐“做什么/不做什么”）
2. `naming.md`：项目名称与标识（代号/包名/端口/子域名）
3. `domain.md`：领域模型与库存口径（决定“数据怎么记账”）
4. `conversation.md`：交互式问答（决定“用户怎么录单/怎么追问”）
5. `api.md`：接口约定（决定“前后端怎么对接”）
6. `permissions.md`：权限模型（决定“谁能做什么”）
7. `roadmap.md`：里程碑拆分（决定“先做哪条链路”）
8. `nexus-activation.md`：Nexus / BanyanHub SDK 激活配置与管理入口
9. `release-prep/submit-now-v0.5.0.md`：当前提审总入口（决定“现在提交时先看什么、填什么、留什么证据”）
10. `release-prep/v0.5.0-summary.md`：当前提审摘要与 reviewer 核验路径
11. `release-prep/demo-script.md`：提审演示脚本（决定“演示时按什么顺序讲”）
12. `release-prep/screenshots.md`：提审截图清单（决定“截图拍哪些页面”）

## 文档约定

- 单据统一称为“**单据 Document**”，包含：采购入库单、销售出库单、盘点单、调整单等。
- 库存变更统一由“**库存流水 Stock Movement**”产生，避免直接写死库存数。
- 若出现产品/技术选型不确定，优先以“**MVP 可落地**”为目标保守选择，并在文档中留“开放问题”。
