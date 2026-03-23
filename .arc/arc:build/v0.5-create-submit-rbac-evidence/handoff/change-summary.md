# Change Summary

## Impact

- 权限分离不再只是代码实现，已经有真实端到端证据支撑。
- 录单、提交、作废三条矩阵能力都可直接向 reviewer 演示。

## Regression Surface

- `ui/e2e/smoke.spec.ts` 新增三条权限分离用例。
- 相关按钮断言已改成更稳的角色选择器，避免同名文案误命中。

## Remaining Follow-up

- 当前还没有把不同单据类型的录单 / 提交权限再拆细。
- 若继续推进，可把采购录单、销售录单、库存录单分开建模。
