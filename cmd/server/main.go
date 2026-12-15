package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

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

	httpapi.RegisterRoutes(r, cfg, client, logger)

	logger.WithFields(logrus.Fields{
		"listen_addr": cfg.ListenAddr,
		"version":     buildinfo.VersionTag,
	}).Info("server starting")

	// A change makes two upstream calls, so responses need room for both timeouts.
	requestBudget := 2*cfg.TechnitiumTimeout + 5*time.Second
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10*time.Second + requestBudget,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.WithError(err).Fatal("server error")
		}
	case <-ctx.Done():
		stop()
		logger.Info("server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), requestBudget)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.WithError(err).Error("shutdown error")
		}
	}
}
