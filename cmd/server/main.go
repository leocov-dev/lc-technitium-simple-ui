package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	_ "lc-technitium-simple-ui/internal/swaggerdocs"

	"lc-technitium-simple-ui/internal/buildinfo"
	"lc-technitium-simple-ui/internal/config"
	"lc-technitium-simple-ui/internal/httpapi"
	"lc-technitium-simple-ui/internal/logging"
	"lc-technitium-simple-ui/internal/technitium"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		logrus.WithError(err).Fatal("config error")
	}

	logger, err := logging.New(cfg.LogLevel)
	if err != nil {
		logrus.WithError(err).Fatal("logger init error")
	}

	client := technitium.New(cfg.TechnitiumBaseURL, cfg.TechnitiumToken, cfg.TechnitiumTimeout)

	r := gin.New()
	r.Use(logging.GinLogger(logger))
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logger.WithFields(logrus.Fields{
			"panic":  recovered,
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
		}).Error("panic recovered")
		c.AbortWithStatus(http.StatusInternalServerError)
	}))

	httpapi.RegisterRoutes(r, cfg, client)

	logger.WithFields(logrus.Fields{
		"listen_addr": cfg.ListenAddr,
		"version":     buildinfo.VersionTag,
	}).Info("server starting")
	if err := r.Run(cfg.ListenAddr); err != nil {
		logger.WithError(err).Fatal("server error")
	}
}
