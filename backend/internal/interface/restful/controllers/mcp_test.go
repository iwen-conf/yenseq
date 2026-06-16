package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMCPListsCloudPSITools(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	ctrl := &Controllers{}
	router := gin.New()
	router.POST("/mcp", ctrl.HandleMCP)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "cloudpsi_ai_query") || !strings.Contains(resp.Body.String(), "cloudpsi_backup_manifest") {
		t.Fatalf("expected CloudPSI MCP tools, got %s", resp.Body.String())
	}
}

func TestMCPBackupManifestToolReturnsContent(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	db, _ := openFileControllerTestDB(t)
	uploadDir := t.TempDir()
	seedOwnerAndSeller(t, db)
	seedReferencedSettlementAttachment(t, db, uploadDir)
	ctrl := newBackupController(t, db, uploadDir)
	router := gin.New()
	router.POST("/mcp", ctrl.HandleMCP)

	req := httptest.NewRequest(
		http.MethodPost,
		"/mcp",
		bytes.NewBufferString(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"cloudpsi_backup_manifest","arguments":{}}}`),
	)
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Result.IsError || len(payload.Result.Content) != 1 {
		t.Fatalf("unexpected MCP result: %+v body=%s", payload.Result, resp.Body.String())
	}
	if !strings.Contains(payload.Result.Content[0].Text, `"attachment_count": 1`) {
		t.Fatalf("expected backup manifest content, got %s", payload.Result.Content[0].Text)
	}
}
