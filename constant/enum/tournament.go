package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type TournamentStatus uint16

const (
	TournamentStatusUnKnown TournamentStatus = iota
	TournamentStatusUpComing
	TournamentStatusActive
	TournamentStatusInActive
)

var toStringTournamentStatus = map[TournamentStatus]string{
	TournamentStatusUnKnown:  "UNKNOWN",
	TournamentStatusUpComing: "UPCOMING",
	TournamentStatusActive:   "ACTIVE",
	TournamentStatusInActive: "INACTIVE",
}

var toEnumTournamentStatus = map[string]TournamentStatus{
	"UNKNOWN":  TournamentStatusUnKnown,
	"UPCOMING": TournamentStatusUpComing,
	"ACTIVE":   TournamentStatusActive,
	"INACTIVE": TournamentStatusInActive,
}

func parseTournamentStatus(s string) (TournamentStatus, error) {
	status, ok := toEnumTournamentStatus[strings.ToUpper(strings.TrimSpace(s))]
	if !ok {
		return TournamentStatusUnKnown, fmt.Errorf("invalid TournamentStatus: %q", s)
	}
	return status, nil
}

func (t TournamentStatus) String() string {
	if s, ok := toStringTournamentStatus[t]; ok {
		return s
	}
	return toStringTournamentStatus[TournamentStatusUnKnown]
}

//nolint:recvcheck // Scan requires pointer receiver, Value requires value receiver for database/sql
func (t *TournamentStatus) Scan(value interface{}) error {
	if value == nil {
		*t = TournamentStatusUnKnown
		return nil
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("unsupported type for TournamentStatus: %T", value)
	}

	parsed, err := parseTournamentStatus(strVal)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

func (t TournamentStatus) Value() (driver.Value, error) {
	return t.String(), nil
}

func (t TournamentStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.String())
}

func (t *TournamentStatus) UnmarshalJSON(data []byte) error {
	var strVal string
	if err := json.Unmarshal(data, &strVal); err != nil {
		return fmt.Errorf("TournamentStatus must be a string: %w", err)
	}

	parsed, err := parseTournamentStatus(strVal)
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}
