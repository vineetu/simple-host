package model

import (
	"database/sql"
	"time"
)

type EventContent struct {
	Sponsors []byte
	FAQ      []byte
	Schedule []byte
}

type EventAnnouncement struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	EmailsSent int64     `json:"emails_sent"`
	// Pinned is true for the one announcement an organiser keeps at the top.
	Pinned bool `json:"pinned"`
	// BodyHTML is Body rendered for display (links, cards, bold, bullets),
	// filled by the service on reads; it is never stored.
	BodyHTML string `json:"body_html"`
}

// JudgeReminderDue is one judge of one event due a judging-close reminder now,
// at this offset, not yet claimed for this deadline.
// TeamMessage is one event_team_messages row.
type TeamMessage struct {
	ID, EventID, TeamID string
	SenderID            sql.NullString
	SenderName          string
	Body                string
	CreatedAt           time.Time
	FromTeam            bool // written by a member of the team to the organisers
}

type GalleryCard struct {
	ID, Slug, Name, Title, Tagline string
	Tools                          []string
	HasScreenshot                  bool
}

// Error is the one hack workflow refusal: Code is the wire code, and the
// transport takes its status from httpx.RefusalStatus.
// InboundGroup is one team's unread messages to one organiser: how many, the
// newest message's id and when it came.
