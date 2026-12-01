package api

import (
	v1 "test/internal/api/handlers/v1"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Register(h v1.CVHandlerV1, allowedOrigins []string) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{"GET", "OPTIONS"},
		AllowHeaders: []string{"Accept", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	group := r.Group("/api/v1")
	{
		group.GET("/profile", h.GetCV)
	}

	r.NoRoute(h.Default)

	return r
}
