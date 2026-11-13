package model

import (
	"time"

	"github.com/nugrohoac/volley-tournament-backend/constant/enum"
)

type Match struct {
	ID                uint64           `json:"id"`
	TournamentID      uint64           `json:"tournament_id"`
	FirstTeamID       uint64           `json:"first_team_id"`
	FirstTeam         Team             `json:"first_team"`
	SecondTeamID      uint64           `json:"second_team_id"`
	SecondTeam        Team             `json:"second_team"`
	WinnerTeamID      uint64           `json:"winner_team_id"`
	WinnerTeam        Team             `json:"winner_team"`
	MatchNumber       uint8            `json:"match_number"`
	RoundName         string           `json:"round_name"`
	RefereeName       string           `json:"referee_name"`
	ScheduleAt        time.Time        `json:"schedule_at"`
	BestOfSets        uint8            `json:"best_of_sets"`
	FirstTeamSetsWon  uint8            `json:"first_team_sets_won"`
	SecondTeamSetsWon uint8            `json:"second_team_sets_won"`
	Status            enum.MatchStatus `json:"status"`
	Audit
}

type MatchFilter struct {
	TournamentID uint64
	Date         time.Time
}
