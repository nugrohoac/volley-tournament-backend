package model

import (
	"time"

	"github.com/nugrohoac/volley-tournament-backend/constant/enum"
)

type Tournament struct {
	ID          uint64                `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Location    string                `json:"location"`
	StartDate   time.Time             `json:"start_date"`
	EndDate     time.Time             `json:"end_date"`
	Status      enum.TournamentStatus `json:"status"`
	Audit
}
