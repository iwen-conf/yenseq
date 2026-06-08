package responses

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const CodeSuccess = "20000"
const ContextRequestIDKey = "request_id"

type ErrorInfo struct {
	Type    string `json:"type,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type Response[T any] struct {
	Success bool       `json:"success"`
	Code    string     `json:"code"`
	Message string     `json:"message,omitempty"`
	Data    T          `json:"data,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
	TraceID string     `json:"trace_id,omitempty"`
}

func Success[T any](c *gin.Context, data T) {
	c.JSON(http.StatusOK, withTraceID(c, Response[T]{Success: true, Code: CodeSuccess, Data: data}))
}

func SuccessCreated[T any](c *gin.Context, data T) {
	c.JSON(http.StatusCreated, withTraceID(c, Response[T]{Success: true, Code: CodeSuccess, Data: data}))
}

func BadRequest(c *gin.Context, code, message string) {
	c.JSON(http.StatusBadRequest, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "VALIDATION_ERROR", Code: code, Message: message}}))
}

func Unauthorized(c *gin.Context, code, message string) {
	c.JSON(http.StatusUnauthorized, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "AUTHENTICATION_ERROR", Code: code, Message: message}}))
}

func Forbidden(c *gin.Context, code, message string) {
	c.JSON(http.StatusForbidden, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "AUTHORIZATION_ERROR", Code: code, Message: message}}))
}

func NotFound(c *gin.Context, code, message string) {
	c.JSON(http.StatusNotFound, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "RESOURCE_ERROR", Code: code, Message: message}}))
}

func Conflict(c *gin.Context, code, message string) {
	c.JSON(http.StatusConflict, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "CONFLICT_ERROR", Code: code, Message: message}}))
}

func InternalServerError(c *gin.Context, code, message string) {
	c.JSON(http.StatusInternalServerError, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "INTERNAL_SERVER_ERROR", Code: code, Message: message}}))
}

func GatewayTimeout(c *gin.Context, code, message string) {
	c.JSON(http.StatusGatewayTimeout, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "UPSTREAM_ERROR", Code: code, Message: message}}))
}

func NotImplemented(c *gin.Context, code, message string) {
	c.JSON(http.StatusNotImplemented, withTraceID(c, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "NOT_IMPLEMENTED", Code: code, Message: message}}))
}

func withTraceID[T any](c *gin.Context, response Response[T]) Response[T] {
	response.TraceID = EnsureRequestID(c)
	return response
}

func RequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if value, ok := c.Get(ContextRequestIDKey); ok {
		if id, ok := value.(string); ok && id != "" {
			return id
		}
	}
	id := c.GetHeader("X-Request-Id")
	if id == "" {
		id = uuid.NewString()
	}
	c.Set(ContextRequestIDKey, id)
	return id
}

func EnsureRequestID(c *gin.Context) string {
	id := RequestID(c)
	if id != "" {
		c.Header("X-Request-Id", id)
	}
	return id
}
