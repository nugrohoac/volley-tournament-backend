package model

import "time"

type Audit struct {
	CreatedAt time.Time `json:"-"`
	CreatedBy string    `json:"-"`
	UpdatedAt time.Time `json:"-"`
	UpdatedBy string    `json:"-"`
}
