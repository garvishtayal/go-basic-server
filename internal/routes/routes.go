package routes

import "github.com/gin-gonic/gin"

type Handlers struct {
	UserHandler interface {
		CreateUser(*gin.Context)
		GetUsers(*gin.Context)
	}
}

func Register(router *gin.Engine, h Handlers) {
	// system routes
	router.GET("/health", func(c *gin.Context) {
		c.String(200, "OK")
	})

	// domain routes
	registerUserRoutes(router, h)
}
