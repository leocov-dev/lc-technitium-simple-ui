package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// rejectCrossOrigin stops other websites from changing the blocking state through
// a visitor's browser. Non-browser clients are unaffected.
func (h *Handler) rejectCrossOrigin() gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			h.writeError(c, http.StatusForbidden, "CROSS_ORIGIN_REJECTED", "cross-origin request rejected", nil)
			c.Abort()
		}
	}
}
