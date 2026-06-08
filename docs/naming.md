# 项目命名与标识 - cloudpsi

本文件用于冻结一些“会渗透到代码与部署配置”的标识，避免后续改名牵一发而动全身。

## 1. 名称

- 产品中文名：**懒猫进销存**
- 产品英文名：**CloudPSI**
- 项目代号（codename）：**cloudpsi**

## 2. 懒猫云标识

- 应用包名（package）：`cloud.lazycat.app.cloudpsi`
- 子域名（subdomain）：`cloudpsi`

## 3. 运行时标识

- 后端默认监听端口：`8115`
- Web 路由映射（懒猫云）：
  - `/` → 静态前端
  - `/api/` → 后端（反向代理到 `:8115`）

## 4. 代码目录

目录结构对齐 `cloudmaze`：

- `cloudpsi/backend/`：Go 后端
- `cloudpsi/ui/`：React + Zustand + shadcn/ui 前端
- `cloudpsi/dist/`：打包产物（`dist/backend` + `dist/web/`）
