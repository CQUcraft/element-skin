package model

type OfficialJoinPolicy struct {
	Enabled                bool  `json:"enabled"`
	RequireEnabledProvider bool  `json:"require_enabled_provider"`
	UpdatedAt              int64 `json:"updated_at"`
}
