# CloudPSI 0.5.0 开发者中心提审清单

本清单用于把当前本地已准备好的包、截图和说明材料，转成开发者中心里的实际提交流程。

## 当前可用材料

- 版本号：`0.5.0`
- 包文件：`cloudpsi.lpk`
- 包 SHA-256：`847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`
- 截图目录：`docs/release-prep/generated/`
- 中文更新说明：`docs/release-prep/changelog.zh.md`
- 英文更新说明：`docs/release-prep/changelog.en.md`
- 审核备注模板：`docs/release-prep/reviewer-note-v0.5.0.md`

## 提交前核对

1. 核对本地配置
   - `package.yml` 版本号为 `0.5.0`
   - `package.yml` 中的应用名、简介和包名与开发者中心现有条目一致
   - `lzc-manifest.yml` 中的子域名仍为 `cloudpsi`

2. 核对包文件
   - 当前待上传包为 `cloudpsi.lpk`
   - SHA-256 为 `847a93c250e2567d0e64c993fc4a802a1cf7b5810dd525efa67df978cea517d5`

3. 核对截图
   - `00-login.png` 到 `11-audit.png` 共 12 张
   - 当前截图时间为 `2026-03-25 09:07 +0800`

4. 核对验证记录
   - `cd ui && npm run build` 通过
   - `cd ui && npm test` 通过
   - `cd ui && npm run test:e2e` 通过，`41 passed`
   - `cd ui && npm run capture:screenshots` 通过

## 开发者中心填写建议

### 版本信息

- 版本号：`0.5.0`
- 更新说明：
  使用 `docs/release-prep/changelog.zh.md`
- 英文更新说明：
  使用 `docs/release-prep/changelog.en.md`

### 审核备注

优先使用：

- `docs/release-prep/reviewer-note-v0.5.0.md` 中的“开发者中心可直接粘贴版本说明”

如果开发者中心备注框较短，可改用：

- `docs/release-prep/reviewer-note-v0.5.0.md` 中的“简版审核备注”

### 截图建议顺序

1. `00-login.png`
2. `01-dashboard.png`
3. `03-purchase.png`
4. `04-sales.png`
5. `08-settlement.png`
6. `09-masterdata.png`
7. `10-team.png`
8. `11-audit.png`

如果截图数量有限，优先保留上面 8 张。

## 开发者中心操作顺序

1. 登录开发者中心
2. 打开应用 `cloud.lazycat.app.cloudpsi`
3. 进入版本更新或提审入口
4. 上传 `cloudpsi.lpk`
5. 录入 `0.5.0` 版本号
6. 粘贴中英文更新说明
7. 上传当前截图集
8. 粘贴审核备注
9. 核对应用简介、图标、版本说明和截图展示
10. 提交审核

## 提交后建议留存

- 开发者中心提交时间
- 提交后的审核单号或 review id
- 页面状态截图
- 如果页面回显包 hash 或版本信息，一并截图保存

## 如需进一步执行

如果下一步要继续推进到实际提交流程，可直接按下面顺序操作：

1. 使用本清单核对材料
2. 打开开发者中心应用页
3. 上传当前 `cloudpsi.lpk`
4. 粘贴 `reviewer-note-v0.5.0.md` 中的审核备注
5. 截图留证并把结果补到 `submission-log.md`
