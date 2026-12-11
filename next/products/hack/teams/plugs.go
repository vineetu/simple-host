package teams

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
)

// teams' plugs: the team facts, the two team settings of PATCH E, and what
// teams does when someone joins a team or leaves the event.
func init() {
	core.TeamRules.Provide("teams", func(ctx context.Context, _ *app.App, q db.Q, eventID string) (core.TeamRule, error) {
		return rules(ctx, q, eventID)
	})
	core.PendingRequests.Provide("teams", func(ctx context.Context, _ *app.App, q db.Q, person core.EventPerson) (int, error) {
		team, err := core.TeamOf(ctx, q, person.EventID, person.PersonID)
		if errors.Is(err, core.ErrTeamNotFound) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		var n int
		err = q.QueryRowContext(ctx, `SELECT count(*) FROM hack_team_requests WHERE team_id = $1 AND kind = 'request'`, team.ID).Scan(&n)
		return n, err
	})
	core.OpenTeams.Provide("teams", openTeams)
	core.Looking.Provide("teams", func(ctx context.Context, _ *app.App, q db.Q, eventID string) ([]core.LookingPerson, error) {
		rows, err := requests(ctx, q, eventID)
		out := []core.LookingPerson{}
		for _, rq := range rows {
			if rq.Kind == kindLooking {
				out = append(out, core.LookingPerson{PersonID: rq.PersonID, Intro: rq.Intro})
			}
		}
		return out, err
	})
	core.MaxTeamSize.Own("teams", func(_ core.Event, n int) (int, error) {
		if n < 1 || n > 100 {
			return 0, web.Refuse(http.StatusBadRequest, "bad_team_size", "Set a team size from 1 to 100.")
		}
		return n, nil
	}, func(ctx context.Context, tx *sql.Tx, ev core.Event, n int) error {
		return setRule(ctx, tx, ev.ID, colSize, n)
	}, func(ctx context.Context, q db.Q, eventID string) (int, error) {
		r, err := rules(ctx, q, eventID)
		return r.MaxTeamSize, err
	})
	core.TeamFinding.Own("teams", nil, func(ctx context.Context, tx *sql.Tx, ev core.Event, on bool) error {
		return setRule(ctx, tx, ev.ID, colFinding, on)
	}, func(ctx context.Context, q db.Q, eventID string) (bool, error) {
		r, err := rules(ctx, q, eventID)
		return r.TeamFinding, err
	})
	// Joining a team by any way clears the person's other requests and
	// their looking mark.
	core.TeamJoined.On("teams", func(ctx context.Context, _ *app.App, tx *sql.Tx, p core.TeamPerson) error {
		return clearPerson(ctx, tx, p.Event.ID, p.PersonID)
	})
	// Departing participants lose their platform grant at once. After the
	// deadline their name stays on the judged roster.
	core.MemberLeft.On("teams", func(ctx context.Context, a *app.App, tx *sql.Tx, l core.Leaving) error {
		if l.Role != core.Participant {
			return nil
		}
		t, err := core.TeamOf(ctx, tx, l.Event.ID, l.PersonID)
		if errors.Is(err, core.ErrTeamNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if t.PastDeadline(l.Event, core.Now()) {
			return core.KeepJudgedTeammate(ctx, a, tx, l.Event, t, l.PersonID)
		}
		_, err = core.LeaveTeam(ctx, a, tx, t, l.PersonID)
		return err
	})
}

// openTeams is the teams that take people now: not locked, not full, not
// past their deadline.
func openTeams(ctx context.Context, _ *app.App, q db.Q, eventID string) ([]core.OpenTeam, error) {
	ev, err := core.EventByID(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	r, err := rules(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	ts, err := core.Teams(ctx, q, eventID)
	if err != nil {
		return nil, err
	}
	out := []core.OpenTeam{}
	for _, t := range ts {
		ids, err := core.TeamMembers(ctx, q, t.ID)
		if err != nil {
			return nil, err
		}
		if !t.Locked && len(ids) < r.MaxTeamSize && !frozen(ev, t) {
			out = append(out, core.OpenTeam{TeamID: t.ID, Members: len(ids), Room: r.MaxTeamSize - len(ids)})
		}
	}
	return out, nil
}
