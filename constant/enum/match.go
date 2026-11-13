package enum

type MatchStatus uint16

const (
	MatchStatusUnKnown MatchStatus = iota
	MatchStatusUpComing
	MatchStatusDone
)
