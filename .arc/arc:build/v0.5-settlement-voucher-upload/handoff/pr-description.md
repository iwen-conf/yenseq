## What

- add real settlement voucher upload and protected file access
- wire uploaded voucher refs into receipt and payment submission
- update settlement ui and tests to use actual pdf uploads

## Why

- settlement attachments previously only supported text refs and external links
- internal uploaded vouchers improve audit credibility and keep access under application control

## Testing done

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/helpers.test.ts src/workspace/hooks/useSettlementWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "create sales outbound and register receipt|register payable payment for supplier ledger"`
- `make verify`
