package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// disableBlocking godoc
// @Summary Temporarily disable blocking
// @Description Disables Technitium blocking for the requested duration in minutes.
// @Tags blocking
// @Accept json
// @Produce json
// @Param request body DisableRequestDoc true "Disable request"
// @Success 200 {object} DisableResponseDoc
// @Failure 400 {object} ErrorResponseDoc
// @Failure 401 {object} ErrorResponseDoc
// @Failure 502 {object} ErrorResponseDoc
// @Failure 504 {object} ErrorResponseDoc
// @Failure 500 {object} ErrorResponseDoc
// @Router /api/blocking/disable [post]
func (h *Handler) disableBlocking(c *gin.Context) {
	var req disableRequest
	if err := c.ShouldBind(&req); err != nil {
		h.writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "minutes is required and must be an integer", gin.H{"field": "minutes"})
		return
	}
	if req.Minutes < h.cfg.MinDisableMinutes || req.Minutes > h.cfg.MaxDisableMinutes {
		h.writeError(c, http.StatusBadRequest, "VALIDATION_ERROR", "minutes out of allowed range", gin.H{
			"min": h.cfg.MinDisableMinutes,
			"max": h.cfg.MaxDisableMinutes,
		})
		return
	}

	if _, err := h.client.TemporaryDisableBlocking(c.Request.Context(), req.Minutes); err != nil {
		h.writeUpstreamError(c, err)
		return
	}

	settings, err := h.client.GetSettings(c.Request.Context())
	if err != nil {
		h.writeUpstreamError(c, err)
		return
	}

	resp := disableResponse{OK: true}
	resp.Data.RequestedMinutes = req.Minutes
	resp.Data.Status = h.toBlockingStatus(settings, time.Now().UTC())
	c.JSON(http.StatusOK, resp)
}

// restoreBlocking godoc
// @Summary Restore blocking now
// @Description Re-enables Technitium blocking immediately.
// @Tags blocking
// @Accept json
// @Produce json
// @Success 200 {object} RestoreResponseDoc
// @Failure 401 {object} ErrorResponseDoc
// @Failure 502 {object} ErrorResponseDoc
// @Failure 504 {object} ErrorResponseDoc
// @Failure 500 {object} ErrorResponseDoc
// @Router /api/blocking/restore [post]
func (h *Handler) restoreBlocking(c *gin.Context) {
	if _, err := h.client.TemporaryDisableBlocking(c.Request.Context(), 0); err != nil {
		h.writeUpstreamError(c, err)
		return
	}

	settings, err := h.client.GetSettings(c.Request.Context())
	if err != nil {
		h.writeUpstreamError(c, err)
		return
	}

	resp := restoreResponse{OK: true}
	resp.Data.Restored = true
	resp.Data.Status = h.toBlockingStatus(settings, time.Now().UTC())
	c.JSON(http.StatusOK, resp)
}
