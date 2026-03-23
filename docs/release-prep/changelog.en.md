# CloudPSI 0.4.0 Changelog

- Added Lazycat OIDC sign-in while keeping local-account fallback
- Unified purchase inbound, purchase return, sales outbound, sales return, stock count, and stock adjustment into a single document center
- Added receivable / payable ledgers plus receipt / payment registration after approval
- Added Excel export for customer and supplier reconciliation statements
- Added Excel export for dashboard operations reports
- Added Excel export for inventory summary and stock movement logs
- Added Excel detail export for purchase, sales, return, count, and adjustment documents
- Added browser print-preview templates for purchase, sales, returns, counts, and adjustments
- Added product, supplier, and customer import from `.csv` and `.xlsx` files in master data
- Added account activate / deactivate controls in team management, blocking inactive logins
- Added reverse inventory and reverse ledger handling for return documents
- Upgraded inventory pages to show both stock summary and movement history
- Added a dashboard with business trends, alerts, hot products, and recent documents
- Expanded guided chat to support document entry, returns, stock lookup, document lookup, and master-data creation
- Added a member and role panel with minimal RBAC controls
- Added audit logs for create, submit, approve, cancel, and settlement actions
- Added backend tests, frontend unit tests, browser E2E coverage, and a single verification entrypoint
