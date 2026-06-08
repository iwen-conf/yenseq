# CloudPSI Miniapp

CloudPSI 门店小程序端初始化工程，当前基线来自飞书项目空间中的《CloudPSI 小程序规划：基于后端 API 的端口方案》。

## 技术基线

- 原生微信小程序。
- TDesign Miniprogram `1.15.1`。
- 暗色模式开启，主题入口为 `miniprogram/theme.json`，页面样式跟随 TDesign token。
- 全局使用 Skyline + glass-easel，保留低版本自动 WebView fallback。
- 主包保留登录、首页、扫描和公共组件；待办、库存、订货进入分包。
- 服务层统一从 `/api/v1` 后端接口读取数据，写操作自动补 `Idempotency-Key`。
- 小程序会持久化当前身份，并在已登录请求里附带 `X-CloudPSI-Role`，由后端校验后生效。

## 本地启动

```bash
cd miniapp
npm install
npm run verify
```

然后构建小程序 npm：

```bash
/Applications/wechatwebdevtools.app/Contents/MacOS/cli build-npm --project "$(pwd)" --compile-type miniprogram
```

也可以用微信开发者工具打开 `miniapp/`，执行“工具 -> 构建 npm”。本地联调默认 API 为 `http://127.0.0.1:8115/api/v1`，可在登录页临时修改并保存。

Skyline 调试需要在微信开发者工具中开启 Skyline 渲染调试。当前未使用 Worklet 动画，不需要开启 Worklet 编译。

## 当前页面

- `pages/auth/login`：账号登录、预留微信登录桥接入口。
- `pages/auth/role-select`：多身份账号登录后选择身份，首页可再次切换。
- `pages/home`：角色化工作台、待办数、未读通知、库存预警。
- `packages/workflow`：我的待办与审批动作。
- `packages/inventory`：库存查询与扫码回填。
- `packages/order`：订货请求列表、详情、多商品草稿、草稿续填、扫码添加商品。
- `pages/scan`：统一扫码入口，可跳转库存查询或带码进入订货草稿。

## 后续缺口

- 后端新增 `POST /api/v1/auth/wechat/login` 后，补真实 `wx.login` 绑定流。
- 微信开发者工具构建 npm 后，提交 `miniprogram_npm` 产物或在发布流程中显式构建。
- 收货、报损、盘点、资产、AI 快录进入 M2/M3 分包。
- 移动端附件上传和微信订阅消息仍需后端适配后接入。
