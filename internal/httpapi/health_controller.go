package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lc-technitium-simple-ui/internal/buildinfo"
)

// healthz godoc
// @Summary Health check
// @Description Returns service health and build version tag.
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponseDoc
// @Router /healthz [get]
func (h *Handler) healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"version": buildinfo.VersionTag,
	})
}
