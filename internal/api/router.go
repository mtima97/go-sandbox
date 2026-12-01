package api

import (
	v1 "test/internal/api/handlers/v1"
	"test/internal/config"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Register(h v1.CVHandlerV1, c config.Cfg) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: c.AllowedOrigins,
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
