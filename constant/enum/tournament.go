package enum

type TournamentStatus uint16

const (
	TournamentStatusUnKnown TournamentStatus = iota
	TournamentStatusUpComing
	TournamentStatusActive
	TournamentStatusInActive
)
