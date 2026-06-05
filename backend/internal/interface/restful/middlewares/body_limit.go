package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const uploadMultipartOverheadBytes = int64(1024 * 1024)

func UploadBodyLimit(maxFileBytes int64) gin.HandlerFunc {
	if maxFileBytes <= 0 {
		maxFileBytes = 10 * 1024 * 1024
	}
	maxBodyBytes := maxFileBytes + uploadMultipartOverheadBytes

	return func(ctx *gin.Context) {
		if ctx.Request != nil && ctx.Request.Body != nil {
			ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxBodyBytes)
		}
		ctx.Next()
	}
}
