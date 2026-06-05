package controllers

import (
	"cloudpsi-backend/internal/interface/restful/middlewares"
	"github.com/gin-gonic/gin"
)

func currentUserID(ctx *gin.Context) string {
	return ctx.GetString(middlewares.ContextUserIDKey)
}

func currentUserRole(ctx *gin.Context) string {
	return ctx.GetString(middlewares.ContextCurrentRoleKey)
}
