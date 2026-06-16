package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	backupService "cloudpsi-backend/internal/usecase/backup"
	"github.com/gin-gonic/gin"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func (c *Controllers) HandleMCP(ctx *gin.Context) {
	var req mcpRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, mcpResponse{
			JSONRPC: "2.0",
			Error:   &mcpError{Code: -32700, Message: "parse error"},
		})
		return
	}

	switch req.Method {
	case "initialize":
		c.mcpResult(ctx, req.ID, gin.H{
			"protocolVersion": "2024-11-05",
			"serverInfo": gin.H{
				"name":    "cloudpsi",
				"version": "0.5.1",
			},
			"capabilities": gin.H{
				"tools": gin.H{},
			},
		})
	case "tools/list":
		c.mcpResult(ctx, req.ID, gin.H{"tools": cloudpsiMCPTools()})
	case "tools/call":
		c.handleMCPToolCall(ctx, req)
	default:
		c.mcpError(ctx, req.ID, -32601, "method not found")
	}
}

func (c *Controllers) handleMCPToolCall(ctx *gin.Context, req mcpRequest) {
	var params mcpToolCallParams
	if len(req.Params) == 0 || string(req.Params) == "null" {
		c.mcpError(ctx, req.ID, -32602, "missing tool params")
		return
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		c.mcpError(ctx, req.ID, -32602, "invalid tool params")
		return
	}

	switch params.Name {
	case "cloudpsi_ai_query":
		c.handleMCPAIQuery(ctx, req.ID, params.Arguments)
	case "cloudpsi_backup_manifest":
		c.handleMCPBackupManifest(ctx, req.ID)
	default:
		c.mcpError(ctx, req.ID, -32602, "unknown tool")
	}
}

func (c *Controllers) handleMCPAIQuery(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	question, _ := args["question"].(string)
	question = strings.TrimSpace(question)
	if question == "" {
		c.mcpToolError(ctx, id, "QUESTION_REQUIRED")
		return
	}
	service, err := c.aiQueryServiceOrError()
	if err != nil {
		c.mcpToolError(ctx, id, "AI_QUERY_UNAVAILABLE")
		return
	}
	result, err := service.Run(ctx.Request.Context(), actorScopeFromGin(ctx), currentUserID(ctx), question)
	if err != nil {
		c.mcpToolError(ctx, id, mcpAIQueryErrorCode(err))
		return
	}
	c.mcpToolResult(ctx, id, result)
}

func (c *Controllers) handleMCPBackupManifest(ctx *gin.Context, id json.RawMessage) {
	service, err := c.backupServiceOrError()
	if err != nil {
		c.mcpToolError(ctx, id, "BACKUP_UNAVAILABLE")
		return
	}
	manifest, err := service.Manifest(ctx.Request.Context())
	if err != nil {
		if errors.Is(err, backupService.ErrBackupUnavailable) {
			c.mcpToolError(ctx, id, "BACKUP_NOT_CONFIGURED")
			return
		}
		c.mcpToolError(ctx, id, "BACKUP_MANIFEST_FAILED")
		return
	}
	c.mcpToolResult(ctx, id, manifest)
}

func cloudpsiMCPTools() []gin.H {
	return []gin.H{
		{
			"name":        "cloudpsi_ai_query",
			"description": "Run a scoped read-only CloudPSI business analytics question through the existing SQL guard.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"question": gin.H{
						"type":        "string",
						"description": "Natural language question about inventory, documents, settlement, or dashboard data.",
					},
				},
				"required": []string{"question"},
			},
		},
		{
			"name":        "cloudpsi_backup_manifest",
			"description": "Read CloudPSI backup manifest readiness, database size, and referenced attachment totals.",
			"inputSchema": gin.H{
				"type":       "object",
				"properties": gin.H{},
			},
		},
	}
}

func (c *Controllers) mcpToolResult(ctx *gin.Context, id json.RawMessage, value any) {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		c.mcpToolError(ctx, id, "TOOL_RESULT_ENCODING_FAILED")
		return
	}
	c.mcpResult(ctx, id, gin.H{
		"content": []gin.H{{"type": "text", "text": string(encoded)}},
		"isError": false,
	})
}

func (c *Controllers) mcpToolError(ctx *gin.Context, id json.RawMessage, message string) {
	c.mcpResult(ctx, id, gin.H{
		"content": []gin.H{{"type": "text", "text": message}},
		"isError": true,
	})
}

func (c *Controllers) mcpResult(ctx *gin.Context, id json.RawMessage, result any) {
	ctx.JSON(http.StatusOK, mcpResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func (c *Controllers) mcpError(ctx *gin.Context, id json.RawMessage, code int, message string) {
	ctx.JSON(http.StatusOK, mcpResponse{JSONRPC: "2.0", ID: id, Error: &mcpError{Code: code, Message: message}})
}

func mcpAIQueryErrorCode(err error) string {
	switch {
	case errors.Is(err, aiqueryService.ErrQuestionRequired):
		return "QUESTION_REQUIRED"
	case errors.Is(err, aiqueryService.ErrLLMNotConfigured):
		return "LLM_NOT_CONFIGURED"
	case errors.Is(err, aiqueryService.ErrLLMTimeout):
		return "LLM_TIMEOUT"
	case errors.Is(err, aiqueryService.ErrUnsafeSQL):
		return "UNSAFE_SQL"
	case errors.Is(err, aiqueryService.ErrSensitiveOperation):
		return "SENSITIVE_OPERATION"
	case errors.Is(err, aiqueryService.ErrMultiTableUnsupported):
		return "MULTI_TABLE_UNSUPPORTED"
	case errors.Is(err, aiqueryService.ErrUnsupportedQuery):
		return "UNSUPPORTED_QUERY"
	default:
		return "AI_QUERY_FAILED"
	}
}
