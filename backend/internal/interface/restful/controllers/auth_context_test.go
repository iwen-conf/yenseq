package controllers

import (
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func setControllerAuthContext(ctx *gin.Context, userID, role string) {
	ctx.Set(middlewares.ContextUserIDKey, userID)
	if role != "" {
		ctx.Set(middlewares.ContextCurrentRoleKey, role)
	}
}
