## What

- add local settlement voucher storage governance with orphan cleanup and size limits
- run one cleanup pass on startup and another before each upload
- reject new uploads when the local voucher directory exceeds its configured capacity

## Why

- local voucher upload was functional but could grow without bounds over time
- basic lifecycle governance is needed before treating the local storage path as production-ready

## Testing done

- `cd backend && go test ./internal/interfaces/rest/controllers`
- `make verify`
