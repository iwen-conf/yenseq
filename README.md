# 营序 YENSEQ（工程代号 cloudpsi）

> 品牌升级方向：中文 **营序**、英文 **YENSEQ**，主张「让经营，井然有序。」。**商标/域名/应用商店改名和发布尚未完成**；历史项目与部署仍为 CloudPSI / 懒猫进销存。查看 [品牌和产品化文档](docs/brand/README.md)。

**产品定义**：面向中小商贸团队的轻量化经营管理平台，以快捷录单、单据与库存可追溯、往来账款和经营洞察建立真实价值。首发客群、门店供应链扩展边界及功能现状正在按 [产品定义](docs/brand/01-positioning-and-brand.md) 与 [差距审计](docs/brand/03-capability-gap-audit.md) 复核。

**现行产品化路线（2026-10-24，规划提案）：**先读 [产品战略与缺口](docs/brand/07-product-strategy-and-gap-decisions.md) → [阶段路线图](docs/brand/08-product-roadmap.md) → [用户体验规格](docs/brand/09-core-experience-and-release-gates.md) → [工程实施清单](docs/brand/10-engineering-work-packages.md)。这些是升级规划，**不代表相应安全问题已修复、功能已验收或发布已获授权**。

**详细落地计划（2026-10-24）**：[16 周执行表](docs/brand/11-execution-master-plan-2026Q4-2027Q1.md) · [身份与账实正确性](docs/brand/12-security-data-integrity-plan.md) · [主数据与体验](docs/brand/13-onboarding-and-experience-plan.md) · [发布与恢复](docs/brand/14-quality-operations-release-plan.md) · [客户试点](docs/brand/15-pilot-and-commercial-plan.md) · [39 项执行任务](docs/brand/16-execution-task-register.md)。均为待实施方案，不代表通过验收。

**研发领取入口**：[39 张详细任务卡](docs/brand/tasks/README.md)（每张独立文件，含具体修改步骤、异常测试及验收）。**初始均为计划态，不代表修复或发布已完成。**

**让 Coding Agent 一次性开始执行：**[复制这份任务提示词](docs/brand/18-autonomous-agent-task-prompt.md)，把其中 `TASK_ID` 换成要做的任务编号；有仓库和终端权限的 Agent 才能真正编译、测试和提交代码。

**给开发人员/Coding Agent 的施工入口：** [39 张逐步执行任务卡](docs/brand/tasks/README.md) · [统一无询问执行手册](docs/brand/17-no-questions-execution-handbook.md) · [开工脚本](scripts/yenseq-task.sh)。先 `bash scripts/yenseq-task.sh show YS-EX-001`，然后 `start`、按任务卡第 0 节逐项改和测，再 `check`、`record` 留痕。运行测试通过不等于真实客户或发布验收通过。

## 工程及历史能力说明

以下为现有 cloudpsi 工程的功能与运行说明；**不代表所有功能已完成商业化验收**。

交互式问答录单的进销库存管理系统，面向小团队的基础进销存场景，当前版本聚焦：

- 采购入库、采购退货、销售出库、销售退货、盘点、调整闭环
- 库存台账与库存流水对账
- 基础审核流、审计日志、应收应付与收付款台账
- 交互式问答录单、查库存、查单据、聊天建档
- 老板视角工作台：经营趋势、预警、热销商品和最近单据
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

## 实时同步

CloudPSI 当前只使用进程内 liveSync bus，适合同一实例内的页面实时联动。

说明：

- 前端统一连接 `/api/v1/sync/events`
- 同浏览器标签页走本地广播
- 同一后端实例内的不同会话走服务端 SSE

## 验证

统一执行：

```bash
make verify
```

提审素材：

```bash
make capture-screenshots
```

分项执行：

```bash
cd backend
go test ./...

cd ../ui
npm test
npm run build
npm run test:e2e
npm run capture:screenshots
```

## 构建打包（懒猫云）

```bash
sh build.sh
```

构建产物输出到 `dist/`：

- `dist/backend`：Linux amd64 后端二进制
- `dist/web/`：前端静态文件

## 文档

见 `docs/README.md`（推荐阅读顺序）、`docs/naming.md`（名称/代号/包名/端口等标识冻结）和 `docs/release-prep/README.md`（提审材料入口）。
