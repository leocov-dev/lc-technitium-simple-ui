package httpapi

import (
	"github.com/sirupsen/logrus"

	"lc-technitium-simple-ui/internal/config"
	"lc-technitium-simple-ui/internal/technitium"
)

type Handler struct {
	cfg    config.Config
	client *technitium.Client
	logger *logrus.Logger
}

type errorPayload struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details"`
}

type errorResponse struct {
	OK    bool         `json:"ok"`
	Error errorPayload `json:"error"`
}

type blockingStatus struct {
	BlockingEnabled      bool    `json:"blocking_enabled"`
	TemporaryDisableTill *string `json:"temporary_disable_till"`
	RemainingDisableSecs int64   `json:"remaining_disable_seconds"`
	BlockingType         string  `json:"blocking_type"`
	BlockListCount       int     `json:"block_list_count"`
	SourceServer         string  `json:"source_server"`
	RetrievedAt          string  `json:"retrieved_at"`
	MinDisableMinutes    int     `json:"min_disable_minutes"`
	MaxDisableMinutes    int     `json:"max_disable_minutes"`
	DisablePresetMinutes []int   `json:"disable_preset_minutes"`
}

type statusResponse struct {
	OK   bool           `json:"ok"`
	Data blockingStatus `json:"data"`
}

type disableRequest struct {
	Minutes int `json:"minutes" form:"minutes" binding:"required"`
}

type disableResponse struct {
	OK   bool `json:"ok"`
	Data struct {
		RequestedMinutes int             `json:"requested_minutes"`
		Status           *blockingStatus `json:"status"`
	} `json:"data"`
}

type restoreResponse struct {
	OK   bool `json:"ok"`
	Data struct {
		Restored bool            `json:"restored"`
		Status   *blockingStatus `json:"status"`
	} `json:"data"`
}
