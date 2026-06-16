# CloudPSI Miniapp

CloudPSI 微信小程序端，基于 Taro 4 + React + TypeScript + Zustand。需求依据小程序规划、产品需求、REST API 契约和权限/审批流资料。

## 技术基线

- Taro 4 + React + TypeScript，构建目标为 `weapp` / `mp-weixin`。
- Zustand 负责轻量跨页面会话状态；服务层继续统一处理鉴权、active role、幂等键和后端响应 envelope。
- 后端 API 地址由 `TARO_APP_CLOUDPSI_API_BASE_URL` 在构建时注入，兼容读取 `VITE_CLOUDPSI_API_BASE_URL`；未设置时默认 `/api/v1` 便于本地联调。
- 登录态请求自动携带 `Authorization: Bearer <token>` 和 `X-CloudPSI-Role`。
- 写请求自动添加 `Idempotency-Key`，附件上传复用 `/settlements/attachments`。

## 本地开发

```bash
cd miniapp
npm install
npm run verify
npm run build:weapp
```

兼容脚本：

```bash
npm run dev:mp-weixin
npm run build:mp-weixin
```

`npm run verify` 会执行 TypeScript 检查、Taro 源码结构检查和业务完成度合同检查；`npm run build:weapp` 会在 Taro 构建后自动运行 `npm run verify:dist`，校验实际微信小程序产物的页面、分包、订阅消息、附件上传和 project 配置。

微信开发者工具可打开 `miniapp/` 项目根目录预览构建结果，`project.config.json` 的 `miniprogramRoot` 指向 `dist/build/mp-weixin/`。

正式发布前：

```bash
cp .env.example .env.production
# 修改 .env.production 的 TARO_APP_CLOUDPSI_API_BASE_URL 为微信后台已配置的 HTTPS 合法请求域名
export WECHAT_MINIPROGRAM_APP_ID=wx_your_real_appid
npm run build:release:mp-weixin
```

`npm run verify:release` 会在正式构建前拦截空 AppID、未开启 `urlCheck` 或非 HTTPS API 地址。真实提审前还需要在微信后台配置 request/uploadFile 合法域名，并完成真机预览或上传验证。

## 页面范围

- `pages/auth/login/index`：账号登录、微信登录桥接。
- `pages/auth/role-select/index`：多身份账号切换当前角色。
- `pages/home/index`：角色工作台、待办、通知、快捷入口。
- `pages/scan/index`：统一扫码入口，跳转库存、订货草稿或资产查询。
- `pages/notifications/index`：通知中心、全部已读、微信订阅消息授权，支持订货、库存、供应链、资产流程和运费通知直达。
- `packages/dashboard/store/index`：门店经营看板，展示本店库存概览、今日订货状态、近期报损/盘点汇总、经营预警和最近库存流水。
- `packages/inventory/*`：库存查询、最近流水、库存流水详情、采购入库、库存盘点、库存调整、库存单据列表和详情。
- `packages/order/*`：订货请求列表、详情、多商品草稿和扫码加商品。
- `packages/supply-chain/*`：调货、报损、临采的列表、详情、草稿和留证附件回看。
- `packages/shipment/index/index`：发运分配、物流公司 / 单号 / 备注维护、确认发运、收货留证、实收件数和签收差异说明。
- `packages/workflow/*`：待办列表、审批详情、通过/驳回。
- `packages/asset/list/index`：资产清单，支持按在库、领用中、维修中、已报废筛选和关键字检索。
- `packages/asset/index/index`：资产编码 / 扫码查询，展示分类、门店、负责人、采购成本、维保和事件记录，并可发起领用/维修/报废。
- `packages/asset/request-list/index`：资产领用、维修、报废流程列表，支持按类型和状态筛选并进入流程详情。
- `packages/asset/request-detail/index`：资产领用、维修、报废流程详情，支持附件回看、审批记录、驳回后重新提交、领用归还和维修完成登记。
- `packages/freight/list/index`：运费台账列表，支持按付款状态筛选、新建运费和进入运费详情。
- `packages/freight/form/index`：运费登记与编辑，支持关联业务单、金额、物流信息和附件。
- `packages/freight/detail/index`：运费详情，支持逾期付款通知直达、附件回看、编辑、标记已付款和删除。
- `packages/ai/quick/index`：对接 conversations 的移动端 AI 快录入口。

角色工作台会按当前身份展示订货、库存、供应链、发运、资产清单、资产流程、门店经营看板和 AI 快录等快捷入口；通知区仅在后端返回已配置订阅模板时展示“开启提醒”，点击后再触发微信订阅授权。

## 后端前置

- 正式发布微信小程序前，将 `TARO_APP_CLOUDPSI_API_BASE_URL` 固定为微信后台已配置的 HTTPS 合法请求域名。
- 微信一键登录依赖 `POST /api/v1/auth/wechat/login` 和后端小程序凭据；官方账号登录后可调用 `/auth/wechat/bind` 绑定当前微信。
- 订阅消息依赖 `/notifications/subscribe-options` 和微信模板配置。
- 附件上传复用 `/settlements/attachments`，发布前需确认微信 uploadFile 合法域名。
