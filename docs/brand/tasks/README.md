# 营序 YENSEQ · 39 张详细任务卡

> 任务初始 PLANNED / NOT_RUN，文档提交不代表产品完成。2026-11-12 已将 YS-EX-001/002、007、008 三个工作树合并为同一候选；见[001/002 证据](../task-evidence/YS-EX-001-002.md)、[007 证据](../task-evidence/YS-EX-007.md)、[008 证据](../task-evidence/YS-EX-008.md)。实机未升级。详见 [研发总台账](../16-execution-task-register.md)、[16周执行计划](../11-execution-master-plan-2026Q4-2027Q1.md)、[测试发布标准](../14-quality-operations-release-plan.md)。

**直接交给 Coding Agent 的完整指令：**[18 · 一次性执行提示词](../18-autonomous-agent-task-prompt.md)。只改任务编号即可按施工单执行；实际代码、测试与提交必须由有对应工具权限的 Agent 完成。

## 一条命令开工（适合初次接手）

在仓库根目录，先看 [统一无询问执行手册](../17-no-questions-execution-handbook.md)，再使用 [任务脚本](../../../scripts/yenseq-task.sh)：

```bash
bash scripts/yenseq-task.sh show YS-EX-001
bash scripts/yenseq-task.sh start YS-EX-001
bash scripts/yenseq-task.sh check YS-EX-001
bash scripts/yenseq-task.sh record YS-EX-001
```

`show` 显示卡片，`start` 安全建立任务分支，`check` 运行此类任务的基础现有测试，`record` 建未完成状态的证据模板。**这不等于完成业务验收**；仍需按任务卡第 0 节写负例/实现/真库或客户证据。脚本没有运行生产部署命令。不存在第三方授权或客户时按手册自动标 `BLOCKED_EXTERNAL`，不编造结果。

## 如何领取并完成

1. 优先领取无前置阻断的 P0，安全 Issue #1 对应 YS-EX-001/002，不重复建漏洞工单。
2. 先核对当前源码和既有测试/业务 Contract；已有功能优先补测试、修缺口，不重写。
3. 在 GitHub Issue 记录任务 ID、负责人、范围、估算、前置依赖，XL 必须拆可独立验收的子票。
4. 必须明确业务不变量、修改入口、负例/并发/故障、兼容、升级回滚和用户任务。
5. 附当前 commit、运行环境、SQL/HTTP 测试证据、独立验收后才能标 DONE。

## R0：认证和账户安全

| 任务卡 | 任务名称 | 优先级 | 依赖 | 建议负责人 | 状态 |
| --- | --- | --- | --- | --- | --- |
| [YS-EX-001](YS-EX-001.md) | 为公开注册已存在 OIDC 本地无密码账号添加冒用 RED 用例 | P0 | 无 | BE 安全 | REVIEW（[RED/GREEN 证据](../task-evidence/YS-EX-001-002.md)） |
| [YS-EX-002](YS-EX-002.md) | 修复公开注册不能改已有账号/签发令牌；修订旧单测 | P0 | 001 | BE 安全 | REVIEW（[修复与未验收项](../task-evidence/YS-EX-001-002.md)） |
| [YS-EX-003](YS-EX-003.md) | Session/Refresh/Logout/停用账号威胁模型与 ADR | P0 | 无 | BE 安全 | READY（[ADR 待四方评审](../decisions/ADR-YS-03-session-lifecycle.md)，未实施） |
| [YS-EX-004](YS-EX-004.md) | 分阶段实现可撤销 refresh 轮换和真实登出 | P0 | 003 | BE+Web | PLANNED |
| [YS-EX-005](YS-EX-005.md) | 查 URL Token/浏览器长期存储/数据域越权，实施最小修复 | P0 | 003 | 安全+Web | PLANNED |
| [YS-EX-006](YS-EX-006.md) | 现有账号/发布影响面审计及安全补丁 Release Candidate | P0 | 002/004/005 | 运维+安全 | PLANNED |

## R1：可信经营和发布门禁

| 任务卡 | 任务名称 | 优先级 | 依赖 | 建议负责人 | 状态 |
| --- | --- | --- | --- | --- | --- |
| [YS-EX-007](YS-EX-007.md) | 制定 SKU×仓库库存余额/流水/来源唯一不变量与固定 fixture | P0 | 无 | BE 领域 | REVIEW（[SQLite 证据](../task-evidence/YS-EX-007.md)，并发/PG 未验） |
| [YS-EX-008](YS-EX-008.md) | 采购单 create/approve/post 及异常重试验证 | P0 | 007 | BE+QA | REVIEW / PARTIAL |
| [YS-EX-009](YS-EX-009.md) | 销售单并发超卖/重复扣库存检查并修复 | P0 | 007 | BE+QA | IN_PROGRESS / PG FAIL |
| [YS-EX-010](YS-EX-010.md) | 结算部分收款/超额/并发/幂等和审计补洞 | P0 | 007 | BE 账务 | PLANNED |
| [YS-EX-011](YS-EX-011.md) | 建全 API 写操作幂等矩阵并覆盖新供应链路径 | P0 | 008/009/010 | BE+QA | PLANNED |
| [YS-EX-012](YS-EX-012.md) | 单据→workflow.Start 失败注入与事务/补偿 ADR | P0 | 007 | BE 工作流 | PLANNED |
| [YS-EX-013](YS-EX-013.md) | 审批并发、发运、调拨、部分签收可靠恢复 | P0 | 012 | BE 工作流 | PLANNED |
| [YS-EX-014](YS-EX-014.md) | 两组织/门店/仓库角色权限和 AI SQL/附件/导出负例 | P0 | 005 | BE+QA | PLANNED |
| [YS-EX-015](YS-EX-015.md) | SQLite 与 PostgreSQL 真库兼容、迁移和数据不变量矩阵 | P0 | 008-014 | BE+运维 | PLANNED |
| [YS-EX-016](YS-EX-016.md) | 备份→全新实例恢复→升级回滚+正式制品门 | P0 | 015 | 运维+QA | PLANNED |

## R2：开通、录单和日常体验

| 任务卡 | 任务名称 | 优先级 | 依赖 | 建议负责人 | 状态 |
| --- | --- | --- | --- | --- | --- |
| [YS-EX-017](YS-EX-017.md) | 商品名称/SKU/条码/规格/单位/价格身份规则与迁移 ADR | P1 | 007 | 产品+BE | PLANNED |
| [YS-EX-018](YS-EX-018.md) | 商品/客户/供应商导入预检、重复处理与失败行修复 | P1 | 017 | BE+Web | PLANNED |
| [YS-EX-019](YS-EX-019.md) | 期初库存和往来初始化凭证、审核和更正路径 | P1 | 017/007 | BE+QA | PLANNED |
| [YS-EX-020](YS-EX-020.md) | 新企业四步开通/演示数据隔离/第一张有效单据向导 | P1 | 018/019 | Web+产品 | PLANNED |
| [YS-EX-021](YS-EX-021.md) | 统一表格/扫码/对话业务草稿、预览及提交合同 | P1 | 011 | BE+Web | PLANNED |
| [YS-EX-022](YS-EX-022.md) | 对话草稿持久恢复、超时与恢复状态 | P1 | 021 | BE+Web | PLANNED |
| [YS-EX-023](YS-EX-023.md) | 多行表格高效输入、中文 IME 焦点与扫码失败回退 | P1 | 021 | Web+移动 | PLANNED |
| [YS-EX-024](YS-EX-024.md) | 库存余额→流水→来源→差异调整页面 | P1 | 007/009 | BE+Web | PLANNED |
| [YS-EX-025](YS-EX-025.md) | 逾期应收/待审核/缺货的可行动老板工作台 | P1 | 010/014 | Web+BE | PLANNED |
| [YS-EX-026](YS-EX-026.md) | 角色化导航及真实用户 8～12 人任务实验 | P1 | 020-025 | 产品+UX+QA | PLANNED |

## R3：试点运营和商业化

| 任务卡 | 任务名称 | 优先级 | 依赖 | 建议负责人 | 状态 |
| --- | --- | --- | --- | --- | --- |
| [YS-EX-027](YS-EX-027.md) | 标准安装、迁移、升级、恢复、工单与故障诊断手册 | P1 | 016/020 | 运维+产品 | PLANNED |
| [YS-EX-028](YS-EX-028.md) | 目标客户 8～12 次访谈与 ICP 决策报告 | P1 | 可并行 W0 | 产品 | PLANNED |
| [YS-EX-029](YS-EX-029.md) | 首家客户真实数据导入与试点一周观察 | P1 | 016/020/028 | 产品+实施 | PLANNED |
| [YS-EX-030](YS-EX-030.md) | 第二/三家试点，核对完整周期和服务成本 | P1 | 029 | 实施+QA | PLANNED |
| [YS-EX-031](YS-EX-031.md) | 客户帮助中心/版本说明/客户反馈路径与支持分级 | P1 | 027 | 产品+运营 | PLANNED |
| [YS-EX-032](YS-EX-032.md) | 正式试用/部署/支持与报价包装实验 | P1 | 028-030 | 产品+商务 | PLANNED |
| [YS-EX-033](YS-EX-033.md) | 品牌与正式渠道名称核查、官网真实功能声明/截图 | P1 | 028 | 品牌+法务 | PLANNED |
| [YS-EX-034](YS-EX-034.md) | 受控扩量 Go/No-Go：安全/数据/恢复/体验/商务四方签字 | P0 | 027-033 | 产品+技术+运维 | PLANNED |

## R4/R5：条件性扩展

| 任务卡 | 任务名称 | 优先级 | 依赖 | 建议负责人 | 状态 |
| --- | --- | --- | --- | --- | --- |
| [YS-EX-035](YS-EX-035.md) | 多门店库存归属/在途/部分签收正式合同与 QA | P2 | R1 通过+真实轻连锁客户 | 两门店/总部全链路及异常账实对账 | PLANNED |
| [YS-EX-036](YS-EX-036.md) | 小程序生产资格与真机发布 | P2 | AppID/合法域名/客户需求/安全门 | 真机双平台、微信审核、正式登录及权限/附件 | PLANNED |
| [YS-EX-037](YS-EX-037.md) | 支持与套餐正式定价及商业协议 | P2 | R3 真实试点+服务成本 | 实际愿付费/合同及合规证据 | PLANNED |
| [YS-EX-038](YS-EX-038.md) | 多数据库/多实例/托管 SaaS 可行性评估 | P2 | 数据/规模/采购需求 | 独立 ADR，不能用多门店替代租户隔离证明 | PLANNED |
| [YS-EX-039](YS-EX-039.md) | 1.0 GA 准入评审 | P2 | G0-G5 全部达标 | 版本、质量、客户和法律批准完整 | PLANNED |

## 建议首批优先处理

- 直接领 [YS-EX-001](YS-EX-001.md) → [YS-EX-002](YS-EX-002.md)：匿名注册旧账户风险的 RED 测试和最小修复，复用 [Issue #1](https://github.com/iwen-conf/cloudpsi/issues/1)。
- 同时可做 [YS-EX-003](YS-EX-003.md) 会话安全 ADR、[YS-EX-007](YS-EX-007.md) 库存可重算测试夹具、[YS-EX-028](YS-EX-028.md) 真实用户研究，但不要同时合并多个 P0 业务重构。
- 随后启动 [YS-EX-004](YS-EX-004.md)、[YS-EX-008](YS-EX-008.md)、[YS-EX-009](YS-EX-009.md)、[YS-EX-012](YS-EX-012.md)，每张拆为可审 PR。

## 每个 Issue/PR 应附的验收字段

| 字段 | 要记录的内容 |
| --- | --- |
| 任务与负责人 | ID、Owner、Reviewer、优先级、依赖状态 |
| 代码身份 | base SHA、PR、merge SHA、版本、目标环境 |
| 业务与数据 | 用户场景、状态机、SKU/仓、角色、初始/预期余额 |
| 测试证据 | 正向、失败、权限、并发、HTTP 超时、崩溃恢复的 Expected/Actual |
| 兼容交付 | 数据迁移、配置、附件/密钥、升级/回滚与真实验证 |
| 产品验收 | 用户任务样本、可用性及客户授权、实际观察值 |
| 裁决 | PASS/FAIL/BLOCKED/NOT_RUN、独立签字、何时解除发布阻断 |

本目录仅针对营序项目。正式支持范围按具体部署版本和运行证据，不按文档完成度认定。
