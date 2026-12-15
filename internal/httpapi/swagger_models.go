package httpapi

type ErrorPayloadDoc struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type ErrorResponseDoc struct {
	OK    bool            `json:"ok"`
	Error ErrorPayloadDoc `json:"error"`
}

type BlockingStatusDoc struct {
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

type StatusResponseDoc struct {
	OK   bool              `json:"ok"`
	Data BlockingStatusDoc `json:"data"`
}

type DisableRequestDoc struct {
	Minutes int `json:"minutes"`
}

type DisableResponseDataDoc struct {
	RequestedMinutes int                `json:"requested_minutes"`
	Status           *BlockingStatusDoc `json:"status" extensions:"x-nullable"`
}

type DisableResponseDoc struct {
	OK   bool                   `json:"ok"`
	Data DisableResponseDataDoc `json:"data"`
}

type RestoreResponseDataDoc struct {
	Restored bool               `json:"restored"`
	Status   *BlockingStatusDoc `json:"status" extensions:"x-nullable"`
}

type RestoreResponseDoc struct {
	OK   bool                   `json:"ok"`
	Data RestoreResponseDataDoc `json:"data"`
}

type HealthResponseDoc struct {
	OK      bool   `json:"ok"`
	Version string `json:"version"`
}
