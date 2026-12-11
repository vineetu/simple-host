package core

// Every plug between Hack packages, by name (HK3 SPEC b1): the facts,
// settings and hooks of plug.go, with the types they carry, so a reader
// never imports the owner. The owner fills its plugs in its own plugs.go
// init (Provide, Own, On, named by its folder). Adding a need is one line
// here and the owner's line in its init.

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"simplehost/app"
	"simplehost/products/hack/core/rules/hackentries"
	"simplehost/products/hack/core/rules/model"
)

// Keys of facts about more than one thing.
type (
	// EventPerson is a person in an event.
	EventPerson struct{ EventID, PersonID string }
)

// content's facts.
type (
	// Track is one of the event's tracks, in order.
	Track = model.EventTrack
	// Look is how the event shows itself in lists and on its pages.
	Look struct {
		Theme, AccentColor string // as chosen ("" for automatic and classic)
		Color              string // the accent as a colour
		HasIcon            bool
		IconType           string // the icon's media type ("" for none): the Look screen offers Remove by it
		IconVersion        string // changes when the icon does (for ?v=)
	}
	// PageFilled is which optional parts of the event page are filled (the
	// checklist reads them).
	PageFilled struct{ About, Schedule, Prizes, FAQ, Sponsors bool }
	// Cue is a schedule row whose time has come and that asks for a move
	// (R3): Home's next step names it ("Kickoff is now. Start building?").
	// Key is a fixed row's key, or "row" for the organisers' own.
	Cue struct {
		Key     string `json:"key"`
		Title   string `json:"title"`
		StartAt string `json:"start_at"`
		Now     bool   `json:"now"`
	}
)

// people's facts.
type (
	// Signup is the event's sign-up settings and links.
	Signup struct {
		Questions           []model.SignupQuestion
		Approval            bool // join-link sign-ups wait for an organiser
		AcceptNewPeople     bool // sign-up works in Sign-up open and Building
		Listed              bool // in Find a hackathon, and public sign-up is on (R1)
		JoinCode, JudgeCode string
	}
)

// teams' facts.
type (
	// TeamRule is the event's team settings.
	TeamRule struct {
		MaxTeamSize int // 0: no limit
		TeamFinding bool
	}
	// OpenTeam is a team that takes people: not locked, not full.
	OpenTeam struct {
		TeamID        string
		Members, Room int
	}
	// LookingPerson is a person marked "looking for a team", with their intro.
	LookingPerson struct{ PersonID, Intro string }
)

// sites' facts.
type (
	// SiteState is a team site as entries and results show it.
	SiteState struct {
		Exists      bool
		Name        string // the platform site's name (the team's slug)
		Address     string
		LiveVersion int
		Frozen      bool
		TakenDown   bool
		Reason      string // the organiser's reason when taken down
	}
)

// entries' facts. Status is one of Ready, Missing, Incomplete, Excluded.
type (
	// Entry is a team's summary card and what is missing from it.
	Entry struct {
		TeamID                string
		Title, OneLine, Track string
		Fields                map[string]string // the card's fields by name
		Evidence              map[string]string // video, code, ... by name: its link
		HasScreenshot         bool
		Complete              bool
		SubmittedAt           sql.NullTime
		Status                string
		Missing               []string          // required items not there
		Rules                 map[string]string // the event's entry rules: each item required, optional, one_of or off
		Excluded              bool
	}
)

// Shot is a team's screenshot and its type (Data nil when none).
type Shot struct {
	Data []byte
	Type string
}

// The entry statuses (card 7).
const (
	EntryReady      = "ready"
	EntryMissing    = "missing"
	EntryIncomplete = "incomplete"
	EntryExcluded   = "excluded"
)

// judging's facts.
type (
	// Standing is one team's line of the live ranking (results' input).
	Standing = hackentries.TeamResult[model.EventTrack]
	// JudgeWork is what one judge has to do: the teams they score now,
	// how many they scored, how many are left.
	JudgeWork struct {
		Teams        []string
		Scored, Left int
	}
	// Score is one judge's points by criterion id and comment for a team,
	// for a score that counts (results' comments and results sheet).
	Score struct {
		JudgeID, TeamID string
		Points          map[string]int
		Comment         string
	}
	// Progress is the event's judging progress: scores done and expected,
	// and per team how many judges scored it.
	Progress struct {
		Done, Expected int
		ByTeam         map[string]int
	}
)

// results' facts.
type (
	// Published is the event's published results.
	Published struct {
		Done     bool
		At       time.Time
		Snapshot json.RawMessage
	}
	// ResultsView is what the public sees of the results.
	ResultsView struct {
		FullRanking, ShowTotals, EntriesPublic bool
	}
)

// messages' facts.
type (
	// Announcement is one of the event's announcements, the pinned first.
	Announcement struct {
		ID, Title, Text string
		Pinned          bool
		At              time.Time
	}
)

// Facts, by owner.
var (
	// content
	Tracks      = newFact[string, []Track]("tracks", "content") // event id, in order
	EventLook   = newFact[string, Look]("event look", "content")
	WebsiteMode = newFact[string, string]("website mode", "content") // builtin or custom
	PageReady   = newFact[string, PageFilled]("page filled", "content")
	DueCues     = newFact[string, map[string]Cue]("due schedule cues", "content") // event id: move -> its latest due row

	// people
	OrganiserNames = newFact[string, string]("organiser display names", "people")
	SignupOf       = newFact[string, Signup]("sign-up", "people")
	Waiting        = newFact[string, int]("waiting applications", "people")                  // event id: how many wait
	Answers        = newFact[EventPerson, []model.SignupAnswer]("sign-up answers", "people") // a person's answers

	// teams
	PendingRequests = newFact[EventPerson, int]("pending team requests", "teams")
	TeamRules       = newFact[string, TeamRule]("team rules", "teams")
	OpenTeams       = newFact[string, []OpenTeam]("open teams", "teams")
	Looking         = newFact[string, []LookingPerson]("people looking", "teams")

	// sites
	TeamSiteState = newFact[string, SiteState]("team site state", "sites") // team id

	// entries
	EntryRules    = newFact[string, map[string]string]("entry rules", "entries")    // event id
	EntryOf       = newFact[string, Entry]("entry of team", "entries")              // team id
	EntryStatuses = newFact[string, map[string]string]("entry statuses", "entries") // event id: team id -> status
	Judgeable     = newFact[string, []string]("judgeable teams", "entries")         // past their deadline (or Judging on) and not excluded
	Cards         = newFact[string, []Entry]("cards", "entries")                    // every entry of the event, for judges, results, the page
	Screenshot    = newFact[string, Shot]("screenshot", "entries")                  // team id (results' entries zip)

	// judging
	Rubric          = newFact[string, []model.RubricCriterion]("rubric", "judging")
	Standings       = newFact[string, []Standing]("standings", "judging")
	JudgeWorkOf     = newFact[EventPerson, JudgeWork]("judge work", "judging")
	JudgingProgress = newFact[string, Progress]("judging progress", "judging")
	JudgingClosesAt = newFact[string, sql.NullTime]("judging closes at", "judging")
	JudgingReady    = newFact[string, bool]("judging ready", "judging") // a rubric and at least one judge
	Scores          = newFact[string, []Score]("scores", "judging")     // event id: the scores that count

	// results
	PublishedOf   = newFact[string, Published]("published results", "results")
	PeoplesChoice = newFact[string, bool]("people's choice on", "results") // event id: the event page's vote card
	ResultsShown  = newFact[string, ResultsView]("results view", "results")

	// messages
	AnnouncementEmailCount = newFact[string, int]("announcement email count", "messages")
	Announcements          = newFact[string, []Announcement]("announcements", "messages")
	Unread                 = newFact[EventPerson, int]("unread", "messages") // announcements and team messages not seen

	// account
	EmailRecipients = newFact[[]string, []string]("email recipients", "account") // person ids with email updates on
)

// Settings: the PATCH E fields other packages own (GET E shows them too),
// under the JSON names the web app sends today. events checks its own
// fields first, then these in this order.
var (
	Theme         = newSetting[string]("theme", "content")
	AccentColor   = newSetting[string]("accent_color", "content")
	Tagline       = newSetting[string]("tagline", "content")
	About         = newSetting[string]("about", "content")
	RulesText     = newSetting[string]("rules", "content")
	Prizes        = newSetting[string]("prizes", "content")
	OverallPrizes = newSetting[[]string]("overall_prizes", "content")
	CocText       = newSetting[string]("coc_text", "content")

	Approval        = newSetting[bool]("approval_required", "people")
	AcceptNewPeople = newSetting[bool]("applications_open", "people")
	Listed          = newSetting[bool]("listed", "people")

	MaxTeamSize = newSetting[int]("team_size_max", "teams")
	TeamFinding = newSetting[bool]("team_finding", "teams")

	JudgingCloses = newSetting[*time.Time]("judging_ends_at", "judging")

	SubmissionsPublic = newSetting[bool]("submissions_public", "results")
)

// Hook payloads.
type (
	// StageMove is an event that moved stage (Event is after).
	StageMove struct {
		Event    Event
		From, To string
	}
	// DeadlineMove is a moved deadline: the event's (Team nil) or one
	// team's own; Before is the deadline it had.
	DeadlineMove struct {
		Event  Event
		Team   *Team
		Before sql.NullTime
	}
	// TeamPerson is a person who joined a team.
	TeamPerson struct {
		Event    Event
		Team     Team
		PersonID string
	}
	// TeamGone is a team about to be deleted.
	TeamGone struct {
		Event Event
		Team  Team
	}
	// Leaving is a person whose role in the event ends (they left, or were
	// removed): participant, judge or organiser.
	Leaving struct {
		Event          Event
		PersonID, Role string
	}
	// Decision is an organiser's decision on a waiting person.
	Decision struct {
		Event    Event
		PersonID string
		Approved bool
	}
)

// Hooks: the moments, who emits them, and who acts on them.
var (
	// StageChanged: core.MoveStage. core moves the publishing lock; messages
	// tells judges judging opened. (Judging reads the stage to lock scoring
	// at Results; it does not subscribe.)
	StageChanged = newHook[StageMove]("stage changed")
	// DeadlineMoved: core.SetDeadline (events) and core.SetTeamDeadline
	// (entries). core moves the publishing lock.
	DeadlineMoved = newHook[DeadlineMove]("deadline moved")
	// TeamJoined: core.JoinTeam. teams clears the person's other requests
	// and their looking mark.
	TeamJoined = newHook[TeamPerson]("team joined")
	// TeamLeft: core.revokeTeamMembership, when a platform team grant ends. sites
	// removes the webhooks the person added to the team's site.
	TeamLeft = newHook[TeamPerson]("team left")
	// TeamDeleted: core.DeleteTeam, before the team goes. sites bins the
	// team's site; its webhooks go.
	TeamDeleted = newHook[TeamGone]("team deleted")
	// MemberLeft: core.RemoveMember and core.RemoveOrganiser (people's leave
	// and removal, account's delete). teams takes the person off their team
	// before its deadline. A judge's scores stay (R5).
	MemberLeft = newHook[Leaving]("member left")
	// ApplicationDecided: people's decision. messages mails it.
	ApplicationDecided = newHook[Decision]("application decided")
)

// core's own subscribers: the team sites' publishing lock follows every
// stage move and moved deadline.
func init() {
	StageChanged.On("core", func(ctx context.Context, a *app.App, tx *sql.Tx, m StageMove) error {
		return SyncPublishLock(ctx, a, tx, m.Event, nil)
	})
	DeadlineMoved.On("core", func(ctx context.Context, a *app.App, tx *sql.Tx, m DeadlineMove) error {
		return SyncPublishLock(ctx, a, tx, m.Event, m.Team)
	})
}
