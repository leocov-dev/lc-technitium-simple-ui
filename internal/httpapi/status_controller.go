package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// getStatus godoc
// @Summary Get blocking status
// @Description Returns current Technitium blocking state and preset configuration.
// @Tags blocking
// @Produce json
// @Success 200 {object} StatusResponseDoc
// @Failure 401 {object} ErrorResponseDoc
// @Failure 502 {object} ErrorResponseDoc
// @Failure 504 {object} ErrorResponseDoc
// @Failure 500 {object} ErrorResponseDoc
// @Router /api/status [get]
func (h *Handler) getStatus(c *gin.Context) {
	settings, err := h.client.GetSettings(c.Request.Context())
	if err != nil {
		h.writeUpstreamError(c, err)
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		OK:   true,
		Data: h.toBlockingStatus(settings, time.Now().UTC()),
	})
}
