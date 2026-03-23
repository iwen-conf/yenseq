# Change Summary

- `SendMessage` 现在会感知当前角色，采购 / 销售聊天草稿会在无改价权限时即时改成商品默认价。
- chat 录单成功后不再额外刷新无权限的审计列表，避免成功后顶部出现 `FORBIDDEN`。
- 新增 conversation 单测和两条 chat price Playwright 证据，覆盖买手和销售两条路径。
