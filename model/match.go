package model

import (
	"time"

	"github.com/nugrohoac/volley-tournament-backend/constant/enum"
)

type Match struct {
	ID                uint64           `json:"id,omitempty"`
	TournamentID      uint64           `json:"tournament_id,omitempty"`
	FirstTeamID       uint64           `json:"first_team_id,omitempty"`
	FirstTeam         Team             `json:"first_team,omitempty"`
	SecondTeamID      uint64           `json:"second_team_id,omitempty"`
	SecondTeam        Team             `json:"second_team,omitempty"`
	MatchNumber       uint8            `json:"match_number,omitempty"`
	RoundName         string           `json:"round_name,omitempty"`
	RefereeName       string           `json:"referee_name,omitempty"`
	ScheduleAt        time.Time        `json:"schedule_at,omitempty"`
	BestOfSets        uint8            `json:"best_of_sets,omitempty"`
	FirstTeamSetsWon  uint8            `json:"first_team_sets_won,omitempty"`
	SecondTeamSetsWon uint8            `json:"second_team_sets_won,omitempty"`
	Status            enum.MatchStatus `json:"status,omitempty"`
	Audit
}

type MatchListResponse struct {
	Matches []*Match `json:"matches"`
}

type MatchFilter struct {
	TournamentID uint64
	Date         time.Time
}
