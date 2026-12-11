package results

// The organisers' three exports (card 17), nothing else: all entries as a
// zip (per team its card as text, its screenshot and its site's files, plus
// one sheet of every entry), the results with every judge's points, and the
// people. Organisers only; they hold emails, so they are private. In an AI
// app a tool gets a short-lived link instead of the zip.

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"simplehost/core/db"
	"simplehost/core/web"
	"simplehost/ops/export"
	"simplehost/products/hack/core"
)

const (
	fileEntries = "entries.zip"
	fileResults = "results.csv"
	filePeople  = "people.csv"
	linkLife    = 15 * time.Minute
	linkLabel   = "hack-export"
)

var (
	errNoFile   = web.Refuse(http.StatusNotFound, "no_such_export", "Choose entries.zip, results.csv or people.csv.")
	errBadLink  = web.Refuse(http.StatusNotFound, "link_expired", "This download link has expired. Ask for a new one.")
	contentType = map[string]string{fileEntries: "application/zip", fileResults: "text/csv; charset=utf-8", filePeople: "text/csv; charset=utf-8"}
)

// GET E/export/<file>: an organiser downloads the file.
func (h *handler) export(file string) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
		if err != nil {
			return err
		}
		return h.serve(w, r.Context(), x.Event, file)
	}
}

// serve writes the event's file as a download.
func (h *handler) serve(w http.ResponseWriter, ctx context.Context, ev core.Event, file string) error {
	w.Header().Set("Content-Type", contentType[file])
	w.Header().Set("Content-Disposition", `attachment; filename="`+ev.Slug+"-"+file+`"`)
	w.Header().Set("Cache-Control", "no-store")
	switch file {
	case fileEntries:
		return h.entries(ctx, w, ev)
	case fileResults:
		return h.resultsSheet(ctx, w, ev)
	}
	return h.people(ctx, w, ev)
}

// POST E/export/<file>/link: a short-lived link to the file, for AI apps.
// It is sealed: it names the event, the file and the organiser, and stops
// working after linkLife, or as soon as they stop being an organiser.
func (h *handler) link(w http.ResponseWriter, r *http.Request) error {
	x, err := core.Caller(h.a, r, r.PathValue("slug"), false, core.Organiser)
	if err != nil {
		return err
	}
	file := r.PathValue("file")
	if contentType[file] == "" {
		return errNoFile
	}
	until := core.Now().Add(linkLife)
	sealed, err := h.a.Sites.Seal(linkLabel, strings.Join([]string{x.Event.ID, file, x.PersonID, strconv.FormatInt(until.Unix(), 10)}, "|"))
	if err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]any{"url": core.Origin(h.a) + "/v1/hack/archive?t=" + base64.RawURLEncoding.EncodeToString(sealed),
		"name": x.Event.Slug + "-" + file, "expires_at": until.UTC().Format(time.RFC3339)})
	return nil
}

// GET /v1/hack/archive?t=<link>: serves a link's file.
func (h *handler) archive(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sealed, err := base64.RawURLEncoding.DecodeString(r.URL.Query().Get("t"))
	if err != nil {
		return errBadLink
	}
	opened, err := h.a.Sites.Open(linkLabel, sealed)
	if err != nil {
		return errBadLink
	}
	part := strings.Split(opened, "|")
	if len(part) != 4 {
		return errBadLink
	}
	until, err := strconv.ParseInt(part[3], 10, 64)
	if err != nil || core.Now().Unix() > until || contentType[part[1]] == "" {
		return errBadLink
	}
	ev, err := core.EventByID(ctx, h.a.DB, part[0])
	if err != nil {
		return errBadLink
	}
	org, err := core.IsOrganiser(ctx, h.a.DB, ev.ID, part[2])
	if err != nil {
		return err
	}
	if !org {
		p, err := h.a.People.Get(ctx, part[2])
		if err != nil || !p.Operator {
			return errBadLink
		}
	}
	return h.serve(w, ctx, ev, part[1])
}

// cell keeps a spreadsheet from reading text as a formula.
func cell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func writeSheet(w io.Writer, rows [][]string) error {
	c := csv.NewWriter(w)
	for _, r := range rows {
		for i := range r {
			r[i] = cell(r[i])
		}
		c.Write(r)
	}
	c.Flush()
	return c.Error()
}

func num(f *float64) string {
	if f == nil {
		return ""
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

func place(p *int) string {
	if p == nil {
		return ""
	}
	return strconv.Itoa(*p)
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return ""
}

// cardLines is an entry's summary card as text, label and value, in order.
func cardLines(t core.Team, e core.Entry, track string) [][2]string {
	var list []string
	json.Unmarshal([]byte(e.Fields["tools"]), &list) // entries keeps them as a JSON list
	tools := strings.Join(list, ", ")
	return [][2]string{{"Team", t.Name}, {"Track", track}, {"Status", e.Status}, {"Project", e.Title}, {"The solution", e.OneLine},
		{"The problem", e.Fields["problem"]}, {"Who it's for", e.Fields["audience"]}, {"Tools and AI", tools},
		{"What works today", e.Fields["maturity"]}, {"Description", e.Fields["description"]}, {"Website", e.Evidence["site"]},
		{"Video", e.Evidence["video_url"]}, {"Code", e.Evidence["code_url"]}}
}

// entries writes the all-entries zip: entries.csv, then one folder per
// team (its address name) with card.txt, its screenshot, and site/ with
// the site's published files only (decision 3): never its saved data or its
// visitors' uploads.
func (h *handler) entries(ctx context.Context, w io.Writer, ev core.Event) error {
	teams, err := core.Teams(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	cards, err := core.Cards.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	byTeam := map[string]core.Entry{}
	for _, e := range cards {
		byTeam[e.TeamID] = e
	}
	names, err := trackNames(ctx, h, ev.ID)
	if err != nil {
		return err
	}
	z := zip.NewWriter(w)
	sheet := [][]string{}
	for i, t := range teams {
		lines := cardLines(t, byTeam[t.ID], names[t.Track])
		if i == 0 {
			head := []string{"Team address"}
			for _, l := range lines {
				head = append(head, l[0])
			}
			sheet = append(sheet, head)
		}
		line := []string{t.Slug}
		var text strings.Builder
		for _, l := range lines {
			line = append(line, l[1])
			fmt.Fprintf(&text, "%s: %s\n", l[0], l[1])
		}
		sheet = append(sheet, line)
		f, err := z.Create(t.Slug + "/card.txt")
		if err == nil {
			_, err = io.WriteString(f, text.String())
		}
		if err != nil {
			return err
		}
		shot, mime, err := screenshotOf(ctx, h.a, h.a.DB, t.ID)
		if err != nil {
			return err
		}
		if shot != nil {
			ext := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp"}[mime]
			f, err := z.Create(t.Slug + "/screenshot" + ext)
			if err == nil {
				_, err = f.Write(shot)
			}
			if err != nil {
				return err
			}
		}
		site, err := core.TeamSite(ctx, h.a, t)
		if err != nil {
			return err
		}
		if site != nil {
			if err := export.WriteSiteFiles(h.a, export.ZipPut(z), t.Slug+"/site/", site.ID, site.LiveVersion); err != nil {
				return err
			}
		}
	}
	f, err := z.Create("entries.csv")
	if err == nil {
		err = writeSheet(f, sheet)
	}
	if err != nil {
		return err
	}
	return z.Close()
}

func trackNames(ctx context.Context, h *handler, eventID string) (map[string]string, error) {
	tracks, err := core.Tracks.Get(ctx, h.a, h.a.DB, eventID)
	out := map[string]string{}
	for _, t := range tracks {
		out[t.Slug] = t.Name
	}
	return out, err
}

// resultsSheet writes the results: the published standings (the live ones
// before publishing), one line per team and judge, with that judge's
// points per criterion.
func (h *handler) resultsSheet(ctx context.Context, w io.Writer, ev core.Event) error {
	s, err := setupOf(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	rows := s.Snapshot.Rows
	if !s.published() {
		if rows, err = standings(ctx, h.a, h.a.DB, ev, nil); err != nil {
			return err
		}
	}
	votes, err := voteCounts(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	rubric, err := core.Rubric.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	points, err := pointsOf(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	total := "Total (out of 100)"
	if len(rows) > 0 && rows[0].DecidingMode == "normalised" {
		total = "Total (100-point scale)"
	}
	head := []string{"Place", "Team", "Track", total, "Raw total (out of 100)", "Evened-out total (100-point scale)", "Track place", "Track winner", "People's choice votes", "Judge"}
	for _, c := range rubric {
		head = append(head, c.Name)
	}
	sheet := [][]string{head}
	names := map[string]string{}
	for _, r := range rows {
		track := ""
		if r.Track != nil {
			track = r.Track.Name
		}
		base := []string{place(r.Rank), r.TeamName, track, num(r.Total), num(r.RawTotal), num(r.NormalisedTotal), place(r.TrackRank),
			yes(r.TrackWinner), strconv.Itoa(votes[r.TeamID])}
		judged := false
		for _, p := range points {
			if p.TeamID != r.TeamID {
				continue
			}
			if _, ok := names[p.JudgeID]; !ok {
				person, _ := h.a.People.Get(ctx, p.JudgeID) // a judge gone has no name
				names[p.JudgeID] = person.DisplayName
			}
			line := append(append([]string{}, base...), names[p.JudgeID])
			for _, c := range rubric {
				v, ok := p.Points[c.ID]
				line = append(line, map[bool]string{true: strconv.Itoa(v)}[ok])
			}
			sheet, judged = append(sheet, line), true
		}
		if !judged {
			sheet = append(sheet, base)
		}
	}
	return writeSheet(w, sheet)
}

// people writes the people: organisers, then participants and judges,
// with their team and their sign-up answers (one column per question).
func (h *handler) people(ctx context.Context, w io.Writer, ev core.Event) error {
	sign, err := core.SignupOf.Get(ctx, h.a, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	head := []string{"Name", "Email", "Role", "Status", "Team"}
	for _, q := range sign.Questions {
		head = append(head, q.Prompt)
	}
	sheet := [][]string{head}
	organisers, err := core.Organisers(ctx, h.a.DB, ev.ID)
	if err != nil {
		return err
	}
	for _, id := range organisers {
		p, _ := h.a.People.Get(ctx, id) // a person gone has no name
		sheet = append(sheet, []string{p.DisplayName, p.Email, core.Organiser, core.StatusIn, ""})
	}
	members, err := core.Members(ctx, h.a.DB, ev.ID, "")
	if err != nil {
		return err
	}
	for _, m := range members {
		p, _ := h.a.People.Get(ctx, m.PersonID)
		team, err := teamName(ctx, h.a.DB, ev, m.PersonID)
		if err != nil {
			return err
		}
		answers, err := core.Answers.Get(ctx, h.a, h.a.DB, core.EventPerson{EventID: ev.ID, PersonID: m.PersonID})
		if err != nil {
			return err
		}
		line := []string{p.DisplayName, p.Email, m.Role, m.Status, team}
		for _, q := range sign.Questions {
			a := ""
			for _, ans := range answers {
				if ans.ID == q.ID {
					a = ans.Answer
				}
			}
			line = append(line, a)
		}
		sheet = append(sheet, line)
	}
	return writeSheet(w, sheet)
}

func teamName(ctx context.Context, q db.Q, ev core.Event, personID string) (string, error) {
	t, err := core.TeamOf(ctx, q, ev.ID, personID)
	if errors.Is(err, core.ErrTeamNotFound) {
		return "", nil
	}
	return t.Name, err
}
