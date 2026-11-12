package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cloudpsi-backend/internal/domain/entities"
	sqlite "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite"
	repo "cloudpsi-backend/internal/infrastructure/gateways/persistence/sqlite/repository"
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	pi "cloudpsi-backend/internal/usecase/purchaseinbound"
	so "cloudpsi-backend/internal/usecase/salesoutbound"
	"github.com/gin-gonic/gin"
)

func TestSalesApprovalHTTPRejectsOversellAndReplay(t *testing.T) {
	db := openControllerTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	q, tx, moves := sqlite.NewGormQuerier(db), sqlite.NewGormTxManager(db), repo.NewStockMovementRepository(db)
	purchases := pi.New(q, tx, repo.NewPurchaseInboundRepository(db), moves)
	sales := so.New(q, tx, repo.NewSalesOutboundRepository(db), moves)
	ctx := context.Background()
	inbound, err := purchases.CreateDraft(ctx, pi.CreateDraftParams{CreatedBy: "owner", SupplierName: "HTTP supplier", Lines: []pi.LineParam{{ProductName: "HTTP product", Qty: 1, UnitPriceCents: 1000}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Submit(ctx, inbound.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := purchases.Approve(ctx, inbound.ID, "owner", "owner"); err != nil {
		t.Fatal(err)
	}
	ctrl := &Controllers{salesOutboundService: sales}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		setControllerAuthContext(c, "owner", "owner")
		c.Next()
	})
	router.POST("/sales-outbounds/:id/approve", ctrl.ApproveSalesOutbound)
	for _, quantity := range []int64{2, 1} {
		doc, err := sales.CreateDraft(ctx, so.CreateDraftParams{CreatedBy: "owner", CustomerName: "HTTP customer", Lines: []so.LineParam{{ProductName: "HTTP product", Qty: quantity, UnitPriceCents: 1500}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sales.Submit(ctx, doc.ID, "owner"); err != nil {
			t.Fatal(err)
		}
		for attempt := range 2 {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/sales-outbounds/"+doc.ID+"/approve", nil))
			wantStatus, wantCode := http.StatusOK, responses.CodeSuccess
			if quantity == 2 {
				wantStatus, wantCode = http.StatusConflict, "INSUFFICIENT_STOCK"
			} else if attempt == 1 {
				wantStatus, wantCode = http.StatusConflict, "INVALID_STATUS"
			}
			var payload struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if response.Code != wantStatus || payload.Code != wantCode {
				t.Errorf("quantity=%d attempt=%d: want %d/%s got %d/%s", quantity, attempt, wantStatus, wantCode, response.Code, payload.Code)
			}
		}
		var count int64
		if err := db.Model(&entities.StockMovement{}).Where("doc_type=? AND doc_id=?", "SalesOutbound", doc.ID).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		wantCount := int64(0)
		if quantity == 1 {
			wantCount = 1
		}
		if count != wantCount {
			t.Errorf("HTTP approval wrote %d source movements, want %d", count, wantCount)
		}
	}
}
