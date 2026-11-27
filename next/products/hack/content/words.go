package content

// How the event page words its times, dates, counts and names: in the
// event's own time zone, with the short zone names people know.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"simplehost/products/hack/core/rules/hackevents"
)

func paras(s string) [][]string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"))
	if s == "" {
		return nil
	}
	var out [][]string
	for _, p := range strings.Split(s, "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, strings.Split(p, "\n"))
		}
	}
	return out
}

func eventLocation(zone string) (*time.Location, string) {
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "" {
		return time.UTC, "UTC"
	}
	return loc, zone
}

var numericZone = regexp.MustCompile(`^[+-]\d`)

// familiarZones are the short names Go's zone data lacks for zones the
// events use.
var familiarZones = map[string]string{"Asia/Jakarta": "WIB", "Asia/Pontianak": "WIB", "Asia/Makassar": "WITA", "Asia/Jayapura": "WIT",
	"Asia/Tokyo": "JST", "Asia/Seoul": "KST", "Asia/Singapore": "SGT", "Asia/Kolkata": "IST", "Asia/Calcutta": "IST"}

func zoneAbbr(t time.Time, zone string) string {
	abbr, offset := t.Zone()
	if abbr != "" && !numericZone.MatchString(abbr) {
		return abbr
	}
	if a, ok := familiarZones[zone]; ok {
		return a
	}
	if offset == 0 {
		return "GMT"
	}
	sign, mins := "+", offset/60
	if mins < 0 {
		sign, mins = "-", -mins
	}
	if mins%60 == 0 {
		return fmt.Sprintf("GMT%s%d", sign, mins/60)
	}
	return fmt.Sprintf("GMT%s%d:%02d", sign, mins/60, mins%60)
}

func dateRange(starts, ends time.Time, loc *time.Location) string {
	var a, b time.Time
	if !starts.IsZero() {
		a = starts.In(loc)
	}
	if !ends.IsZero() {
		b = ends.In(loc)
	}
	if a.IsZero() && b.IsZero() {
		return ""
	}
	aDay, bDay := a.IsZero() || hackevents.Midnight(a, loc), b.IsZero() || hackevents.Midnight(b, loc)
	if !aDay || !bDay {
		f := func(t time.Time, day bool) string {
			switch {
			case t.IsZero():
				return ""
			case day:
				return t.Format("Mon 2 Jan 2006")
			}
			return t.Format("Mon 2 Jan 2006, 3:04 pm")
		}
		x, y := f(a, aDay), f(b, bDay)
		if x == "" || y == "" {
			return x + y
		}
		return x + " – " + y
	}
	switch {
	case b.IsZero():
		return a.Format("2 January 2006")
	case a.IsZero():
		return b.Format("2 January 2006")
	case a.Year() == b.Year() && a.YearDay() == b.YearDay():
		return a.Format("2 January 2006")
	case a.Year() == b.Year() && a.Month() == b.Month():
		return fmt.Sprintf("%d–%d %s %d", a.Day(), b.Day(), a.Month(), a.Year())
	case a.Year() == b.Year():
		return fmt.Sprintf("%d %s–%d %s %d", a.Day(), a.Month(), b.Day(), b.Month(), a.Year())
	}
	return a.Format("2 January 2006") + "–" + b.Format("2 January 2006")
}

// scheduleViews sorts the rows by start, marks Now and Next, and words
// each row's time.
func scheduleViews(items []ScheduleItem, fixed []FixedRow, loc *time.Location, zone string, now time.Time) []scheduleView {
	rows := timedRows(items, fixed, loc)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].SortAt.Before(rows[j].SortAt) })
	ongoing, next := -1, -1
	for i, r := range rows {
		if r.AllDay {
			continue
		}
		if ongoing < 0 && r.HasEnd && !now.Before(r.Start) && now.Before(r.End) {
			ongoing = i
		}
		if now.Before(r.Start) && (next < 0 || r.Start.Before(rows[next].Start)) {
			next = i
		}
	}
	var out []scheduleView
	for i, r := range rows {
		v := scheduleView{Title: r.Title, Description: r.Desc, When: scheduleWhen(r, loc, zone), Fixed: r.Fixed}
		if i == ongoing {
			v.Status = "Now"
		} else if i == next {
			v.Status = "Next"
		}
		out = append(out, v)
	}
	return out
}

func scheduleWhen(r timedRow, loc *time.Location, zone string) string {
	s := r.Start.In(loc)
	switch {
	case r.AllDay:
		return s.Format("Mon 2 Jan")
	case !r.HasEnd:
		return s.Format("Mon 2 Jan, 3:04 pm") + " " + zoneAbbr(s, zone)
	}
	e := r.End.In(loc)
	if s.Year() == e.Year() && s.YearDay() == e.YearDay() {
		return s.Format("Mon 2 Jan, 3:04 pm") + "–" + e.Format("3:04 pm") + " " + zoneAbbr(e, zone)
	}
	return s.Format("Mon 2 Jan 3:04 pm") + " – " + e.Format("Mon 2 Jan 3:04 pm") + " " + zoneAbbr(e, zone)
}

func countdown(now, deadline time.Time) string {
	left := deadline.Sub(now)
	days, hours, minutes := int(left.Hours())/24, int(left.Hours())%24, int(left.Minutes())%60
	switch {
	case days > 0:
		return plural(days, "day") + " " + plural(hours, "hour") + " left"
	case hours > 0:
		return plural(hours, "hour") + " " + plural(minutes, "minute") + " left"
	case minutes > 0:
		return plural(minutes, "minute") + " left"
	}
	return "less than a minute left"
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// initials is the first letters of up to two words of name.
func initials(name string) string {
	var out []rune
	for _, f := range strings.Fields(name) {
		out = append(out, []rune(strings.ToUpper(string([]rune(f)[0])))...)
		if len(out) >= 2 {
			break
		}
	}
	return string(out)
}
