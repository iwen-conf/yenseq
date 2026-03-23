## What

- add self-describing metadata to failed import repair csv files
- detect repair imports in the master data workspace and show repair round context
- make backend csv import compatible with repair metadata rows and BOM

## Why

- users could re-upload a repair file, but the system had no durable way to tell it was a repair pass
- explicit repair context makes the import result panel easier to understand and safer to iterate on

## Testing done

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `cd ui && npm test -- src/workspace/helpers.test.ts src/workspace/hooks/useMasterDataWorkspace.test.tsx src/workspace/pages.test.tsx`
- `cd ui && npm run test:e2e -- -g "product import uploads csv and refreshes master data list"`
- `make verify`
