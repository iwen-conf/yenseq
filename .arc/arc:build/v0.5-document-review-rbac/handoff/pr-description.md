## What

- enforce dynamic review permissions inside document approval and cancel services
- pass actor role from controllers into document services
- extend service-level permission coverage from user admin and settlement to the document review backbone

## Why

- route-level checks were no longer enough once dynamic RBAC had started moving into services
- approve and cancel are the highest-value document actions to protect first

## Testing done

- `cd backend && go test ./internal/usecase/purchaseinbound ./internal/usecase/useradmin ./internal/usecase/settlement ./internal/interfaces/rest/middlewares ./internal/interfaces/rest/controllers ./internal/interfaces/rest/router/...`
- `make verify`
