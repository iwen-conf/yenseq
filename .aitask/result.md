# ONC-Arch T14 Result

## Summary

- Added a casbin-backed authorization support package under `backend/internal/infrastructure/support/authorization/` with Contract aliases, model/resource mappings, static policy seeding, service, engine wrapper, and parity tests.
- Added neutral authorization contract/context types in `backend/internal/domain/auth` so `shared` can delegate without importing infrastructure.
- Routed REST authorization context through the existing authenticated middleware chain while keeping `ScopeMiddleware` intact for row-level data scoping.
- Updated `shared.EnsureAdminConsolePermission` to delegate to the authorization Contract when present, with legacy admin_console behavior as fallback.
- Wired authorization service creation and `SeedDefaultPolicies` at application startup.
- Added `github.com/casbin/casbin/v2` to `go.mod`/`go.sum`.

## Bridge Approach

Chose approach (b): `admin_console` remains the source of truth for effective permissions. Static casbin policies are seeded for policy shape and fixed role grants, but role x `admin_console` settings drive every existing capability allow/deny decision. This preserves current behavior when settings are changed at runtime.

## Parity / Migration Notes

- `TestCheckMatchesAdminConsolePermissionMatrix` covers every current permission mapping across roles `owner/admin/buyer/seller/warehouse_clerk/auditor/unknown/empty`, multiple route-style allowed-role sets, resource/action lookup, direct capability lookup, default settings, disabled settings, and newly enabled settings.
- `TestRequireConsolePermissionDelegatesToAuthorizationContext` proves the existing route guard path reaches the Contract via request context.
- Existing `ScopeMiddleware` remains in the authenticated chain after `AuthorizationContext`; data scoping is unchanged.
- Asset category/asset/asset_claim/asset_repair/asset_scrap currently have fixed role-only checks without admin_console settings. Static policies document those current fixed grants, but no new dynamic admin_console capability was invented, to avoid changing effective behavior.

## Verification

From `backend/`:

```text
$ go build ./...
(no output)

$ go vet ./...
(no output)

$ go test ./...
?   	cloudpsi-backend/cmd/server	[no test files]
ok  	cloudpsi-backend/configs	(cached)
?   	cloudpsi-backend/internal/bootstrap	[no test files]
?   	cloudpsi-backend/internal/constants	[no test files]
?   	cloudpsi-backend/internal/domain/aiquery	[no test files]
?   	cloudpsi-backend/internal/domain/auth	[no test files]
?   	cloudpsi-backend/internal/domain/entities	[no test files]
?   	cloudpsi-backend/internal/domain/events	[no test files]
?   	cloudpsi-backend/internal/domain/filters	[no test files]
?   	cloudpsi-backend/internal/domain/repositories	[no test files]
?   	cloudpsi-backend/internal/domain/services	[no test files]
?   	cloudpsi-backend/internal/domain/workflow	[no test files]
?   	cloudpsi-backend/internal/infrastructure/gateways/llm	[no test files]
?   	cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres	[no test files]
ok  	cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres/repository	(cached)
ok  	cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite	(cached)
?   	cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository	[no test files]
ok  	cloudpsi-backend/internal/infrastructure/support/authorization	(cached)
?   	cloudpsi-backend/internal/infrastructure/support/authorization/casbin	[no test files]
?   	cloudpsi-backend/internal/infrastructure/support/logger	[no test files]
?   	cloudpsi-backend/internal/infrastructure/support/logger/zap	[no test files]
?   	cloudpsi-backend/internal/infrastructure/support/scopes	[no test files]
ok  	cloudpsi-backend/internal/interface/restful/controllers	(cached)
?   	cloudpsi-backend/internal/interface/restful/dto/responses	[no test files]
?   	cloudpsi-backend/internal/interface/restful/livesync	[no test files]
ok  	cloudpsi-backend/internal/interface/restful/middlewares	(cached)
?   	cloudpsi-backend/internal/interface/restful/router	[no test files]
?   	cloudpsi-backend/internal/interface/restful/router/routes	[no test files]
?   	cloudpsi-backend/internal/testsupport/sqlitetest	[no test files]
ok  	cloudpsi-backend/internal/usecase/adhocpurchase	(cached)
?   	cloudpsi-backend/internal/usecase/aiquery	[no test files]
ok  	cloudpsi-backend/internal/usecase/asset	(cached)
?   	cloudpsi-backend/internal/usecase/auditlog	[no test files]
ok  	cloudpsi-backend/internal/usecase/auth	(cached)
ok  	cloudpsi-backend/internal/usecase/conversation	(cached)
?   	cloudpsi-backend/internal/usecase/freightnotification	[no test files]
ok  	cloudpsi-backend/internal/usecase/orderrequest	(cached)
ok  	cloudpsi-backend/internal/usecase/purchaseinbound	(cached)
ok  	cloudpsi-backend/internal/usecase/purchasereturn	(cached)
ok  	cloudpsi-backend/internal/usecase/salesoutbound	(cached)
ok  	cloudpsi-backend/internal/usecase/salesreturn	(cached)
ok  	cloudpsi-backend/internal/usecase/settlement	(cached)
ok  	cloudpsi-backend/internal/usecase/shared	(cached)
ok  	cloudpsi-backend/internal/usecase/shipment	(cached)
?   	cloudpsi-backend/internal/usecase/stockadjust	[no test files]
?   	cloudpsi-backend/internal/usecase/stockcount	[no test files]
ok  	cloudpsi-backend/internal/usecase/stockdamage	(cached)
ok  	cloudpsi-backend/internal/usecase/storetransfer	(cached)
?   	cloudpsi-backend/internal/usecase/supplychaintest	[no test files]
ok  	cloudpsi-backend/internal/usecase/useradmin	(cached)
ok  	cloudpsi-backend/internal/usecase/workflow	(cached)
ok  	cloudpsi-backend/internal/wire	(cached)
```

Additional checks:

```text
$ rg -n 'gorm\.io/gorm|\*gorm\.DB' backend/internal/usecase backend/internal/infrastructure/gateways/persistence/postgres -g '*.go'
(no output)

$ git diff --cached --check 3c5f36d
(no output)
```

## Open Questions

- Bridge approach is (b), as described above.
- No current admin_console setting maps 1:1 to asset category/asset claim/repair/scrap fixed role checks; static policies record the current fixed grants, but effective behavior for those paths is intentionally unchanged.

## Unified Diff

```diff
diff --git a/backend/go.mod b/backend/go.mod
index aef712c..968101c 100644
--- a/backend/go.mod
+++ b/backend/go.mod
@@ -3,6 +3,7 @@ module cloudpsi-backend
 go 1.25.2
 
 require (
+	github.com/casbin/casbin/v2 v2.135.0
 	github.com/coreos/go-oidc/v3 v3.17.0
 	github.com/gin-gonic/gin v1.11.0
 	github.com/glebarez/sqlite v1.11.0
@@ -20,8 +21,10 @@ require (
 )
 
 require (
+	github.com/bmatcuk/doublestar/v4 v4.6.1 // indirect
 	github.com/bytedance/sonic v1.14.0 // indirect
 	github.com/bytedance/sonic/loader v0.3.0 // indirect
+	github.com/casbin/govaluate v1.3.0 // indirect
 	github.com/cloudwego/base64x v0.1.6 // indirect
 	github.com/dustin/go-humanize v1.0.1 // indirect
 	github.com/fsnotify/fsnotify v1.9.0 // indirect
diff --git a/backend/go.sum b/backend/go.sum
index 677cfd0..0af98bb 100644
--- a/backend/go.sum
+++ b/backend/go.sum
@@ -1,7 +1,13 @@
+github.com/bmatcuk/doublestar/v4 v4.6.1 h1:FH9SifrbvJhnlQpztAx++wlkk70QBf0iBWDwNy7PA4I=
+github.com/bmatcuk/doublestar/v4 v4.6.1/go.mod h1:xBQ8jztBU6kakFMg+8WGxn0c6z1fTSPVIjEY1Wr7jzc=
 github.com/bytedance/sonic v1.14.0 h1:/OfKt8HFw0kh2rj8N0F6C/qPGRESq0BbaNZgcNXXzQQ=
 github.com/bytedance/sonic v1.14.0/go.mod h1:WoEbx8WTcFJfzCe0hbmyTGrfjt8PzNEBdxlNUO24NhA=
 github.com/bytedance/sonic/loader v0.3.0 h1:dskwH8edlzNMctoruo8FPTJDF3vLtDT0sXZwvZJyqeA=
 github.com/bytedance/sonic/loader v0.3.0/go.mod h1:N8A3vUdtUebEY2/VQC0MyhYeKUFosQU6FxH2JmUe6VI=
+github.com/casbin/casbin/v2 v2.135.0 h1:6BLkMQiGotYyS5yYeWgW19vxqugUlvHFkFiLnLR/bxk=
+github.com/casbin/casbin/v2 v2.135.0/go.mod h1:FmcfntdXLTcYXv/hxgNntcRPqAbwOG9xsism0yXT+18=
+github.com/casbin/govaluate v1.3.0 h1:VA0eSY0M2lA86dYd5kPPuNZMUD9QkWnOCnavGrw9myc=
+github.com/casbin/govaluate v1.3.0/go.mod h1:G/UnbIjZk/0uMNaLwZZmFQrR72tYRZWQkO70si/iR7A=
 github.com/cloudwego/base64x v0.1.6 h1:t11wG9AECkCDk5fMSoxmufanudBtJ+/HemLstXDLI2M=
 github.com/cloudwego/base64x v0.1.6/go.mod h1:OFcloc187FXDaYHvrNIjxSe8ncn0OOM8gEHfghB2IPU=
 github.com/coreos/go-oidc/v3 v3.17.0 h1:hWBGaQfbi0iVviX4ibC7bk8OKT5qNr4klBaCHVNvehc=
@@ -46,6 +52,8 @@ github.com/golang-jwt/jwt/v5 v5.3.0 h1:pv4AsKCKKZuqlgs5sUmn4x8UlGa0kEVt/puTpKx9v
 github.com/golang-jwt/jwt/v5 v5.3.0/go.mod h1:fxCRLWMO43lRc8nhHWY6LGqRcf+1gQWArsqaEUEa5bE=
 github.com/golang/glog v1.2.4 h1:CNNw5U8lSiiBk7druxtSHHTsRWcxKoac6kZKm2peBBc=
 github.com/golang/glog v1.2.4/go.mod h1:6AhwSGph0fcJtXVM/PEHPqZlFeoLxhs7/t5UDAwmO+w=
+github.com/golang/mock v1.4.4 h1:l75CXGRSwbaYNpl/Z2X1XIIAMSCquvXgpVZDhwEIJsc=
+github.com/golang/mock v1.4.4/go.mod h1:l3mdAwkq5BuhzHwde/uurv3sEJeZMXNpwsxVWU71h+4=
 github.com/golang/protobuf v1.5.4 h1:i7eJL8qZTpSEXOPTxNKhASYpMn+8e5Q6AdndVa1dWek=
 github.com/golang/protobuf v1.5.4/go.mod h1:lnTiLA8Wa4RWRcIUkrtSVa5nRhsEGBg48fD6rSs7xps=
 github.com/google/go-cmp v0.7.0 h1:wk8382ETsv4JYUZwIsn6YpYiWiBsYLSJiTsyBybVuN8=
@@ -154,6 +162,7 @@ go.yaml.in/yaml/v3 v3.0.4 h1:tfq32ie2Jv2UxXFdLJdh3jXuOzWiL1fo0bu/FbuKpbc=
 go.yaml.in/yaml/v3 v3.0.4/go.mod h1:DhzuOOF2ATzADvBadXxruRBLzYTpT36CKvDb3+aBEFg=
 golang.org/x/arch v0.20.0 h1:dx1zTU0MAE98U+TQ8BLl7XsJbgze2WnNKF/8tGp/Q6c=
 golang.org/x/arch v0.20.0/go.mod h1:bdwinDaKcfZUGpH09BB7ZmOfhalA8lQdzl62l8gGWsk=
+golang.org/x/crypto v0.0.0-20190308221718-c2843e01d9a2/go.mod h1:djNgcEr1/C05ACkg1iLfiJU5Ep61QUkGW8qpdssI0+w=
 golang.org/x/crypto v0.48.0 h1:/VRzVqiRSggnhY7gNRxPauEQ5Drw9haKdM0jqfcCFts=
 golang.org/x/crypto v0.48.0/go.mod h1:r0kV5h3qnFPlQnBSrULhlsRfryS2pmewsg+XfMgkVos=
 golang.org/x/exp v0.0.0-20250819193227-8b4c13bb791b h1:DXr+pvt3nC887026GRP39Ej11UATqWDmWuS99x26cD0=
@@ -162,17 +171,22 @@ golang.org/x/image v0.25.0 h1:Y6uW6rH1y5y/LK1J8BPWZtr6yZ7hrsy6hFrXjgsc2fQ=
 golang.org/x/image v0.25.0/go.mod h1:tCAmOEGthTtkalusGp1g3xa2gke8J6c2N565dTyl9Rs=
 golang.org/x/mod v0.32.0 h1:9F4d3PHLljb6x//jOyokMv3eX+YDeepZSEo3mFJy93c=
 golang.org/x/mod v0.32.0/go.mod h1:SgipZ/3h2Ci89DlEtEXWUk/HteuRin+HHhN+WbNhguU=
+golang.org/x/net v0.0.0-20190311183353-d8887717615a/go.mod h1:t9HGtf8HONx5eT2rtn7q6eTqICYqUVnKs3thJo3Qplg=
 golang.org/x/net v0.50.0 h1:ucWh9eiCGyDR3vtzso0WMQinm2Dnt8cFMuQa9K33J60=
 golang.org/x/net v0.50.0/go.mod h1:UgoSli3F/pBgdJBHCTc+tp3gmrU4XswgGRgtnwWTfyM=
 golang.org/x/oauth2 v0.36.0 h1:peZ/1z27fi9hUOFCAZaHyrpWG5lwe0RJEEEeH0ThlIs=
 golang.org/x/oauth2 v0.36.0/go.mod h1:YDBUJMTkDnJS+A4BP4eZBjCqtokkg1hODuPjwiGPO7Q=
+golang.org/x/sync v0.0.0-20190423024810-112230192c58/go.mod h1:RxMgew5VJxzue5/jJTE5uejpjVlOe/izrB70Jof72aM=
 golang.org/x/sync v0.19.0 h1:vV+1eWNmZ5geRlYjzm2adRgW2/mcpevXNg50YZtPCE4=
 golang.org/x/sync v0.19.0/go.mod h1:9KTHXmSnoGruLpwFjVSX0lNNA75CykiMECbovNTZqGI=
+golang.org/x/sys v0.0.0-20190215142949-d0b11bdaac8a/go.mod h1:STP8DvDyc/dI5b8T5hshtkjS+E42TnysNCUPdjciGhY=
 golang.org/x/sys v0.6.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
 golang.org/x/sys v0.41.0 h1:Ivj+2Cp/ylzLiEU89QhWblYnOE9zerudt9Ftecq2C6k=
 golang.org/x/sys v0.41.0/go.mod h1:OgkHotnGiDImocRcuBABYBEXf8A9a87e/uXjp9XT3ks=
+golang.org/x/text v0.3.0/go.mod h1:NqM8EUOU14njkJ3fqMW+pc6Ldnwhi/IjpwHt7yyuwOQ=
 golang.org/x/text v0.34.0 h1:oL/Qq0Kdaqxa1KbNeMKwQq0reLCCaFtqu2eNuSeNHbk=
 golang.org/x/text v0.34.0/go.mod h1:homfLqTYRFyVYemLBFl5GgL/DWEiH5wcsQ5gSh1yziA=
+golang.org/x/tools v0.0.0-20190425150028-36563e24a262/go.mod h1:RgjU9mgBXZiqYHBnxXauZ1Gv1EHHAz9KjViQ78xBX0Q=
 golang.org/x/tools v0.41.0 h1:a9b8iMweWG+S0OBnlU36rzLp20z1Rp10w+IY2czHTQc=
 golang.org/x/tools v0.41.0/go.mod h1:XSY6eDqxVNiYgezAVqqCeihT4j1U2CCsqvH3WhQpnlg=
 google.golang.org/genproto/googleapis/rpc v0.0.0-20250313205543-e70fdf4c4cb4 h1:iK2jbkWL86DXjEx0qiHcRE9dE4/Ahua5k6V8OWFb//c=
diff --git a/backend/internal/domain/auth/authorization.go b/backend/internal/domain/auth/authorization.go
new file mode 100644
index 0000000..34d7de1
--- /dev/null
+++ b/backend/internal/domain/auth/authorization.go
@@ -0,0 +1,73 @@
+package auth
+
+import "context"
+
+const (
+	AuthorizationReasonAllowed      = "ALLOWED"
+	AuthorizationReasonRoleRequired = "ROLE_REQUIRED"
+	AuthorizationReasonForbidden    = "FORBIDDEN"
+)
+
+type CheckRequest struct {
+	Subject      string
+	Role         string
+	Resource     string
+	Action       string
+	Capability   string
+	AllowedRoles []string
+}
+
+type CheckResponse struct {
+	Allowed bool
+	Reason  string
+}
+
+type PolicyRule struct {
+	Subject  string
+	Role     string
+	Resource string
+	Action   string
+	Effect   string
+}
+
+type Checker interface {
+	Check(ctx context.Context, req *CheckRequest) (*CheckResponse, error)
+	BatchCheck(ctx context.Context, reqs []*CheckRequest) ([]*CheckResponse, error)
+	CheckPublicAccess(ctx context.Context, resource, action string) (*CheckResponse, error)
+}
+
+type PolicyManager interface {
+	SeedPolicies(ctx context.Context, rules []*PolicyRule) error
+	AddPolicy(ctx context.Context, rule *PolicyRule) error
+	RemovePolicy(ctx context.Context, rule *PolicyRule) error
+}
+
+type PolicyQuerier interface {
+	ListPolicies(ctx context.Context) ([]*PolicyRule, error)
+}
+
+type Contract interface {
+	Checker
+	PolicyManager
+	PolicyQuerier
+}
+
+type authorizationContextKey struct{}
+
+func WithAuthorization(ctx context.Context, contract Contract) context.Context {
+	if ctx == nil {
+		ctx = context.Background()
+	}
+	if contract == nil {
+		return ctx
+	}
+	return context.WithValue(ctx, authorizationContextKey{}, contract)
+}
+
+func AuthorizationFromContext(ctx context.Context) Contract {
+	if ctx == nil {
+		return nil
+	}
+	contract, _ := ctx.Value(authorizationContextKey{}).(Contract)
+	return contract
+}
diff --git a/backend/internal/infrastructure/support/authorization/casbin/engine.go b/backend/internal/infrastructure/support/authorization/casbin/engine.go
new file mode 100644
index 0000000..0480125
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/casbin/engine.go
@@ -0,0 +1,91 @@
+package casbin
+
+import (
+	"strings"
+	"sync"
+
+	casbinlib "github.com/casbin/casbin/v2"
+	"github.com/casbin/casbin/v2/model"
+)
+
+const modelText = `
+[request_definition]
+r = sub, obj, act
+
+[policy_definition]
+p = sub, obj, act, eft
+
+[policy_effect]
+e = some(where (p.eft == allow))
+
+[matchers]
+m = r.sub == p.sub && r.obj == p.obj && r.act == p.act
+`
+
+type Engine struct {
+	mu       sync.RWMutex
+	enforcer *casbinlib.Enforcer
+}
+
+func NewEngine() (*Engine, error) {
+	model, err := model.NewModelFromString(modelText)
+	if err != nil {
+		return nil, err
+	}
+	enforcer, err := casbinlib.NewEnforcer(model)
+	if err != nil {
+		return nil, err
+	}
+	return &Engine{enforcer: enforcer}, nil
+}
+
+func (e *Engine) AddPolicy(role, resource, action, effect string) error {
+	if e == nil || e.enforcer == nil {
+		return nil
+	}
+	e.mu.Lock()
+	defer e.mu.Unlock()
+
+	effect = strings.TrimSpace(effect)
+	if effect == "" {
+		effect = "allow"
+	}
+	_, err := e.enforcer.AddPolicy(strings.TrimSpace(role), strings.TrimSpace(resource), strings.TrimSpace(action), effect)
+	return err
+}
+
+func (e *Engine) RemovePolicy(role, resource, action, effect string) error {
+	if e == nil || e.enforcer == nil {
+		return nil
+	}
+	e.mu.Lock()
+	defer e.mu.Unlock()
+
+	effect = strings.TrimSpace(effect)
+	if effect == "" {
+		effect = "allow"
+	}
+	_, err := e.enforcer.RemovePolicy(strings.TrimSpace(role), strings.TrimSpace(resource), strings.TrimSpace(action), effect)
+	return err
+}
+
+func (e *Engine) Enforce(role, resource, action string) (bool, error) {
+	if e == nil || e.enforcer == nil {
+		return false, nil
+	}
+	e.mu.RLock()
+	defer e.mu.RUnlock()
+
+	return e.enforcer.Enforce(strings.TrimSpace(role), strings.TrimSpace(resource), strings.TrimSpace(action))
+}
+
+func (e *Engine) Policies() [][]string {
+	if e == nil || e.enforcer == nil {
+		return nil
+	}
+	e.mu.RLock()
+	defer e.mu.RUnlock()
+
+	policies, _ := e.enforcer.GetPolicy()
+	return policies
+}
diff --git a/backend/internal/infrastructure/support/authorization/contract.go b/backend/internal/infrastructure/support/authorization/contract.go
new file mode 100644
index 0000000..02c9a6e
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/contract.go
@@ -0,0 +1,11 @@
+package authorization
+
+import authdomain "cloudpsi-backend/internal/domain/auth"
+
+type CheckRequest = authdomain.CheckRequest
+type CheckResponse = authdomain.CheckResponse
+type Checker = authdomain.Checker
+type PolicyManager = authdomain.PolicyManager
+type PolicyQuerier = authdomain.PolicyQuerier
+type Contract = authdomain.Contract
+type PolicyRule = authdomain.PolicyRule
diff --git a/backend/internal/infrastructure/support/authorization/engine.go b/backend/internal/infrastructure/support/authorization/engine.go
new file mode 100644
index 0000000..e366c18
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/engine.go
@@ -0,0 +1,8 @@
+package authorization
+
+type Engine interface {
+	AddPolicy(role, resource, action, effect string) error
+	RemovePolicy(role, resource, action, effect string) error
+	Enforce(role, resource, action string) (bool, error)
+	Policies() [][]string
+}
diff --git a/backend/internal/infrastructure/support/authorization/models.go b/backend/internal/infrastructure/support/authorization/models.go
new file mode 100644
index 0000000..6493857
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/models.go
@@ -0,0 +1,118 @@
+package authorization
+
+import (
+	"strings"
+
+	"cloudpsi-backend/internal/usecase/shared"
+)
+
+const (
+	ResourceDocuments          = "documents"
+	ResourcePurchaseDocuments  = "purchase_documents"
+	ResourceSalesDocuments     = "sales_documents"
+	ResourceInventoryDocuments = "inventory_documents"
+	ResourcePurchaseInbound    = "purchase_inbound"
+	ResourcePurchaseReturn     = "purchase_return"
+	ResourceSalesOutbound      = "sales_outbound"
+	ResourceSalesReturn        = "sales_return"
+	ResourceStockCount         = "stock_count"
+	ResourceStockAdjust        = "stock_adjust"
+	ResourcePurchasePrice      = "purchase_price"
+	ResourceSalesPrice         = "sales_price"
+	ResourceMasterData         = "master_data"
+	ResourceReports            = "reports"
+	ResourceSettlement         = "settlement"
+	ResourceAudit              = "audit"
+	ResourceUsers              = "users"
+	ResourceAssetCategory      = "asset_category"
+	ResourceAsset              = "asset"
+	ResourceAssetClaim         = "asset_claim"
+	ResourceAssetRepair        = "asset_repair"
+	ResourceAssetScrap         = "asset_scrap"
+
+	ActionCreate   = "create"
+	ActionSubmit   = "submit"
+	ActionReview   = "review"
+	ActionCancel   = "cancel"
+	ActionEdit     = "edit"
+	ActionManage   = "manage"
+	ActionExport   = "export"
+	ActionView     = "view"
+	ActionResubmit = "resubmit"
+	ActionReturn   = "return"
+	ActionComplete = "complete"
+)
+
+type PermissionMapping struct {
+	Capability string
+	Resource   string
+	Action     string
+}
+
+func PermissionMappings() []PermissionMapping {
+	return []PermissionMapping{
+		{Capability: shared.PermissionReviewDocuments, Resource: ResourceDocuments, Action: ActionReview},
+		{Capability: shared.PermissionCreateDocuments, Resource: ResourceDocuments, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitDocuments, Resource: ResourceDocuments, Action: ActionSubmit},
+		{Capability: shared.PermissionCreatePurchaseDocuments, Resource: ResourcePurchaseDocuments, Action: ActionCreate},
+		{Capability: shared.PermissionCreateSalesDocuments, Resource: ResourceSalesDocuments, Action: ActionCreate},
+		{Capability: shared.PermissionCreateInventoryDocuments, Resource: ResourceInventoryDocuments, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitPurchaseDocuments, Resource: ResourcePurchaseDocuments, Action: ActionSubmit},
+		{Capability: shared.PermissionSubmitSalesDocuments, Resource: ResourceSalesDocuments, Action: ActionSubmit},
+		{Capability: shared.PermissionSubmitInventoryDocuments, Resource: ResourceInventoryDocuments, Action: ActionSubmit},
+		{Capability: shared.PermissionCreatePurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionSubmit},
+		{Capability: shared.PermissionCreatePurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionSubmit},
+		{Capability: shared.PermissionCreateSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionSubmit},
+		{Capability: shared.PermissionCreateSalesReturn, Resource: ResourceSalesReturn, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitSalesReturn, Resource: ResourceSalesReturn, Action: ActionSubmit},
+		{Capability: shared.PermissionCreateStockCount, Resource: ResourceStockCount, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitStockCount, Resource: ResourceStockCount, Action: ActionSubmit},
+		{Capability: shared.PermissionCreateStockAdjust, Resource: ResourceStockAdjust, Action: ActionCreate},
+		{Capability: shared.PermissionSubmitStockAdjust, Resource: ResourceStockAdjust, Action: ActionSubmit},
+		{Capability: shared.PermissionEditPurchasePrice, Resource: ResourcePurchasePrice, Action: ActionEdit},
+		{Capability: shared.PermissionEditSalesPrice, Resource: ResourceSalesPrice, Action: ActionEdit},
+		{Capability: shared.PermissionReviewPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionReview},
+		{Capability: shared.PermissionCancelPurchaseInbound, Resource: ResourcePurchaseInbound, Action: ActionCancel},
+		{Capability: shared.PermissionReviewPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionReview},
+		{Capability: shared.PermissionCancelPurchaseReturn, Resource: ResourcePurchaseReturn, Action: ActionCancel},
+		{Capability: shared.PermissionReviewSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionReview},
+		{Capability: shared.PermissionCancelSalesOutbound, Resource: ResourceSalesOutbound, Action: ActionCancel},
+		{Capability: shared.PermissionReviewSalesReturn, Resource: ResourceSalesReturn, Action: ActionReview},
+		{Capability: shared.PermissionCancelSalesReturn, Resource: ResourceSalesReturn, Action: ActionCancel},
+		{Capability: shared.PermissionReviewStockCount, Resource: ResourceStockCount, Action: ActionReview},
+		{Capability: shared.PermissionCancelStockCount, Resource: ResourceStockCount, Action: ActionCancel},
+		{Capability: shared.PermissionReviewStockAdjust, Resource: ResourceStockAdjust, Action: ActionReview},
+		{Capability: shared.PermissionCancelStockAdjust, Resource: ResourceStockAdjust, Action: ActionCancel},
+		{Capability: shared.PermissionManageMasterData, Resource: ResourceMasterData, Action: ActionManage},
+		{Capability: shared.PermissionExportReports, Resource: ResourceReports, Action: ActionExport},
+		{Capability: shared.PermissionCancelDocuments, Resource: ResourceDocuments, Action: ActionCancel},
+		{Capability: shared.PermissionViewSettlement, Resource: ResourceSettlement, Action: ActionView},
+		{Capability: shared.PermissionManageSettlement, Resource: ResourceSettlement, Action: ActionManage},
+		{Capability: shared.PermissionViewAudit, Resource: ResourceAudit, Action: ActionView},
+		{Capability: shared.PermissionManageUsers, Resource: ResourceUsers, Action: ActionManage},
+	}
+}
+
+func ResourceActionForCapability(capability string) (string, string, bool) {
+	capability = strings.TrimSpace(capability)
+	for _, mapping := range PermissionMappings() {
+		if mapping.Capability == capability {
+			return mapping.Resource, mapping.Action, true
+		}
+	}
+	return "", "", false
+}
+
+func CapabilityFor(resource, action string) (string, bool) {
+	resource = strings.TrimSpace(resource)
+	action = strings.TrimSpace(action)
+	for _, mapping := range PermissionMappings() {
+		if mapping.Resource == resource && mapping.Action == action {
+			return mapping.Capability, true
+		}
+	}
+	return "", false
+}
diff --git a/backend/internal/infrastructure/support/authorization/service.go b/backend/internal/infrastructure/support/authorization/service.go
new file mode 100644
index 0000000..b8478f2
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/service.go
@@ -0,0 +1,181 @@
+package authorization
+
+import (
+	"context"
+	"strings"
+
+	authdomain "cloudpsi-backend/internal/domain/auth"
+	"cloudpsi-backend/internal/domain/repositories"
+	casbinengine "cloudpsi-backend/internal/infrastructure/support/authorization/casbin"
+	"cloudpsi-backend/internal/usecase/shared"
+)
+
+type Service struct {
+	q      repositories.Querier
+	engine Engine
+}
+
+func NewService(q repositories.Querier) (authdomain.Contract, error) {
+	engine, err := casbinengine.NewEngine()
+	if err != nil {
+		return nil, err
+	}
+	return NewServiceWithEngine(q, engine), nil
+}
+
+func NewServiceWithEngine(q repositories.Querier, engine Engine) authdomain.Contract {
+	return &Service{q: q, engine: engine}
+}
+
+func SeedDefaultPolicies(ctx context.Context, contract authdomain.Contract) error {
+	if contract == nil {
+		return nil
+	}
+	return contract.SeedPolicies(ctx, DefaultStaticPolicyRules())
+}
+
+func (s *Service) Check(ctx context.Context, req *authdomain.CheckRequest) (*authdomain.CheckResponse, error) {
+	if req == nil {
+		return denied(authdomain.AuthorizationReasonForbidden), nil
+	}
+
+	role := strings.TrimSpace(req.Role)
+	if role == "" {
+		return denied(authdomain.AuthorizationReasonRoleRequired), nil
+	}
+	if !roleAllowed(role, req.AllowedRoles) {
+		return denied(authdomain.AuthorizationReasonForbidden), nil
+	}
+
+	capability := strings.TrimSpace(req.Capability)
+	resource := strings.TrimSpace(req.Resource)
+	action := strings.TrimSpace(req.Action)
+	if capability == "" {
+		if mapped, ok := CapabilityFor(resource, action); ok {
+			capability = mapped
+		}
+	}
+	if resource == "" || action == "" {
+		if mappedResource, mappedAction, ok := ResourceActionForCapability(capability); ok {
+			resource = mappedResource
+			action = mappedAction
+		}
+	}
+
+	if capability != "" {
+		q := repositories.QuerierFromContext(ctx, s.q)
+		settings, err := shared.LoadAdminConsoleSettings(ctx, q)
+		if err != nil {
+			return nil, err
+		}
+		if !shared.HasAdminConsolePermission(settings, role, capability) {
+			return denied(authdomain.AuthorizationReasonForbidden), nil
+		}
+		return allowed(), nil
+	}
+
+	if resource != "" && action != "" && s.engine != nil {
+		ok, err := s.engine.Enforce(role, resource, action)
+		if err != nil {
+			return nil, err
+		}
+		if ok {
+			return allowed(), nil
+		}
+	}
+	return denied(authdomain.AuthorizationReasonForbidden), nil
+}
+
+func (s *Service) BatchCheck(ctx context.Context, reqs []*authdomain.CheckRequest) ([]*authdomain.CheckResponse, error) {
+	responses := make([]*authdomain.CheckResponse, 0, len(reqs))
+	for _, req := range reqs {
+		resp, err := s.Check(ctx, req)
+		if err != nil {
+			return nil, err
+		}
+		responses = append(responses, resp)
+	}
+	return responses, nil
+}
+
+func (s *Service) CheckPublicAccess(context.Context, string, string) (*authdomain.CheckResponse, error) {
+	return denied(authdomain.AuthorizationReasonForbidden), nil
+}
+
+func (s *Service) SeedPolicies(ctx context.Context, rules []*authdomain.PolicyRule) error {
+	for _, rule := range rules {
+		if err := s.AddPolicy(ctx, rule); err != nil {
+			return err
+		}
+	}
+	return nil
+}
+
+func (s *Service) AddPolicy(_ context.Context, rule *authdomain.PolicyRule) error {
+	if rule == nil || s.engine == nil {
+		return nil
+	}
+	role := firstNonEmpty(rule.Role, rule.Subject)
+	return s.engine.AddPolicy(role, rule.Resource, rule.Action, rule.Effect)
+}
+
+func (s *Service) RemovePolicy(_ context.Context, rule *authdomain.PolicyRule) error {
+	if rule == nil || s.engine == nil {
+		return nil
+	}
+	role := firstNonEmpty(rule.Role, rule.Subject)
+	return s.engine.RemovePolicy(role, rule.Resource, rule.Action, rule.Effect)
+}
+
+func (s *Service) ListPolicies(context.Context) ([]*authdomain.PolicyRule, error) {
+	if s == nil || s.engine == nil {
+		return nil, nil
+	}
+	raw := s.engine.Policies()
+	rules := make([]*authdomain.PolicyRule, 0, len(raw))
+	for _, item := range raw {
+		if len(item) < 4 {
+			continue
+		}
+		rules = append(rules, &authdomain.PolicyRule{
+			Subject:  item[0],
+			Role:     item[0],
+			Resource: item[1],
+			Action:   item[2],
+			Effect:   item[3],
+		})
+	}
+	return rules, nil
+}
+
+func allowed() *authdomain.CheckResponse {
+	return &authdomain.CheckResponse{Allowed: true, Reason: authdomain.AuthorizationReasonAllowed}
+}
+
+func denied(reason string) *authdomain.CheckResponse {
+	if strings.TrimSpace(reason) == "" {
+		reason = authdomain.AuthorizationReasonForbidden
+	}
+	return &authdomain.CheckResponse{Allowed: false, Reason: reason}
+}
+
+func roleAllowed(role string, allowedRoles []string) bool {
+	if len(allowedRoles) == 0 {
+		return true
+	}
+	for _, item := range allowedRoles {
+		if strings.TrimSpace(item) == role {
+			return true
+		}
+	}
+	return false
+}
+
+func firstNonEmpty(items ...string) string {
+	for _, item := range items {
+		if v := strings.TrimSpace(item); v != "" {
+			return v
+		}
+	}
+	return ""
+}
diff --git a/backend/internal/infrastructure/support/authorization/service_test.go b/backend/internal/infrastructure/support/authorization/service_test.go
new file mode 100644
index 0000000..9ebfb57
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/service_test.go
@@ -0,0 +1,171 @@
+package authorization
+
+import (
+	"context"
+	"strings"
+	"testing"
+	"time"
+
+	authdomain "cloudpsi-backend/internal/domain/auth"
+	"cloudpsi-backend/internal/testsupport/sqlitetest"
+	"cloudpsi-backend/internal/usecase/shared"
+)
+
+func TestCheckMatchesAdminConsolePermissionMatrix(t *testing.T) {
+	ctx := context.Background()
+	db := sqlitetest.Open(t, "file:"+t.Name()+"?mode=memory&cache=shared")
+	q := db.Querier()
+	authz, err := NewService(q)
+	if err != nil {
+		t.Fatalf("new authz: %v", err)
+	}
+	if err := SeedDefaultPolicies(ctx, authz); err != nil {
+		t.Fatalf("seed policies: %v", err)
+	}
+
+	roles := []string{"owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor", "unknown", ""}
+	allowedRoleSets := [][]string{
+		nil,
+		{"owner", "admin"},
+		{"owner", "admin", "buyer", "warehouse_clerk"},
+		{"owner", "admin", "auditor"},
+	}
+	settingsVariants := []struct {
+		name   string
+		mutate func(*shared.AdminConsoleSettings)
+	}{
+		{name: "defaults"},
+		{name: "admin_manage_users_disabled", mutate: func(settings *shared.AdminConsoleSettings) {
+			settings.Permissions.Admin.ManageUsers = false
+		}},
+		{name: "auditor_manage_users_enabled_and_buyer_review_enabled", mutate: func(settings *shared.AdminConsoleSettings) {
+			settings.Permissions.Auditor.ManageUsers = true
+			settings.Permissions.Buyer.ReviewPurchaseInbound = true
+			settings.Permissions.Seller.ExportReports = true
+		}},
+		{name: "owner_document_actions_disabled", mutate: func(settings *shared.AdminConsoleSettings) {
+			settings.Permissions.Owner.ReviewDocuments = false
+			settings.Permissions.Owner.CreatePurchaseInbound = false
+			settings.Permissions.Owner.ManageSettlement = false
+		}},
+	}
+
+	for _, variant := range settingsVariants {
+		settings := shared.DefaultAdminConsoleSettings()
+		if variant.mutate != nil {
+			variant.mutate(&settings)
+		}
+		settings.UpdatedAt = time.Now().UTC()
+		settings.UpdatedBy = variant.name
+		if err := shared.SaveAdminConsoleSettings(ctx, q, settings); err != nil {
+			t.Fatalf("save settings %s: %v", variant.name, err)
+		}
+
+		for _, role := range roles {
+			for _, mapping := range PermissionMappings() {
+				for _, allowedRoles := range allowedRoleSets {
+					expectedAllowed, expectedReason := legacyAdminConsoleDecision(&settings, role, mapping.Capability, allowedRoles)
+
+					resp, err := authz.Check(ctx, &authdomain.CheckRequest{
+						Role:         role,
+						Capability:   mapping.Capability,
+						AllowedRoles: allowedRoles,
+					})
+					if err != nil {
+						t.Fatalf("%s capability check role=%q capability=%s allowed=%v: %v", variant.name, role, mapping.Capability, allowedRoles, err)
+					}
+					assertDecision(t, variant.name, "capability", role, mapping.Capability, allowedRoles, expectedAllowed, expectedReason, resp)
+
+					resp, err = authz.Check(ctx, &authdomain.CheckRequest{
+						Role:         role,
+						Resource:     mapping.Resource,
+						Action:       mapping.Action,
+						AllowedRoles: allowedRoles,
+					})
+					if err != nil {
+						t.Fatalf("%s resource check role=%q %s/%s allowed=%v: %v", variant.name, role, mapping.Resource, mapping.Action, allowedRoles, err)
+					}
+					assertDecision(t, variant.name, "resource", role, mapping.Capability, allowedRoles, expectedAllowed, expectedReason, resp)
+				}
+			}
+		}
+	}
+}
+
+func TestSeedDefaultPoliciesIncludesStaticRules(t *testing.T) {
+	ctx := context.Background()
+	authz, err := NewService(nil)
+	if err != nil {
+		t.Fatalf("new authz: %v", err)
+	}
+	if err := SeedDefaultPolicies(ctx, authz); err != nil {
+		t.Fatalf("seed policies: %v", err)
+	}
+
+	policies, err := authz.ListPolicies(ctx)
+	if err != nil {
+		t.Fatalf("list policies: %v", err)
+	}
+	if len(policies) == 0 {
+		t.Fatal("expected seeded policies")
+	}
+	if !hasPolicy(policies, "owner", ResourcePurchaseInbound, ActionReview) {
+		t.Fatalf("expected owner purchase inbound review policy")
+	}
+	if !hasPolicy(policies, "store_clerk", ResourceAssetClaim, ActionCreate) {
+		t.Fatalf("expected asset claim static role policy")
+	}
+
+	resp, err := authz.Check(ctx, &authdomain.CheckRequest{Role: "store_clerk", Resource: ResourceAssetClaim, Action: ActionCreate})
+	if err != nil {
+		t.Fatalf("check asset static policy: %v", err)
+	}
+	if resp == nil || !resp.Allowed {
+		t.Fatalf("expected asset static policy allow, got %#v", resp)
+	}
+}
+
+func legacyAdminConsoleDecision(settings *shared.AdminConsoleSettings, role, capability string, allowedRoles []string) (bool, string) {
+	role = strings.TrimSpace(role)
+	if role == "" {
+		return false, authdomain.AuthorizationReasonRoleRequired
+	}
+	if len(allowedRoles) > 0 {
+		matched := false
+		for _, item := range allowedRoles {
+			if strings.TrimSpace(item) == role {
+				matched = true
+				break
+			}
+		}
+		if !matched {
+			return false, authdomain.AuthorizationReasonForbidden
+		}
+	}
+	if !shared.HasAdminConsolePermission(settings, role, capability) {
+		return false, authdomain.AuthorizationReasonForbidden
+	}
+	return true, authdomain.AuthorizationReasonAllowed
+}
+
+func assertDecision(t *testing.T, variant, mode, role, capability string, allowedRoles []string, expectedAllowed bool, expectedReason string, resp *authdomain.CheckResponse) {
+	t.Helper()
+	if resp == nil {
+		t.Fatalf("%s %s role=%q capability=%s allowed=%v: nil response", variant, mode, role, capability, allowedRoles)
+	}
+	if resp.Allowed != expectedAllowed || resp.Reason != expectedReason {
+		t.Fatalf("%s %s role=%q capability=%s allowed=%v: expected allowed=%v reason=%s, got allowed=%v reason=%s", variant, mode, role, capability, allowedRoles, expectedAllowed, expectedReason, resp.Allowed, resp.Reason)
+	}
+}
+
+func hasPolicy(policies []*authdomain.PolicyRule, role, resource, action string) bool {
+	for _, policy := range policies {
+		if policy == nil {
+			continue
+		}
+		if policy.Role == role && policy.Resource == resource && policy.Action == action && policy.Effect == "allow" {
+			return true
+		}
+	}
+	return false
+}
diff --git a/backend/internal/infrastructure/support/authorization/static_policies.go b/backend/internal/infrastructure/support/authorization/static_policies.go
new file mode 100644
index 0000000..2dae2d3
--- /dev/null
+++ b/backend/internal/infrastructure/support/authorization/static_policies.go
@@ -0,0 +1,59 @@
+package authorization
+
+import (
+	authdomain "cloudpsi-backend/internal/domain/auth"
+	"cloudpsi-backend/internal/usecase/shared"
+)
+
+func StaticPolicyRules() []*authdomain.PolicyRule {
+	defaults := shared.DefaultAdminConsoleSettings()
+	roles := []string{"owner", "admin", "buyer", "seller", "warehouse_clerk", "auditor"}
+	mappings := PermissionMappings()
+	rules := make([]*authdomain.PolicyRule, 0, len(roles)*len(mappings))
+	for _, role := range roles {
+		for _, mapping := range mappings {
+			if !shared.HasAdminConsolePermission(&defaults, role, mapping.Capability) {
+				continue
+			}
+			rules = append(rules, &authdomain.PolicyRule{
+				Subject:  role,
+				Role:     role,
+				Resource: mapping.Resource,
+				Action:   mapping.Action,
+				Effect:   "allow",
+			})
+		}
+	}
+	return rules
+}
+
+func AssetStaticPolicyRules() []*authdomain.PolicyRule {
+	return []*authdomain.PolicyRule{
+		{Subject: "owner", Role: "owner", Resource: ResourceAssetCategory, Action: ActionManage, Effect: "allow"},
+		{Subject: "admin", Role: "admin", Resource: ResourceAssetCategory, Action: ActionManage, Effect: "allow"},
+		{Subject: "supply_chain_lead", Role: "supply_chain_lead", Resource: ResourceAssetCategory, Action: ActionManage, Effect: "allow"},
+		{Subject: "owner", Role: "owner", Resource: ResourceAsset, Action: ActionManage, Effect: "allow"},
+		{Subject: "admin", Role: "admin", Resource: ResourceAsset, Action: ActionManage, Effect: "allow"},
+		{Subject: "supply_chain_lead", Role: "supply_chain_lead", Resource: ResourceAsset, Action: ActionManage, Effect: "allow"},
+		{Subject: "owner", Role: "owner", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: "allow"},
+		{Subject: "admin", Role: "admin", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: "allow"},
+		{Subject: "supply_chain_lead", Role: "supply_chain_lead", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: "allow"},
+		{Subject: "store_manager", Role: "store_manager", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: "allow"},
+		{Subject: "store_clerk", Role: "store_clerk", Resource: ResourceAssetClaim, Action: ActionCreate, Effect: "allow"},
+		{Subject: "owner", Role: "owner", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: "allow"},
+		{Subject: "admin", Role: "admin", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: "allow"},
+		{Subject: "supply_chain_lead", Role: "supply_chain_lead", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: "allow"},
+		{Subject: "store_manager", Role: "store_manager", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: "allow"},
+		{Subject: "store_clerk", Role: "store_clerk", Resource: ResourceAssetRepair, Action: ActionCreate, Effect: "allow"},
+		{Subject: "owner", Role: "owner", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: "allow"},
+		{Subject: "admin", Role: "admin", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: "allow"},
+		{Subject: "supply_chain_lead", Role: "supply_chain_lead", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: "allow"},
+		{Subject: "store_manager", Role: "store_manager", Resource: ResourceAssetScrap, Action: ActionCreate, Effect: "allow"},
+	}
+}
+
+func DefaultStaticPolicyRules() []*authdomain.PolicyRule {
+	rules := StaticPolicyRules()
+	rules = append(rules, AssetStaticPolicyRules()...)
+	return rules
+}
diff --git a/backend/internal/interface/restful/middlewares/authorization.go b/backend/internal/interface/restful/middlewares/authorization.go
new file mode 100644
index 0000000..7c87067
--- /dev/null
+++ b/backend/internal/interface/restful/middlewares/authorization.go
@@ -0,0 +1,15 @@
+package middlewares
+
+import (
+	authdomain "cloudpsi-backend/internal/domain/auth"
+	"github.com/gin-gonic/gin"
+)
+
+func AuthorizationContext(contract authdomain.Contract) gin.HandlerFunc {
+	return func(c *gin.Context) {
+		if contract != nil {
+			c.Request = c.Request.WithContext(authdomain.WithAuthorization(c.Request.Context(), contract))
+		}
+		c.Next()
+	}
+}
diff --git a/backend/internal/interface/restful/middlewares/authorization_test.go b/backend/internal/interface/restful/middlewares/authorization_test.go
new file mode 100644
index 0000000..a9c97f8
--- /dev/null
+++ b/backend/internal/interface/restful/middlewares/authorization_test.go
@@ -0,0 +1,87 @@
+package middlewares
+
+import (
+	"context"
+	"net/http"
+	"net/http/httptest"
+	"testing"
+
+	authdomain "cloudpsi-backend/internal/domain/auth"
+	"cloudpsi-backend/internal/domain/entities"
+	"cloudpsi-backend/internal/usecase/shared"
+	"github.com/gin-gonic/gin"
+)
+
+type stubAuthorizationContract struct {
+	checks int
+	req    *authdomain.CheckRequest
+	resp   *authdomain.CheckResponse
+}
+
+func (s *stubAuthorizationContract) Check(_ context.Context, req *authdomain.CheckRequest) (*authdomain.CheckResponse, error) {
+	s.checks++
+	s.req = req
+	return s.resp, nil
+}
+
+func (s *stubAuthorizationContract) BatchCheck(ctx context.Context, reqs []*authdomain.CheckRequest) ([]*authdomain.CheckResponse, error) {
+	responses := make([]*authdomain.CheckResponse, 0, len(reqs))
+	for _, req := range reqs {
+		resp, err := s.Check(ctx, req)
+		if err != nil {
+			return nil, err
+		}
+		responses = append(responses, resp)
+	}
+	return responses, nil
+}
+
+func (s *stubAuthorizationContract) CheckPublicAccess(context.Context, string, string) (*authdomain.CheckResponse, error) {
+	return &authdomain.CheckResponse{Allowed: false, Reason: authdomain.AuthorizationReasonForbidden}, nil
+}
+
+func (s *stubAuthorizationContract) SeedPolicies(context.Context, []*authdomain.PolicyRule) error {
+	return nil
+}
+func (s *stubAuthorizationContract) AddPolicy(context.Context, *authdomain.PolicyRule) error {
+	return nil
+}
+func (s *stubAuthorizationContract) RemovePolicy(context.Context, *authdomain.PolicyRule) error {
+	return nil
+}
+func (s *stubAuthorizationContract) ListPolicies(context.Context) ([]*authdomain.PolicyRule, error) {
+	return nil, nil
+}
+
+func TestRequireConsolePermissionDelegatesToAuthorizationContext(t *testing.T) {
+	t.Parallel()
+
+	gin.SetMode(gin.TestMode)
+	authz := &stubAuthorizationContract{
+		resp: &authdomain.CheckResponse{Allowed: true, Reason: authdomain.AuthorizationReasonAllowed},
+	}
+
+	router := gin.New()
+	router.Use(func(c *gin.Context) {
+		c.Set("user_id", "u_admin")
+		c.Next()
+	})
+	router.Use(LoadCurrentUser(&stubUserRepo{user: &entities.User{ID: "u_admin", Status: "active", Role: "admin"}}))
+	router.Use(AuthorizationContext(authz))
+	router.Use(RequireConsolePermission(nil, shared.PermissionManageUsers, "owner", "admin"))
+	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })
+
+	recorder := httptest.NewRecorder()
+	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
+	router.ServeHTTP(recorder, req)
+
+	if recorder.Code != http.StatusNoContent {
+		t.Fatalf("expected 204, got %d", recorder.Code)
+	}
+	if authz.checks != 1 {
+		t.Fatalf("expected one authorization check, got %d", authz.checks)
+	}
+	if authz.req == nil || authz.req.Role != "admin" || authz.req.Capability != shared.PermissionManageUsers {
+		t.Fatalf("unexpected authorization request: %#v", authz.req)
+	}
+}
diff --git a/backend/internal/interface/restful/router/router_manage.go b/backend/internal/interface/restful/router/router_manage.go
index 992d7e0..10b670c 100644
--- a/backend/internal/interface/restful/router/router_manage.go
+++ b/backend/internal/interface/restful/router/router_manage.go
@@ -18,11 +18,12 @@ type Manager struct {
 	tokenManager  *jwt.TokenManager
 	userRepo      repositories.User
 	scopeResolver authdomain.ScopeResolver
+	authorization authdomain.Contract
 	db            *gorm.DB
 	engine        *gin.Engine
 }
 
-func NewManager(ctrl *controllers.Controllers, tm *jwt.TokenManager, userRepo repositories.User, scopeResolver authdomain.ScopeResolver, db *gorm.DB, engine *gin.Engine) *Manager {
+func NewManager(ctrl *controllers.Controllers, tm *jwt.TokenManager, userRepo repositories.User, scopeResolver authdomain.ScopeResolver, authorization authdomain.Contract, db *gorm.DB, engine *gin.Engine) *Manager {
 	var r *gin.Engine
 	if engine != nil {
 		r = engine
@@ -31,7 +32,7 @@ func NewManager(ctrl *controllers.Controllers, tm *jwt.TokenManager, userRepo re
 		r.RedirectTrailingSlash = false
 		r.Use(gin.Recovery(), gin.Logger())
 	}
-	return &Manager{controllers: ctrl, tokenManager: tm, userRepo: userRepo, scopeResolver: scopeResolver, db: db, engine: r}
+	return &Manager{controllers: ctrl, tokenManager: tm, userRepo: userRepo, scopeResolver: scopeResolver, authorization: authorization, db: db, engine: r}
 }
 
 func (rm *Manager) SetupRoutes() *gin.Engine {
@@ -51,7 +52,7 @@ func (rm *Manager) registerAPI(prefix string) {
 	routes.RegisterAuthRoutes(api.Group("/auth"), rm.controllers)
 
 	authed := api.Group("")
-	authed.Use(middlewares.RequireAuth(), middlewares.LoadCurrentUser(rm.userRepo), middlewares.ScopeMiddleware(rm.scopeResolver))
+	authed.Use(middlewares.RequireAuth(), middlewares.LoadCurrentUser(rm.userRepo), middlewares.AuthorizationContext(rm.authorization), middlewares.ScopeMiddleware(rm.scopeResolver))
 	routes.RegisterAIQueryRoutes(authed, rm.controllers)
 	routes.RegisterLiveSyncRoutes(authed.Group("/sync"), rm.controllers)
 	routes.RegisterConversationRoutes(authed.Group("/conversations"), rm.controllers)
diff --git a/backend/internal/usecase/shared/admin_console.go b/backend/internal/usecase/shared/admin_console.go
index bcd71ab..6497884 100644
--- a/backend/internal/usecase/shared/admin_console.go
+++ b/backend/internal/usecase/shared/admin_console.go
@@ -7,6 +7,7 @@ import (
 	"strings"
 	"time"
 
+	authdomain "cloudpsi-backend/internal/domain/auth"
 	"cloudpsi-backend/internal/domain/entities"
 	"cloudpsi-backend/internal/domain/repositories"
 )
@@ -419,6 +420,25 @@ func HasAdminConsolePermission(settings *AdminConsoleSettings, role, capability
 }
 
 func EnsureAdminConsolePermission(ctx context.Context, q repositories.Querier, role, capability string, allowedRoles ...string) error {
+	if authz := authdomain.AuthorizationFromContext(ctx); authz != nil {
+		resp, err := authz.Check(ctx, &authdomain.CheckRequest{
+			Role:         role,
+			Capability:   capability,
+			AllowedRoles: append([]string(nil), allowedRoles...),
+		})
+		if err != nil {
+			return err
+		}
+		if resp != nil && resp.Allowed {
+			return nil
+		}
+		reason := authdomain.AuthorizationReasonForbidden
+		if resp != nil && strings.TrimSpace(resp.Reason) != "" {
+			reason = resp.Reason
+		}
+		return errors.New(reason)
+	}
+
 	role = strings.TrimSpace(role)
 	if role == "" {
 		return errors.New("ROLE_REQUIRED")
diff --git a/backend/internal/wire/app.go b/backend/internal/wire/app.go
index cf325ca..8f0bfba 100644
--- a/backend/internal/wire/app.go
+++ b/backend/internal/wire/app.go
@@ -9,8 +9,10 @@ import (
 
 	"cloudpsi-backend/configs"
 	"cloudpsi-backend/internal/bootstrap"
+	authdomain "cloudpsi-backend/internal/domain/auth"
 	"cloudpsi-backend/internal/domain/repositories"
 	postgres "cloudpsi-backend/internal/infrastructure/gateways/persistence/postgres"
+	authorization "cloudpsi-backend/internal/infrastructure/support/authorization"
 	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
 	"cloudpsi-backend/internal/interface/restful/livesync"
 	authUC "cloudpsi-backend/internal/usecase/auth"
@@ -26,11 +28,12 @@ type Application struct {
 	Token       *jwt.TokenManager
 	OIDCManager *authUC.Manager
 
-	Users       repositories.User
-	Repos       Repos
-	LiveSyncBus livesync.Bus
-	Logger      loggerinfra.Contract
-	Postgres    *pgxpool.Pool
+	Users         repositories.User
+	Repos         Repos
+	LiveSyncBus   livesync.Bus
+	Logger        loggerinfra.Contract
+	Authorization authdomain.Contract
+	Postgres      *pgxpool.Pool
 
 	Engine *gin.Engine
 	Server *http.Server
@@ -58,6 +61,14 @@ func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, err
 		return nil, err
 	}
 	repos := ProvideRepositoriesWithPostgres(db, pgPool)
+	authzQ, _ := provideSupplyChainQuery(db, pgPool)
+	authz, err := authorization.NewService(authzQ)
+	if err != nil {
+		return nil, err
+	}
+	if err := authorization.SeedDefaultPolicies(ctx, authz); err != nil {
+		return nil, err
+	}
 	services := provideUsecases(cfg, db, pgPool, repos, tm)
 	liveSyncBus := ProvideLiveSyncBus()
 	if err := bootstrap.SeedSupplyChainData(db); err != nil {
@@ -72,6 +83,7 @@ func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, err
 		db,
 		repos,
 		liveSyncBus,
+		authz,
 	)
 
 	srv := &http.Server{
@@ -81,17 +93,18 @@ func NewApplication(ctx context.Context, cfg *configs.Config) (*Application, err
 	}
 
 	return &Application{
-		Config:      cfg,
-		DB:          db,
-		Token:       tm,
-		OIDCManager: oidcManager,
-		Users:       repos.Users,
-		Repos:       repos,
-		LiveSyncBus: liveSyncBus,
-		Logger:      appLogger,
-		Postgres:    pgPool,
-		Engine:      engine,
-		Server:      srv,
+		Config:        cfg,
+		DB:            db,
+		Token:         tm,
+		OIDCManager:   oidcManager,
+		Users:         repos.Users,
+		Repos:         repos,
+		LiveSyncBus:   liveSyncBus,
+		Logger:        appLogger,
+		Authorization: authz,
+		Postgres:      pgPool,
+		Engine:        engine,
+		Server:        srv,
 	}, nil
 }
 
diff --git a/backend/internal/wire/controllers.go b/backend/internal/wire/controllers.go
index fd65cdd..7003df4 100644
--- a/backend/internal/wire/controllers.go
+++ b/backend/internal/wire/controllers.go
@@ -4,6 +4,7 @@ import (
 	"log"
 
 	"cloudpsi-backend/configs"
+	authdomain "cloudpsi-backend/internal/domain/auth"
 	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
 	"cloudpsi-backend/internal/interface/restful/controllers"
 	"cloudpsi-backend/internal/interface/restful/livesync"
@@ -22,6 +23,7 @@ func provideHTTPHandler(
 	db *gorm.DB,
 	repos Repos,
 	liveSyncBus livesync.Bus,
+	authorization authdomain.Contract,
 ) *gin.Engine {
 	scopeResolver := sqlite.NewScopeResolver(repos.Users, repos.OrgNodes, repos.Stores, repos.UserMemberships)
 
@@ -93,6 +95,6 @@ func provideHTTPHandler(
 	engine.RedirectTrailingSlash = false
 	engine.Use(gin.Recovery(), gin.Logger())
 
-	rm := appRouter.NewManager(ctrl, tm, repos.Users, scopeResolver, db, engine)
+	rm := appRouter.NewManager(ctrl, tm, repos.Users, scopeResolver, authorization, db, engine)
 	return rm.SetupRoutes()
 }
```
