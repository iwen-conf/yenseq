# Change Summary

## Impact

- 失败模板下载产物新增修复元信息行。
- 主数据导入结果新增修复轮次、来源文件和上一轮失败数。
- 主数据页新增修复导入助手提示，帮助用户判断当前是否在处理失败模板。

## Regression Surface

- CSV 解析增加了对 BOM 和注释元信息行的兼容。
- `latestImportReport` 前端结构扩展为包含 mode、repairRound、sourceFileName。
- 主数据导入按钮回调新增导入来源参数。

## Remaining Follow-up

- 若后续要支持“只导入某几列修复字段”，可在失败模板里增加字段映射提示。
- 若要支持 `.xlsx` 修复模板，也可沿用相同元信息思路扩展。
