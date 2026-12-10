package model

import (
	"database/sql"
	"time"
)

type EventEntry struct {
	TeamID         string
	EventID        string
	Title          string
	Tagline        string
	Description    string
	VideoURL       string
	CodeURL        string
	Problem        string
	Audience       string
	Tools          []string
	Maturity       string
	HasScreenshot  bool
	ScreenshotType string
	UpdatedAt      time.Time
	SubmittedAt    sql.NullTime
	SubmittedBy    sql.NullString
	UpdatedByName  string
	ExcludedAt     sql.NullTime
	ExcludedByName string
	Exists         bool
}

type EventTrack struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Challenge string `json:"challenge"`
	Prize     string `json:"prize"`
}
