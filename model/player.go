package model

type Player struct {
	ID           uint64 `json:"id"`
	TournamentID uint64 `json:"tournament_id"`
	Name         string `json:"name"`
	Nickname     string `json:"nickname"`
	JerseyNumber uint8  `json:"jersey_number"`
	Audit
}
