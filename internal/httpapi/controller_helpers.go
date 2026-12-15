package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"lc-technitium-simple-ui/internal/technitium"
)

func (h *Handler) toBlockingStatus(s technitium.Settings, now time.Time) blockingStatus {
	var till *string
	var remaining int64
	if s.TemporaryDisableBlockingTill != nil {
		t := s.TemporaryDisableBlockingTill.UTC().Format(time.RFC3339)
		till = &t
		if s.TemporaryDisableBlockingTill.After(now) {
			remaining = int64(s.TemporaryDisableBlockingTill.Sub(now).Seconds())
		}
	}

	return blockingStatus{
		BlockingEnabled:      s.EnableBlocking,
		TemporaryDisableTill: till,
		RemainingDisableSecs: remaining,
		BlockingType:         s.BlockingType,
		BlockListCount:       s.BlockListCount,
		SourceServer:         s.Server,
		RetrievedAt:          now.Format(time.RFC3339),
		MinDisableMinutes:    h.cfg.MinDisableMinutes,
		MaxDisableMinutes:    h.cfg.MaxDisableMinutes,
		DisablePresetMinutes: h.cfg.DisablePresets,
	}
}

func (h *Handler) writeUpstreamError(c *gin.Context, err error) {
	h.logUpstreamError(c, err)

	var upErr *technitium.UpstreamError
	if !errors.As(err, &upErr) {
		h.writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", nil)
		return
	}

	switch upErr.Code {
	case "UPSTREAM_INVALID_TOKEN":
		h.writeError(c, http.StatusUnauthorized, upErr.Code, upErr.Message, nil)
	case "UPSTREAM_TIMEOUT":
		h.writeError(c, http.StatusGatewayTimeout, upErr.Code, upErr.Message, nil)
	case "UPSTREAM_ERROR":
		h.writeError(c, http.StatusBadGateway, upErr.Code, upErr.Message, nil)
	default:
		h.writeError(c, http.StatusBadGateway, "UPSTREAM_ERROR", upErr.Message, nil)
	}
}

func (h *Handler) logUpstreamError(c *gin.Context, err error) {
	h.logger.WithError(err).WithFields(logrus.Fields{
		"method": c.Request.Method,
		"path":   c.Request.URL.Path,
	}).Warn("technitium request failed")
}

func (h *Handler) writeError(c *gin.Context, status int, code, message string, details interface{}) {
	c.JSON(status, errorResponse{
		OK: false,
		Error: errorPayload{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
