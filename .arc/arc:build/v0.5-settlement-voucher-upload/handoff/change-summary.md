# Change Summary

## Impact

- 后端新增结算凭证上传目录配置和本地文件存储能力。
- 结算页新增上传图片 / PDF、待提交凭证列表和内部凭证打开能力。
- 结算交易附件现在同时支持手填凭证说明和真实上传文件引用。

## Regression Surface

- 新增 `POST /settlements/attachments` 和 `GET /settlements/attachments/:file_name`。
- 前端结算 API 新增上传和打开凭证 helper。
- 结算页 props、hook 状态和 E2E 用例都有扩展。

## Remaining Follow-up

- 当前文件落盘还没有清理策略，也没有对象存储接入。
- 若后续要支持多端共享和备份，应把本地磁盘实现替换成抽象存储层。
