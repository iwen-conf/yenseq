package routes

import (
	"cloudpsi-backend/internal/interface/restful/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterFreightNotificationRoutes(r *gin.RouterGroup, c *controllers.Controllers) {
	freight := r.Group("/freight-records")
	freight.POST("", c.CreateFreightRecord)
	freight.GET("", c.ListFreightRecords)
	freight.GET("/summary", c.SummarizeFreightRecords)
	freight.GET("/:id", c.GetFreightRecord)
	freight.PATCH("/:id", c.UpdateFreightRecord)
	freight.POST("/:id/mark-paid", c.MarkFreightRecordPaid)
	freight.DELETE("/:id", c.DeleteFreightRecord)

	notifications := r.Group("/notifications")
	notifications.GET("", c.ListNotifications)
	notifications.GET("/unread-count", c.GetNotificationUnreadCount)
	notifications.GET("/subscribe-options", c.GetNotificationSubscribeOptions)
	notifications.POST("/mark-all-read", c.MarkAllNotificationsRead)
	notifications.POST("/:source_type/:source_id/read", c.MarkNotificationRead)
	notifications.POST("/:source_type/:source_id/dismiss", c.DismissNotification)
}
