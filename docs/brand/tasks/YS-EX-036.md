# YS-EX-036 · 微信小程序真实资质、登录、弱网与官方审核

## 0. 条件满足后直接执行，不另问工程细节

根据 [执行手册](../17-no-questions-execution-handbook.md) 先检验本卡前置 Gate；未满足就只完成安全的离线准备，不擅自批准 R4。

1. 先看 `miniapp/project.config.json`，若 appid 仍为 touristappid，直接标“生产发布条件未满足”；不能跳过微信实名主体/合法域名/平台审核。
2. 执行 `cd miniapp && npm ci && npm run verify`；补弱网、扫码、登录/绑定、跨仓权限及签收重复请求的自动测试。
3. 只有获得有效微信 AppID、正式 HTTPS/API 域名和隐私授权配置后，才执行 `npm run verify:release` 与 `npm run build:release:mp-weixin`。
4. 用 iOS 和 Android 的微信真机做一遍登录、扫码/收货、订货、上传、断网重试，并保存平台提审编号与通过结果。

**运行：**
```bash
(cd miniapp && npm run verify)
# 下列仅在拥有授权正式配置后执行：
# (cd miniapp && npm run verify:release && npm run build:release:mp-weixin)
```

**正确的结果：** 常规 verify 真实成功；正式配置/微信审核/真机验证缺一不可，缺授权时仅完成可运行的开发项并保持 BLOCKED_EXTERNAL。

**故障默认规则**：保留原功能和数据，记录失败与未完成的唯一外部条件，不执行生产数据迁移或虚构官方批准；相关材料经独立复验后才可能转 DONE。

**交付 PR/材料**：源码/接口与任务编号、测试数据、实测日志、迁移/回滚、外部审批证据（仅在实际取得时）、任务负责人及签收者。

---

> 阶段：R4，独立发布门 · 优先级：P2 / 条件性任务 · 建议负责人：移动开发+运维+QA · 规模初估：L/XL（受外部平台影响） · 状态：**PLANNED，启动条件未证明达标**
> 前置：R0 安全通过；R1 数据域通过；真实微信 AppID/域名已获授权 · [总台账](../16-execution-task-register.md) · [版本路线](../08-product-roadmap.md) · [客户试点](../15-pilot-and-commercial-plan.md)。

## 立项目的与启动条件

`miniapp/project.config.json` 当前 AppID 为 `touristappid`、`urlCheck=false`；`miniapp/README.md` 已有 release 检查和角色页面范围，因此是**真实渠道准入与设备测试**，不是再造所有小程序页面。

**必须满足启动检查**：
- [ ] 有真实合规微信主体/AppID、HTTPS request/uploadFile 合法域名、隐私及平台类目配置。
- [ ] 已完成与服务器端 auth/wechat、角色 Scope、附件和通知合同的安全评审。
- [ ] 客户确有需要手机端订货/扫码/收货的可观察场景。

## 当前源码/方案入口

- [`miniapp/project.config.json`](../../../miniapp/project.config.json)
- [`miniapp/README.md`](../../../miniapp/README.md)
- [`miniapp/package.json`](../../../miniapp/package.json)
- [`miniapp/src/services`](../../../miniapp/src/services)
- [`backend/internal/usecase/auth/wechat.go`](../../../backend/internal/usecase/auth/wechat.go)

## 具体实施计划（不允许在本轮直接开工）

1. 列正式构建的环境与密钥注入 SOP，不提交真实 AppSecret；区分预览、测试与正式云端配置。
2. 运行 `npm run verify:release` 和 `build:release:mp-weixin`，检查真实 AppID、合法域名、订阅模板、上传限制和版本一致性。
3. 在 iOS/Android 微信真机覆盖登录/绑定、岗位切换、扫码、上传、订货/审批/收货、弱网/断线/恢复。
4. 对每个写请求验证 request id/幂等、角色/仓库隔离、异常提示，不因小程序重试二次产生库存或往来。
5. 保留平台审核提交版本、截图/录屏、驳回及改版记录，只有实际批准的版本才标对客已发布。

## 风险与测试矩阵

- [ ] 真实微信 code2Session 或已有接口适配真实账号，不使用 touristappid 冒充。
- [ ] 拒绝相机/相册、后台切换、断网、弱网/超时、扫码无匹配商品的失败恢复。
- [ ] 本店员工无法读取总部/他店数据，附件下载和通知跳转不越域。
- [ ] 重复点击收货或付款登记，幂等与库存一致性仍保持。

## 交付与退出标准

- [ ] 正式 AppID、HTTPS/域名、隐私/审核材料核验可复查。
- [ ] iOS/Android 真机回归+后端目标 DB 数据断言和实际渠道审核结果 PASS。
- [ ] 客户指南和旧 Web/懒猫部署兼容，无上线后账号混乱。

## 限制与决策

外部平台审核期限不属于研发可保证时间；没有真实主体不得设置为可发布。

**不包含**：强制基础版必须等小程序审核、默认接微信支付或上传生产密钥。任务完成必须附申请方、预算、人力、commit、实际环境、测试和业务签收材料；未达到启动条件时保持 BLOCKED/PLANNED，不视为缺陷。
