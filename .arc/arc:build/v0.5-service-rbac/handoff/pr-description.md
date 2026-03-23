## What

- add shared dynamic permission enforcement for both middleware and service layers
- enforce console-based permissions inside user administration and settlement write services
- keep route guardrails and service checks aligned through one shared helper

## Why

- route-level checks alone still leave internal or test-time service calls outside the permission matrix
- service-level enforcement closes that gap for the most sensitive operations first

## Testing done

- `cd backend && go test ./internal/usecase/useradmin ./internal/usecase/settlement ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `make verify`
