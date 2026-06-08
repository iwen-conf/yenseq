# CloudPSI 0.5.0 Changelog

- Fixed the last-line product-name inputs in purchase, sales, stock count, and stock adjustment forms so Chinese IME input no longer drops focus
- Switched document-line and return-draft rendering to stable DOM nodes, keeping continuous Chinese and numeric typing in the active input

- Added Lazycat OIDC sign-in while keeping local-account fallback
- Unified purchase inbound, purchase return, sales outbound, sales return, stock count, and stock adjustment into a single document center
- Added receivable / payable ledgers plus receipt / payment registration after approval
- Added Excel export for customer and supplier reconciliation statements
- Added Excel export for dashboard operations reports
- Added Excel export for inventory summary and stock movement logs
- Added Excel detail export for purchase, sales, return, count, and adjustment documents
- Added browser print-preview templates for purchase, sales, returns, counts, and adjustments
- Added product, supplier, and customer import from `.csv` and `.xlsx` files in master data
- Added downloadable import templates for product, supplier, and customer master data
- Added latest import result details and failed-row export for master data imports
- Added member invite form for creating local accounts with temporary passwords
- Added account activate / deactivate controls in team management, blocking inactive logins
- Added member password reset from team management
- Added audit coverage for member creation, role changes, and account status changes
- Added reverse inventory and reverse ledger handling for return documents
- Upgraded inventory pages to show both stock summary and movement history
- Added a dashboard with business trends, alerts, hot products, and recent documents
- Expanded guided chat to support document entry, returns, stock lookup, document lookup, and master-data creation
- Added a member and role panel with minimal RBAC controls
- Added audit logs for create, submit, approve, cancel, and settlement actions
- Added backend tests, frontend unit tests, browser E2E coverage, and a single verification entrypoint
- Upgraded the backoffice workspace to a React + Tailwind/shadcn admin interface across login, dashboard, documents, settlement, master data, console, team, and audit surfaces
- Unified success and error feedback through global notification prompts for key management actions
- Refreshed the reviewer screenshot set for the current admin visual system, covering `00-login.png` through `11-audit.png`
