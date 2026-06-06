# CloudPSI Nexus 激活

CloudPSI 后端已接入 BanyanHub/Nexus Go SDK，管理控制台提供项目激活入口。

## 后端配置

核心环境变量：

- `NEXUS_ENABLED`：是否启用激活入口，默认关闭；建议生产设为 `true`。
- `NEXUS_SERVER_URL`：Nexus Guard 服务地址，默认 `https://guard.iluwen.cn`。
- `NEXUS_PROJECT_SLUG`：项目标识，默认 `cloudpsi`。
- `NEXUS_COMPONENT_SLUG`：组件标识，默认 `backend`。
- `NEXUS_LICENSE_KEY`：预置许可证。为空时可在管理控制台用 CDK 激活码兑换。
- `NEXUS_PUBLIC_KEY_PEM`：Nexus Ed25519 公钥 PEM。兑换 CDK 不需要，但许可证校验需要。
- `NEXUS_PINNED_SPKI_HASHES`：生产 HTTPS SPKI pin，多个值用逗号分隔。
- `NEXUS_ALLOW_SYSTEM_TRUST`：允许系统 CA 信任。开发环境可用，生产建议配合 SPKI pin 使用。

## 管理入口

登录后进入 `权限与参数`，使用 `Nexus 项目激活` 面板：

1. 输入激活码、组织名称、可选邮箱。
2. 点击 `激活`，后端调用 Nexus SDK 兑换 license key 并保存到 `system_settings`。
3. 如果配置了 `NEXUS_PUBLIC_KEY_PEM`，后端会立即用 SDK 校验许可证并更新状态。
4. 后续可点击 `复检` 主动刷新许可证状态。

## API

- `GET /api/v1/admin-console/activation`：读取当前激活状态。
- `POST /api/v1/admin-console/activation`：兑换 CDK 激活码。
- `POST /api/v1/admin-console/activation/check`：重新校验当前 license。

激活和复检写操作仅 `owner` / `admin` 可执行。
