## What

- add attachment refs for settlement receipt and payment transactions
- show attachment refs in settlement page transaction history
- include attachment count in settlement audit summary and automated coverage

## Why

- settlement records previously lacked voucher evidence and reduced audit credibility
- attachment refs provide a low-cost closed loop without introducing a new file storage subsystem

## Testing done

- `cd backend && go test ./internal/usecase/shared ./internal/interfaces/rest/controllers ./internal/usecase/settlement`
- `cd ui && npm test -- src/workspace/hooks/useSettlementWorkspace.test.tsx src/workspace/pages.test.tsx src/workspace/helpers.test.ts`
- `cd ui && npm run test:e2e -- -g "create sales outbound and register receipt|register payable payment for supplier ledger"`
- `make verify`
