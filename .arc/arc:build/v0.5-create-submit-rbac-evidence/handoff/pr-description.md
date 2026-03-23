## What

- add end-to-end evidence for create, submit, and cancel permission separation
- verify that the UI removes unavailable actions and the backend returns 403 for direct API calls
- raise Playwright coverage for the admin console permission matrix

## Why

- permission separation is much easier to trust and demonstrate when each capability has a live end-to-end proof
- these scenarios directly support review, demo, and release confidence

## Testing done

- `cd ui && npm run test:e2e -- -g "admin console can disable admin document cancellation end to end|admin console can disable warehouse clerk document creation end to end|admin console can disable seller document submit end to end"`
- `make verify`
