# Change Summary

## Impact

- 上传目录治理从“仅能写入”提升到“可长期运行”。
- 结算附件上传前会自动清理超过宽限期的孤儿文件。
- 上传目录超过阈值后会拒绝新增文件，避免磁盘无限增长。

## Regression Surface

- `wire.go` 新增上传容量和宽限期配置。
- `settlement_attachment.go` 新增引用扫描、清理和容量检查逻辑。

## Remaining Follow-up

- 当前仍是单机本地磁盘方案，没有跨实例共享和对象存储。
- 若后续部署为多实例，应抽象出统一文件存储层。
