package routes

import "github.com/gin-gonic/gin"

func registerUserRoutes(router *gin.Engine, h Handlers) {
	users := router.Group("/users")
	{
		users.POST("", h.UserHandler.CreateUser)
		users.GET("", h.UserHandler.GetUsers)
	}
}
