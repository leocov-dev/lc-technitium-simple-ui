package httpapi

import (
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"lc-technitium-simple-ui/internal/config"
	"lc-technitium-simple-ui/internal/technitium"
)

func RegisterRoutes(r *gin.Engine, cfg config.Config, client *technitium.Client) {
	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")

	h := &Handler{cfg: cfg, client: client}

	r.GET("/", h.index)
	r.GET("/healthz", h.healthz)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	api := r.Group("/api")
	api.GET("/status", h.getStatus)
	api.POST("/blocking/disable", h.disableBlocking)
	api.POST("/blocking/restore", h.restoreBlocking)
}
