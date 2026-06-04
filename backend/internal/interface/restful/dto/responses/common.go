package responses

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const CodeSuccess = "20000"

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
	c.JSON(http.StatusOK, Response[T]{Success: true, Code: CodeSuccess, Data: data})
}

func SuccessCreated[T any](c *gin.Context, data T) {
	c.JSON(http.StatusCreated, Response[T]{Success: true, Code: CodeSuccess, Data: data})
}

func BadRequest(c *gin.Context, code, message string) {
	c.JSON(http.StatusBadRequest, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "VALIDATION_ERROR", Code: code, Message: message}})
}

func Unauthorized(c *gin.Context, code, message string) {
	c.JSON(http.StatusUnauthorized, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "AUTHENTICATION_ERROR", Code: code, Message: message}})
}

func Forbidden(c *gin.Context, code, message string) {
	c.JSON(http.StatusForbidden, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "AUTHORIZATION_ERROR", Code: code, Message: message}})
}

func NotFound(c *gin.Context, code, message string) {
	c.JSON(http.StatusNotFound, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "RESOURCE_ERROR", Code: code, Message: message}})
}

func Conflict(c *gin.Context, code, message string) {
	c.JSON(http.StatusConflict, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "CONFLICT_ERROR", Code: code, Message: message}})
}

func InternalServerError(c *gin.Context, code, message string) {
	c.JSON(http.StatusInternalServerError, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "INTERNAL_SERVER_ERROR", Code: code, Message: message}})
}

func NotImplemented(c *gin.Context, code, message string) {
	c.JSON(http.StatusNotImplemented, Response[any]{Success: false, Code: code, Error: &ErrorInfo{Type: "NOT_IMPLEMENTED", Code: code, Message: message}})
}
