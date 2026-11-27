package results

// The standings as results show them (card 13): judging's live ranking,
// the organiser's order for the tie groups they chose, the snapshot that
// publishing saves, and the public's view of it.

import (
	"context"
	"net/http"
	"sort"
	"time"

	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/rules/hackentries"
)

var errTieOrder = web.Refuse(http.StatusBadRequest, "bad_tie_order",
	"Give every team of a tie group you order its own place, or leave that group out to share the place.")

// row is one team's line of the standings.
type row struct {
	TeamID          string    `json:"team_id"`
	Team            string    `json:"team"` // the team's slug
	TeamName        string    `json:"team_name"`
	Rank            *int      `json:"rank"` // nil: no score, no place
	Tied            bool      `json:"tied"`
	TieDecider      string    `json:"tie_decider"` // score, criterion, unresolved (shares the place) or organiser
	Total           *float64  `json:"total"`
	RawTotal        *float64  `json:"raw_total"`
	NormalisedTotal *float64  `json:"normalised_total"`
	DecidingMode    string    `json:"deciding_mode"` // raw or normalised (even out)
	Track           *trackRef `json:"track"`
	TrackRank       *int      `json:"track_rank"`
	TrackWinner     bool      `json:"track_winner"`
	Prize           string    `json:"prize,omitempty"` // in the public view: the prize this place wins
}

type trackRef struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Prize string `json:"prize"`
}

// choice is one team's line of people's choice: most votes first, and
// equal votes share the place.
type choice struct {
	Team     string `json:"team"`
	TeamName string `json:"team_name"`
	Votes    int    `json:"votes"`
	Rank     int    `json:"rank"`
}

// snapshot is what publishing saves.
type snapshot struct {
	Rows          []row    `json:"rows"`
	PeoplesChoice []choice `json:"peoples_choice"` // nil when people's choice was off
}

// order is an organiser's order for one tie group's teams (today's
// rank_overrides: each team of a group they order, with its place).
type order struct {
	TeamID string `json:"team_id"`
	Rank   int    `json:"rank"`
}

// standings is the live ranking, with the organiser's order applied to
// the tie groups it names only: an untouched tie keeps its shared place.
func standings(ctx context.Context, a *app.App, q db.Q, ev core.Event, orders []order) ([]row, error) {
	live, err := core.Standings.Get(ctx, a, q, ev.ID)
	if err != nil {
		return nil, err
	}
	if len(orders) > 0 {
		trackIDs := map[string]string{}
		for _, s := range live {
			if s.Track != nil {
				trackIDs[s.TeamID] = s.Track.Slug
			}
		}
		var ov []hackentries.RankOverride
		for _, o := range orders {
			ov = append(ov, hackentries.RankOverride{TeamID: o.TeamID, Rank: o.Rank})
		}
		if hackentries.ApplyRankOverrides(live, ov, trackIDs) != nil {
			return nil, errTieOrder
		}
	}
	teams, err := core.Teams(ctx, q, ev.ID)
	if err != nil {
		return nil, err
	}
	slugs := map[string]string{}
	for _, t := range teams {
		slugs[t.ID] = t.Slug
	}
	out := []row{}
	for _, s := range live {
		r := row{TeamID: s.TeamID, Team: slugs[s.TeamID], TeamName: s.TeamName, Rank: s.Rank, Tied: s.Tied, TieDecider: s.TieDecider,
			Total: s.Total, RawTotal: s.RawTotal, NormalisedTotal: s.NormalisedTotal, DecidingMode: s.ScoreMode,
			TrackRank: s.TrackRank, TrackWinner: s.TrackWinner}
		if s.Rank == nil {
			r.TieDecider = ""
		}
		if s.Track != nil {
			r.Track = &trackRef{Slug: s.Track.Slug, Name: s.Track.Name, Prize: s.Track.Prize}
		}
		out = append(out, r)
	}
	return out, nil
}

// tieGroups is the live standings' tie groups: the teams sharing each place.
func tieGroups(rows []row) []map[string]any {
	by := map[int][]string{}
	for _, r := range rows {
		if r.Tied && r.Rank != nil {
			by[*r.Rank] = append(by[*r.Rank], r.TeamID)
		}
	}
	out := []map[string]any{}
	for rank, teams := range by {
		out = append(out, map[string]any{"rank": rank, "teams": teams})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["rank"].(int) < out[j]["rank"].(int) })
	return out
}

// peoplesChoice counts the votes for the teams on the ballot.
func peoplesChoice(ctx context.Context, a *app.App, q db.Q, ev core.Event) ([]choice, error) {
	counts, err := voteCounts(ctx, q, ev.ID)
	if err != nil {
		return nil, err
	}
	ballot, err := ballotTeams(ctx, a, q, ev)
	if err != nil {
		return nil, err
	}
	out := []choice{}
	for _, t := range ballot {
		if n := counts[t.ID]; n > 0 {
			out = append(out, choice{Team: t.Slug, TeamName: t.Name, Votes: n})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Votes > out[j].Votes })
	for i := range out {
		out[i].Rank = i + 1
		if i > 0 && out[i].Votes == out[i-1].Votes {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out, nil
}

// publicView is the published results as the public sees them: winners
// only (the places with an overall prize, at least first, and each track's
// winner) or the full ranking; totals or not; and people's choice.
func publicView(s setup, prizes []string) map[string]any {
	if !s.published() {
		return map[string]any{"published": false}
	}
	places := max(1, len(prizes))
	var ranked, winners, trackWinners []row
	for _, r := range s.Snapshot.Rows {
		if r.Rank == nil {
			continue
		}
		if !s.ShowTotals {
			r.Total, r.RawTotal, r.NormalisedTotal = nil, nil, nil
		}
		if *r.Rank <= len(prizes) {
			r.Prize = prizes[*r.Rank-1]
		}
		ranked = append(ranked, r)
		if *r.Rank <= places || r.TrackWinner {
			winners = append(winners, r)
		}
		if r.TrackWinner {
			trackWinners = append(trackWinners, r)
		}
	}
	out := map[string]any{"published": true, "published_at": s.PublishedAt.Time.UTC().Format(time.RFC3339),
		"full_ranking": s.FullRanking, "show_totals": s.ShowTotals, "track_winners": nonNil(trackWinners)}
	if s.FullRanking {
		out["ranking"] = nonNil(ranked)
	} else {
		out["winners"] = nonNil(winners)
	}
	if s.Snapshot.PeoplesChoice != nil {
		out["peoples_choice"] = s.Snapshot.PeoplesChoice
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
