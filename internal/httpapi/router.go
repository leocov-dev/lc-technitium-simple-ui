package httpapi

import (
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"lc-technitium-simple-ui/internal/config"
	"lc-technitium-simple-ui/internal/technitium"
)

func RegisterRoutes(r *gin.Engine, cfg config.Config, client *technitium.Client, logger *logrus.Logger) {
	r.SetHTMLTemplate(templates)

	staticSub, _ := fs.Sub(staticFS, "static")
	r.StaticFS("/static", http.FS(staticSub))

	h := &Handler{cfg: cfg, client: client, logger: logger}

	r.GET("/", h.index)
	r.GET("/healthz", h.healthz)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	api := r.Group("/api", h.rejectCrossOrigin())
	api.GET("/status", h.getStatus)
	api.POST("/blocking/disable", h.disableBlocking)
	api.POST("/blocking/restore", h.restoreBlocking)
}
