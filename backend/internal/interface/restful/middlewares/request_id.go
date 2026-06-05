package middlewares

import (
	"cloudpsi-backend/internal/interface/restful/dto/responses"
	"github.com/gin-gonic/gin"
)

func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		responses.EnsureRequestID(ctx)
		ctx.Next()
	}
}
