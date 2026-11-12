package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/infrastructure/support/security"
	authService "cloudpsi-backend/internal/usecase/auth"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newRegistrationTestRouter(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	tokens, err := security.NewJWTService("Cloudpsi-Test-Secret-2026!Register", 3600, 86400)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tokens.Shutdown)
	service := authService.New(repo.NewUserRepository(db)).(*authService.Service)
	service.WithUserIdentityBindings(repo.NewUserIdentityBindingRepository(db))
	service.WithTokenIssuer(tokens)
	ctrl := &Controllers{authService: service}
	router := gin.New()
	for _, prefix := range []string{"/v1", "/api/v1"} {
		router.POST(prefix+"/auth/register", ctrl.Register)
		router.POST(prefix+"/auth/login", ctrl.Login)
	}
	return router
}

func registrationRequest(router *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	return response
}

func TestRegisterHTTPRejectsExistingAccountsWithoutMutation(t *testing.T) {
	for _, tc := range []struct {
		name, provider, subject, status, passwordHash string
	}{
		{"oidc", "oidc", "oidc-subject", "active", ""},
		{"legacy-oidc", "", "legacy-subject", "active", ""},
		{"wechat", "wechat", "wechat:openid", "active", ""},
		{"onepasskey", "onepasskey", "onepasskey:user", "active", ""},
		{"inactive-oidc", "oidc", "inactive-subject", "inactive", ""},
		{"local", "local", "", "active", "existing-password-hash"},
		{"inactive-local", "local", "", "inactive", "existing-password-hash"},
		{"identity-table-only", "wechat", "", "active", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := openControllerTestDB(t)
			users := repo.NewUserRepository(db)
			identities := repo.NewUserIdentityBindingRepository(db)
			ctx := context.Background()
			user := &entities.User{ID: "existing-user", Email: "existing@example.com", Nickname: "Original", Role: "owner", AuthProvider: tc.provider, Status: tc.status, PasswordHash: tc.passwordHash}
			if tc.subject != "" {
				subject := tc.subject
				user.OIDCSubject = &subject
			}
			if err := users.Create(ctx, user); err != nil {
				t.Fatal(err)
			}
			for _, binding := range []entities.UserIdentityBinding{
				{ID: "oidc-binding", UserID: user.ID, Provider: "oidc", Subject: "bound-subject"},
				{ID: "wechat-binding", UserID: user.ID, Provider: "wechat", Subject: "bound-openid"},
			} {
				if err := identities.Create(ctx, &binding); err != nil {
					t.Fatal(err)
				}
			}
			before, err := users.GetByID(ctx, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			var beforeBindings []entities.UserIdentityBinding
			if err := db.Order("id").Find(&beforeBindings).Error; err != nil {
				t.Fatal(err)
			}
			router := newRegistrationTestRouter(t, db)
			for _, prefix := range []string{"/v1", "/api/v1"} {
				response := registrationRequest(router, prefix+"/auth/register", `{"email":" EXISTING@EXAMPLE.COM ","password":"attacker-password","nickname":"Attacker"}`)
				var payload struct {
					Code string          `json:"code"`
					Data json.RawMessage `json:"data"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				if response.Code != http.StatusConflict || payload.Code != "EMAIL_EXISTS" || (len(payload.Data) != 0 && string(payload.Data) != "null") {
					t.Error("anonymous duplicate registration must return 409 EMAIL_EXISTS without authentication data")
				}
			}
			after, err := users.GetByID(ctx, user.ID)
			if err != nil {
				t.Fatal(err)
			}
			var afterBindings []entities.UserIdentityBinding
			if err := db.Order("id").Find(&afterBindings).Error; err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(beforeBindings, afterBindings) {
				t.Error("anonymous registration changed persisted account or identity binding")
			}
			count, err := users.Count(ctx)
			if err != nil || count != 1 {
				t.Error("anonymous duplicate registration changed the number of accounts")
			}
			response := registrationRequest(router, "/api/v1/auth/login", `{"email":"existing@example.com","password":"attacker-password"}`)
			if response.Code != http.StatusUnauthorized && response.Code != http.StatusForbidden {
				t.Error("attacker password authenticated an existing account")
			}
		})
	}
}

func TestRegisterHTTPConcurrentNewAccountAndRetry(t *testing.T) {
	db := openControllerTestDB(t)
	router := newRegistrationTestRouter(t, db)
	body := `{"email":" NEW@EXAMPLE.COM ","password":"new-user-password","nickname":"New user"}`
	start := make(chan struct{})
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			<-start
			results <- registrationRequest(router, "/api/v1/auth/register", body)
		}()
	}
	close(start)
	successes := 0
	for range 2 {
		response := <-results
		var payload struct {
			Code string `json:"code"`
			Data struct {
				AccessToken  string `json:"access_token"`
				RefreshToken string `json:"refresh_token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if response.Code == http.StatusOK {
			successes++
			if payload.Data.AccessToken == "" || payload.Data.RefreshToken == "" {
				t.Error("new account registration did not issue both tokens")
			}
		} else {
			if response.Code < 400 || payload.Code == "" {
				t.Error("failed concurrent registration did not return an error")
			}
			if payload.Data.AccessToken != "" || payload.Data.RefreshToken != "" {
				t.Error("failed concurrent registration issued credentials")
			}
		}
	}
	if successes != 1 {
		t.Errorf("expected one successful concurrent registration, got %d", successes)
	}
	users := repo.NewUserRepository(db)
	count, err := users.Count(context.Background())
	if err != nil || count != 1 {
		t.Fatal("concurrent registration must create exactly one account")
	}
	user, err := users.GetByEmail(context.Background(), "new@example.com")
	if err != nil || user == nil || user.Nickname != "New user" || user.AuthProvider != "local" {
		t.Fatal("new account was not stored with normalized email and local provider")
	}
	response := registrationRequest(router, "/v1/auth/register", body)
	if response.Code != http.StatusConflict {
		t.Error("registration retry must reject the duplicate")
	}
	response = registrationRequest(router, "/v1/auth/login", `{"email":"NEW@EXAMPLE.COM","password":"new-user-password"}`)
	if response.Code != http.StatusOK {
		t.Error("newly registered user could not log in")
	}
}

func TestRegisterHTTPWriteFailureAndValidationDoNotCreateAccount(t *testing.T) {
	db := openControllerTestDB(t)
	router := newRegistrationTestRouter(t, db)
	for _, body := range []string{
		`{"email":"invalid-email","password":"valid-password"}`,
		`{"email":"new@example.com","password":"short"}`,
		`{"email":"new@example.com"}`,
	} {
		if response := registrationRequest(router, "/api/v1/auth/register", body); response.Code != http.StatusBadRequest {
			t.Error("invalid registration must return 400")
		}
	}
	const callback = "test:registration-write-failure"
	if err := db.Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
		tx.AddError(errors.New("injected registration write failure"))
	}); err != nil {
		t.Fatal(err)
	}
	body := `{"email":"new@example.com","password":"new-user-password"}`
	response := registrationRequest(router, "/api/v1/auth/register", body)
	var payload struct {
		Code string          `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusInternalServerError || payload.Code != "INTERNAL_SERVER_ERROR" || (len(payload.Data) != 0 && string(payload.Data) != "null") {
		t.Error("write failure must return 500 without credentials")
	}
	count, err := repo.NewUserRepository(db).Count(context.Background())
	if err != nil || count != 0 {
		t.Error("failed or invalid registration left an account behind")
	}
	if err := db.Callback().Create().Remove(callback); err != nil {
		t.Fatal(err)
	}
	if response := registrationRequest(router, "/api/v1/auth/register", body); response.Code != http.StatusOK {
		t.Error("registration could not recover after the write failure")
	}
}
