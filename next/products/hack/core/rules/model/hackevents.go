package model

import (
	"time"
)

// EventMember is one row of event_members: who a person is in one event.
// DisplayName comes from their account, and only where a reader asked for it.
// Organiser is whether the person runs the event.
// Participant is whether the person takes part (approved or not).
// Approved is whether the person is in good standing: a participant once an
// organiser approved them (or no approval was needed); organisers and judges
// always.
// Judge is whether the person judges: a joined judge, or an organiser the
// event lists in organiser_judges.
// EventTeam is one row of event_teams.
type SignupQuestion struct {
	ID       string `json:"id"`
	Prompt   string `json:"prompt"`
	Required bool   `json:"required"`
}

type SignupAnswer struct {
	ID     string `json:"id"`
	Prompt string `json:"prompt"`
	Answer string `json:"answer"`
}

type TeamRequest struct {
	ID          string    `json:"id"`
	TeamID      string    `json:"team_id"`
	Team        string    `json:"team"`
	TeamName    string    `json:"team_name"`
	UserID      string    `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Kind        string    `json:"kind"`
	CreatedAt   time.Time `json:"created_at"`
}

type FillPlacement struct {
	Team    string       `json:"team"`
	Name    string       `json:"name"`
	New     bool         `json:"new"`
	Members []FillPerson `json:"members"`
}

type FillPerson struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
}

// FillSkippedTeam is a team with room the planner deliberately passed over.
type FillSkippedTeam struct {
	Team   string `json:"team"`
	Name   string `json:"name"`
	Reason string `json:"reason"` // currently always "locked"
}

// OtherOrganiser is one organiser of an event, besides whoever asked, as
// GET/POST .../leave shows them: successors (creator case) and
// organisers_staying (co_organiser case).
// FormerJudge is one event_former_judges row, for the judging dashboard.
