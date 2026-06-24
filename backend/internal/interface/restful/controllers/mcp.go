package controllers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	authdomain "cloudpsi-backend/internal/domain/auth"
	"cloudpsi-backend/internal/interface/restful/middlewares"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	backupService "cloudpsi-backend/internal/usecase/backup"
	mcpsessionService "cloudpsi-backend/internal/usecase/mcpsession"
	"github.com/gin-gonic/gin"
)

const (
	mcpMaxResponseBytes  = 10 << 20
	mcpDefaultHTTPClient = 30 * time.Second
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
			"serverInfo":      cloudpsiMCPServerInfo(),
			"capabilities":    cloudpsiMCPCapabilities(),
		})
	case "tools/list":
		c.mcpResult(ctx, req.ID, gin.H{"tools": cloudpsiMCPTools()})
	case "tools/call":
		c.handleMCPToolCall(ctx, req)
	default:
		c.mcpError(ctx, req.ID, -32601, "method not found")
	}
}

func (c *Controllers) HandleMCPInfo(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"name":            "cloudpsi",
		"transport":       "streamable-http",
		"endpoint":        ctx.Request.URL.Path,
		"protocolVersion": "2024-11-05",
		"serverInfo":      cloudpsiMCPServerInfo(),
		"capabilities":    cloudpsiMCPCapabilities(),
		"tools":           cloudpsiMCPToolNames(),
		"sessionStrategy": "call cloudpsi_login, then pass session_id to other CloudPSI tools",
	})
}

func (c *Controllers) HandleMCPOptions(ctx *gin.Context) {
	ctx.Status(http.StatusNoContent)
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
	case "cloudpsi_login":
		c.handleMCPLogin(ctx, req.ID, params.Arguments)
	case "cloudpsi_refresh_session":
		c.handleMCPRefreshSession(ctx, req.ID, params.Arguments)
	case "cloudpsi_logout":
		c.handleMCPLogout(ctx, req.ID, params.Arguments)
	case "cloudpsi_api_call":
		c.handleMCPAPICall(ctx, req.ID, params.Arguments)
	case "cloudpsi_ai_query":
		c.handleMCPAIQuery(ctx, req.ID, params.Arguments)
	case "cloudpsi_backup_manifest":
		c.handleMCPBackupManifest(ctx, req.ID, params.Arguments)
	default:
		c.mcpError(ctx, req.ID, -32602, "unknown tool")
	}
}

func (c *Controllers) handleMCPLogin(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	email := strings.TrimSpace(mcpStringArg(args, "email"))
	password := mcpStringArg(args, "password")
	if email == "" || password == "" {
		c.mcpToolError(ctx, id, "EMAIL_AND_PASSWORD_REQUIRED")
		return
	}
	if c.mcpSessionService == nil {
		c.mcpToolError(ctx, id, mcpsessionService.ErrAuthUnavailable.Error())
		return
	}
	session, err := c.mcpSessionService.Login(ctx.Request.Context(), mcpsessionService.LoginParams{Email: email, Password: password})
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	if session == nil {
		c.mcpToolError(ctx, id, mcpsessionService.ErrAuthFailed.Error())
		return
	}
	c.mcpToolResult(ctx, id, gin.H{
		"session_id":               session.ID,
		"user":                     session.User,
		"access_token_expires_at":  session.AccessTokenExpiresAt.Format(time.RFC3339),
		"refresh_token_expires_at": session.RefreshTokenExpiresAt.Format(time.RFC3339),
		"access_token_expires_in":  session.AccessTokenExpiresIn,
		"refresh_token_expires_in": session.RefreshTokenExpiresIn,
		"usage":                    "Pass session_id to cloudpsi_api_call and other CloudPSI MCP tools.",
	})
}

func (c *Controllers) handleMCPRefreshSession(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	sessionID := strings.TrimSpace(mcpStringArg(args, "session_id"))
	if sessionID == "" {
		c.mcpToolError(ctx, id, "SESSION_ID_REQUIRED")
		return
	}
	if c.mcpSessionService == nil {
		c.mcpToolError(ctx, id, mcpsessionService.ErrSessionStoreMissing.Error())
		return
	}
	session, err := c.mcpSessionService.Refresh(ctx.Request.Context(), sessionID)
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	c.mcpToolResult(ctx, id, gin.H{
		"session_id":               session.ID,
		"user":                     session.User,
		"access_token_expires_at":  session.AccessTokenExpiresAt.Format(time.RFC3339),
		"refresh_token_expires_at": session.RefreshTokenExpiresAt.Format(time.RFC3339),
	})
}

func (c *Controllers) handleMCPLogout(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	sessionID := strings.TrimSpace(mcpStringArg(args, "session_id"))
	if sessionID == "" {
		c.mcpToolError(ctx, id, "SESSION_ID_REQUIRED")
		return
	}
	if c.mcpSessionService != nil {
		c.mcpSessionService.Logout(ctx.Request.Context(), sessionID)
	}
	c.mcpToolResult(ctx, id, gin.H{"session_id": sessionID, "logged_out": true})
}

func (c *Controllers) handleMCPAPICall(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	access, err := c.mcpAccess(ctx, args)
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	method := strings.ToUpper(strings.TrimSpace(mcpStringArg(args, "method")))
	if method == "" {
		method = http.MethodGet
	}
	path := strings.TrimSpace(mcpStringArg(args, "path"))
	targetPath, err := normalizeMCPAPIPath(ctx, path)
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	targetURL, err := url.Parse(strings.TrimRight(requestBaseURL(ctx), "/") + targetPath)
	if err != nil {
		c.mcpToolError(ctx, id, "INVALID_TARGET_URL")
		return
	}
	addMCPQuery(targetURL, args["query"])

	body, contentType, err := buildMCPRequestBody(args)
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	req, err := http.NewRequestWithContext(ctx.Request.Context(), method, targetURL.String(), bytes.NewReader(body))
	if err != nil {
		c.mcpToolError(ctx, id, "REQUEST_CREATE_FAILED")
		return
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(access.AccessToken))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	copyMCPForwardHeaders(req.Header, args["headers"])
	if role := strings.TrimSpace(mcpStringArg(args, "role")); role != "" {
		req.Header.Set(middlewares.ActiveRoleHeader, role)
	}
	if key := strings.TrimSpace(mcpStringArg(args, "idempotency_key")); key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	client := &http.Client{Timeout: mcpDefaultHTTPClient}
	resp, err := client.Do(req)
	if err != nil {
		c.mcpToolError(ctx, id, "API_CALL_FAILED")
		return
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, mcpMaxResponseBytes+1)
	respBody, err := io.ReadAll(limited)
	if err != nil {
		c.mcpToolError(ctx, id, "API_RESPONSE_READ_FAILED")
		return
	}
	if len(respBody) > mcpMaxResponseBytes {
		c.mcpToolError(ctx, id, "API_RESPONSE_TOO_LARGE")
		return
	}
	c.mcpToolResult(ctx, id, buildMCPAPIResponse(resp, respBody))
}

func (c *Controllers) handleMCPAIQuery(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	if err := c.bindMCPAuthToGin(ctx, args); err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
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

func (c *Controllers) handleMCPBackupManifest(ctx *gin.Context, id json.RawMessage, args map[string]any) {
	access, err := c.mcpAccess(ctx, args)
	if err != nil {
		c.mcpToolError(ctx, id, err.Error())
		return
	}
	if role := strings.TrimSpace(access.User.Role); role != "owner" && role != "admin" {
		c.mcpToolError(ctx, id, "FORBIDDEN")
		return
	}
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
			"name":        "cloudpsi_login",
			"description": "Log in with a CloudPSI local account and create a reusable MCP session.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"email":    gin.H{"type": "string", "description": "CloudPSI account email."},
					"password": gin.H{"type": "string", "description": "CloudPSI account password."},
				},
				"required": []string{"email", "password"},
			},
		},
		{
			"name":        "cloudpsi_refresh_session",
			"description": "Refresh the access token stored in a reusable MCP session.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"session_id": gin.H{"type": "string", "description": "Session ID returned by cloudpsi_login."},
				},
				"required": []string{"session_id"},
			},
		},
		{
			"name":        "cloudpsi_logout",
			"description": "Destroy a CloudPSI MCP session.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"session_id": gin.H{"type": "string", "description": "Session ID returned by cloudpsi_login."},
				},
				"required": []string{"session_id"},
			},
		},
		{
			"name":        "cloudpsi_api_call",
			"description": "Call any existing CloudPSI REST API with a maintained MCP session, preserving backend permissions, audit, idempotency, and validation.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"session_id":      gin.H{"type": "string", "description": "Session ID returned by cloudpsi_login."},
					"method":          gin.H{"type": "string", "description": "HTTP method, for example GET, POST, PUT, PATCH, DELETE."},
					"path":            gin.H{"type": "string", "description": "REST path, for example /master-data/products or /api/v1/dashboard/overview."},
					"query":           gin.H{"type": "object", "description": "Optional query parameters."},
					"body":            gin.H{"type": "object", "description": "Optional JSON body."},
					"body_base64":     gin.H{"type": "string", "description": "Optional raw request body encoded as base64 for non-JSON or multipart calls."},
					"content_type":    gin.H{"type": "string", "description": "Content-Type for body_base64 or custom raw calls."},
					"headers":         gin.H{"type": "object", "description": "Optional safe headers to forward. Authorization, Cookie, Host, and Content-Length are ignored."},
					"role":            gin.H{"type": "string", "description": "Optional active role sent as X-CloudPSI-Role."},
					"idempotency_key": gin.H{"type": "string", "description": "Optional Idempotency-Key for mutating endpoints."},
				},
				"required": []string{"session_id", "path"},
			},
		},
		{
			"name":        "cloudpsi_ai_query",
			"description": "Run a scoped read-only CloudPSI business analytics question through the existing SQL guard.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"session_id": gin.H{
						"type":        "string",
						"description": "Session ID returned by cloudpsi_login.",
					},
					"question": gin.H{
						"type":        "string",
						"description": "Natural language question about inventory, documents, settlement, or dashboard data.",
					},
				},
				"required": []string{"session_id", "question"},
			},
		},
		{
			"name":        "cloudpsi_backup_manifest",
			"description": "Read CloudPSI backup manifest readiness, database size, and referenced attachment totals.",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"session_id": gin.H{
						"type":        "string",
						"description": "Session ID returned by cloudpsi_login.",
					},
				},
				"required": []string{"session_id"},
			},
		},
	}
}

func cloudpsiMCPServerInfo() gin.H {
	return gin.H{
		"name":    "cloudpsi",
		"version": "0.5.1",
	}
}

func cloudpsiMCPCapabilities() gin.H {
	return gin.H{
		"tools": gin.H{},
	}
}

func cloudpsiMCPToolNames() []string {
	tools := cloudpsiMCPTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		if name, ok := tool["name"].(string); ok && strings.TrimSpace(name) != "" {
			names = append(names, strings.TrimSpace(name))
		}
	}
	return names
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

func (c *Controllers) mcpAccess(ctx *gin.Context, args map[string]any) (*mcpsessionService.Access, error) {
	sessionID := strings.TrimSpace(mcpStringArg(args, "session_id"))
	if sessionID == "" {
		return nil, mcpsessionService.ErrSessionIDRequired
	}
	if c.mcpSessionService == nil {
		return nil, mcpsessionService.ErrSessionStoreMissing
	}
	return c.mcpSessionService.Access(ctx.Request.Context(), sessionID)
}

func (c *Controllers) bindMCPAuthToGin(ctx *gin.Context, args map[string]any) error {
	access, err := c.mcpAccess(ctx, args)
	if err != nil {
		return err
	}
	userID := strings.TrimSpace(access.User.ID)
	ctx.Set(middlewares.ContextUserIDKey, userID)
	if c.scopeResolver != nil {
		scope, err := c.scopeResolver.Resolve(ctx.Request.Context(), userID, strings.TrimSpace(mcpStringArg(args, "role")))
		if err != nil {
			return err
		}
		if scope != nil {
			ctx.Set(middlewares.ContextCurrentRoleKey, strings.TrimSpace(scope.BaseRole))
			ctx.Set(authdomain.CtxKeyActorScope, scope)
		}
	}
	return nil
}

func mcpStringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	value, _ := args[key].(string)
	return value
}

func normalizeMCPAPIPath(ctx *gin.Context, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("PATH_REQUIRED")
	}
	if strings.Contains(path, "://") || !strings.HasPrefix(path, "/") {
		return "", errors.New("INVALID_PATH")
	}
	if strings.Contains(path, "/mcp") {
		return "", errors.New("MCP_RECURSION_BLOCKED")
	}
	if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/v1/") {
		return path, nil
	}
	return strings.TrimRight(mcpAPIPrefix(ctx), "/") + path, nil
}

func mcpAPIPrefix(ctx *gin.Context) string {
	if ctx != nil && ctx.Request != nil {
		path := ctx.Request.URL.Path
		if idx := strings.LastIndex(path, "/mcp"); idx > 0 {
			return path[:idx]
		}
	}
	return "/api/v1"
}

func addMCPQuery(target *url.URL, raw any) {
	if target == nil {
		return
	}
	params := target.Query()
	if values, ok := raw.(map[string]any); ok {
		for key, value := range values {
			key = strings.TrimSpace(key)
			if key == "" || value == nil {
				continue
			}
			switch typed := value.(type) {
			case []any:
				for _, item := range typed {
					params.Add(key, strings.TrimSpace(toMCPString(item)))
				}
			default:
				params.Set(key, strings.TrimSpace(toMCPString(typed)))
			}
		}
	}
	target.RawQuery = params.Encode()
}

func buildMCPRequestBody(args map[string]any) ([]byte, string, error) {
	contentType := strings.TrimSpace(mcpStringArg(args, "content_type"))
	if raw := strings.TrimSpace(mcpStringArg(args, "body_base64")); raw != "" {
		body, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, "", errors.New("INVALID_BODY_BASE64")
		}
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		return body, contentType, nil
	}
	if body, ok := args["body"]; ok && body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, "", errors.New("INVALID_JSON_BODY")
		}
		if contentType == "" {
			contentType = "application/json"
		}
		return encoded, contentType, nil
	}
	return nil, contentType, nil
}

func copyMCPForwardHeaders(dst http.Header, raw any) {
	values, ok := raw.(map[string]any)
	if !ok {
		return
	}
	for key, value := range values {
		key = http.CanonicalHeaderKey(strings.TrimSpace(key))
		if key == "" || blockedMCPHeader(key) {
			continue
		}
		dst.Set(key, strings.TrimSpace(toMCPString(value)))
	}
}

func blockedMCPHeader(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "authorization", "cookie", "host", "content-length":
		return true
	default:
		return false
	}
}

func buildMCPAPIResponse(resp *http.Response, body []byte) gin.H {
	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	result := gin.H{
		"status":       resp.StatusCode,
		"content_type": contentType,
	}
	var jsonValue any
	if json.Unmarshal(body, &jsonValue) == nil {
		result["body_json"] = jsonValue
		return result
	}
	if isTextMCPResponse(contentType, body) {
		result["body_text"] = string(body)
		return result
	}
	result["body_base64"] = base64.StdEncoding.EncodeToString(body)
	return result
}

func isTextMCPResponse(contentType string, body []byte) bool {
	contentType = strings.ToLower(contentType)
	return strings.HasPrefix(contentType, "text/") || strings.Contains(contentType, "json") || strings.Contains(contentType, "xml") || utf8.Valid(body)
}

func toMCPString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case nil:
		return ""
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
}
