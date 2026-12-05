package entries

// What a team sends: the card's text, checked field by field, and the
// screenshot, checked by its bytes.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"simplehost/core/web"
	"simplehost/products/hack/core/rules/hackevents"
)

// cardInput is a card change: nil leaves a field as it is.
type cardInput struct {
	Title       *string   `json:"title"`
	Tagline     *string   `json:"tagline"`
	Problem     *string   `json:"problem"`
	Audience    *string   `json:"audience"`
	Description *string   `json:"description"`
	VideoURL    *string   `json:"video_url"`
	CodeURL     *string   `json:"code_url"`
	Tools       *[]string `json:"tools"`
	Maturity    *string   `json:"maturity"`
	Track       *string   `json:"track"`
}

// readEntryChange accepts the website's flat card fields and an optional
// base64 screenshot, allowing room for both in the same JSON body.
func readEntryChange(w http.ResponseWriter, r *http.Request) (change, error) {
	var in struct {
		cardInput
		Screenshot string `json:"screenshot_base64"`
	}
	maxBody := (1 << 20) + base64.StdEncoding.EncodedLen(shotMax)
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, int64(maxBody))).Decode(&in); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return change{}, errShotSize
		}
		return change{}, web.Refuse(http.StatusBadRequest, "bad_json", "Send a JSON body that matches the documented fields.")
	}
	c, err := in.check()
	if err != nil || in.Screenshot == "" {
		return c, err
	}
	data, err := base64.StdEncoding.DecodeString(in.Screenshot)
	if err != nil {
		return c, web.Refuse(http.StatusBadRequest, "bad_image", "Send the screenshot as standard base64.")
	}
	c.screenshot, c.mime, err = checkImage(data)
	return c, err
}

// change is a checked card change.
type change struct {
	fields     map[string]string
	tools      *[]string
	track      *string
	screenshot []byte
	mime       string
}

type textField struct {
	name, words string
	line        bool
	max         int
	link        bool
	value       func(cardInput) *string
}

var textFields = []textField{
	{name: "title", words: "project name", line: true, max: 80, value: func(in cardInput) *string { return in.Title }},
	{name: "tagline", words: "solution", line: true, max: 160, value: func(in cardInput) *string { return in.Tagline }},
	{name: "problem", words: "problem", line: true, max: 140, value: func(in cardInput) *string { return in.Problem }},
	{name: "audience", words: "who it's for", line: true, max: 100, value: func(in cardInput) *string { return in.Audience }},
	{name: "description", words: "description", max: 5000, value: func(in cardInput) *string { return in.Description }},
	{name: "video_url", words: "video link", link: true, value: func(in cardInput) *string { return in.VideoURL }},
	{name: "code_url", words: "code link", link: true, value: func(in cardInput) *string { return in.CodeURL }},
	{name: "maturity", value: func(in cardInput) *string { return in.Maturity }},
}

var maturities = map[string]bool{"": true, "working": true, "partial": true, "concept": true}

// check checks a card change field by field.
func (in cardInput) check() (change, error) {
	c := change{fields: map[string]string{}}
	for _, f := range textFields {
		v := f.value(in)
		if v == nil {
			continue
		}
		s, err := f.clean(*v)
		if err != nil {
			return c, err
		}
		c.fields[f.name] = s
	}
	if in.Tools != nil {
		tools, err := cleanTools(*in.Tools)
		if err != nil {
			return c, err
		}
		c.tools = &tools
	}
	if in.Track != nil {
		track := strings.TrimSpace(*in.Track)
		c.track = &track
	}
	return c, nil
}

func (f textField) clean(s string) (string, error) {
	switch {
	case f.name == "maturity":
		if !maturities[s] {
			return "", web.Refuse(http.StatusBadRequest, "invalid_maturity", "Say what works today as working, partial or concept.")
		}
		return s, nil
	case f.link:
		s = strings.TrimSpace(s)
		if s == "" || utf8.RuneCountInString(s) <= 500 && !strings.ContainsFunc(s, spaceOrControl) && webLink(s) {
			return s, nil
		}
		return "", web.Refuse(http.StatusBadRequest, "invalid_url", "Give the "+f.words+" as a full http or https address, at most 500 characters.")
	}
	check := hackevents.Text
	if f.line {
		check = hackevents.Line
	}
	v, e := check(s, f.name, 0, f.max)
	if e != nil {
		how := "at most " + strconv.Itoa(f.max) + " characters"
		if f.line {
			how = "one line of " + how
		}
		return "", web.Refuse(http.StatusBadRequest, e.Code, "Keep the "+f.words+" to "+how+", in plain text.")
	}
	return v, nil
}

// cleanTools checks the tool names (at most 10, each one line of at most
// 30 characters) and drops repeats in any case.
func cleanTools(in []string) ([]string, error) {
	errTools := web.Refuse(http.StatusBadRequest, "invalid_tools", "List at most 10 tools, each one line of at most 30 characters.")
	if len(in) > 10 {
		return nil, errTools
	}
	out, seen := make([]string, 0, len(in)), map[string]bool{}
	for _, raw := range in {
		s, e := hackevents.Line(raw, "tools", 1, 30)
		if e != nil {
			return nil, errTools
		}
		if key := strings.ToLower(s); !seen[key] {
			seen[key] = true
			out = append(out, s)
		}
	}
	return out, nil
}

func spaceOrControl(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }

func webLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.User == nil && u.Host != ""
}

// The screenshot: at most 2 MB, a PNG, JPEG or WebP by its bytes, at most
// 8000 pixels on a side.
const (
	shotMax     = 2 << 20
	shotMaxSide = 8000
)

var (
	errShotSize = web.Refuse(http.StatusRequestEntityTooLarge, "image_too_large", "Use a screenshot of 2 MB or less.")
	errShotType = web.Refuse(http.StatusUnsupportedMediaType, "unsupported_image", "Use a PNG, JPEG or WebP screenshot, at most 8000 pixels on a side.")
)

func readImage(w http.ResponseWriter, r *http.Request) ([]byte, string, error) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, shotMax+1))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return nil, "", errShotSize
	}
	if err != nil {
		return nil, "", web.Refuse(http.StatusBadRequest, "bad_image", "Send the screenshot's bytes again.")
	}
	return checkImage(data)
}

// checkImage is data's type, when it is a screenshot Simple Hack keeps.
func checkImage(data []byte) ([]byte, string, error) {
	if len(data) > shotMax {
		return nil, "", errShotSize
	}
	mime, ok := imageType(data)
	if !ok {
		return nil, "", errShotType
	}
	wd, ht := 0, 0
	if mime == "image/webp" {
		wd, ht, ok = webpSize(data)
	} else if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		wd, ht = cfg.Width, cfg.Height
	} else {
		ok = false
	}
	if !ok || wd < 1 || ht < 1 || wd > shotMaxSide || ht > shotMaxSide {
		return nil, "", errShotType
	}
	return data, mime, nil
}

func imageType(b []byte) (string, bool) {
	switch {
	case len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "image/png", true
	case len(b) >= 3 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff:
		return "image/jpeg", true
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp", true
	}
	return "", false
}

// webpSize reads a WebP's canvas size from its first chunk (VP8X, VP8L or VP8).
func webpSize(b []byte) (w, h int, ok bool) {
	if len(b) < 30 {
		return 0, 0, false
	}
	switch string(b[12:16]) {
	case "VP8X":
		return 1 + (int(b[24]) | int(b[25])<<8 | int(b[26])<<16), 1 + (int(b[27]) | int(b[28])<<8 | int(b[29])<<16), true
	case "VP8L":
		if b[20] != 0x2f {
			return 0, 0, false
		}
		v := uint32(b[21]) | uint32(b[22])<<8 | uint32(b[23])<<16 | uint32(b[24])<<24
		return int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1, true
	case "VP8 ":
		if b[23] != 0x9d || b[24] != 0x01 || b[25] != 0x2a {
			return 0, 0, false
		}
		return int(uint16(b[26])|uint16(b[27])<<8) & 0x3fff, int(uint16(b[28])|uint16(b[29])<<8) & 0x3fff, true
	}
	return 0, 0, false
}
