package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type MatchStatus uint16

const (
	MatchStatusUnKnown MatchStatus = iota
	MatchStatusUpComing
	MatchStatusDone
	MatchStatusInProgress
)

// String mengubah MatchStatus ke representasi string (digunakan untuk DB & JSON).
func (s MatchStatus) String() string {
	switch s {
	case MatchStatusUpComing:
		return "UPCOMING"
	case MatchStatusDone:
		return "DONE"
	case MatchStatusInProgress:
		return "IN_PROGRESS"
	default:
		return "UNKNOWN"
	}
}

// ParseMatchStatus mengonversi string menjadi MatchStatus (case-insensitive).
func ParseMatchStatus(str string) (MatchStatus, error) {
	switch strings.ToUpper(strings.TrimSpace(str)) {
	case "UPCOMING", "SCHEDULED":
		return MatchStatusUpComing, nil
	case "DONE", "COMPLETED":
		return MatchStatusDone, nil
	case "UNKNOWN", "":
		return MatchStatusUnKnown, nil
	default:
		return MatchStatusUnKnown, fmt.Errorf("invalid match status: %q", str)
	}
}

// Scan mengimplementasikan interface sql.Scanner untuk membaca data dari database.
func (s *MatchStatus) Scan(value interface{}) error {
	if value == nil {
		*s = MatchStatusUnKnown
		return nil
	}

	var str string
	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	default:
		return fmt.Errorf("cannot scan type %T into MatchStatus", value)
	}

	parsed, err := ParseMatchStatus(str)
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// Value mengimplementasikan interface driver.Valuer untuk menyimpan data ke database.
func (s MatchStatus) Value() (driver.Value, error) {
	return s.String(), nil
}

// MarshalJSON mengimplementasikan interface json.Marshaler.
func (s MatchStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON mengimplementasikan interface json.Unmarshaler.
func (s *MatchStatus) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*s = MatchStatusUnKnown
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return fmt.Errorf("MatchStatus should be a string, got %s: %w", string(data), err)
	}

	parsed, err := ParseMatchStatus(str)
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}
