package tools

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"strings"

	"simplehost/app"
	"simplehost/mcp"
)

// The organiser and judge in-chat screens (card 20): the committed bundles of
// the existing screens (built from the legacy screen files, kept in the root
// module under products/hack/mcp/apps), unchanged, with their hand-written
// adapters (hack-*-view.js) mapping each address a screen calls to the
// Simple Hack tool that does the same, and the bridge to the chat app. Each
// page is filled under a fresh script nonce on every read.

//go:embed screens
var screenFiles embed.FS

// Screens are the two in-chat screens.
var Screens = []mcp.Screen{
	{Name: "judge", Title: "Judge", Page: screenPage("hack-judge")},
	{Name: "organiser", Title: "Organiser", Page: screenPage("hack-organiser"), Clipboard: true},
}

// screen shows the last row added with the named in-chat screen.
func screen(name string) { rows[len(rows)-1].Screen = name }

func screenFile(name string) string {
	b, err := screenFiles.ReadFile("screens/" + name)
	if err != nil {
		panic("tools: screen file " + name)
	}
	return string(b)
}

// screenPage is a screen's HTML with its style, bridge, bundle and view
// inlined. The organiser bundle names the website's origin (__ORIGIN__).
// A nonce that cannot be made leaves the page empty rather than guessable.
func screenPage(id string) func(a *app.App) string {
	return func(a *app.App) string {
		buf := make([]byte, 18)
		if _, err := rand.Read(buf); err != nil {
			return ""
		}
		bundle := strings.ReplaceAll(screenFile(id+"-bundle.js"), "__ORIGIN__", "https://"+a.Config.AppDomain)
		return strings.NewReplacer("__NONCE__", base64.RawURLEncoding.EncodeToString(buf), "__STYLE__", screenFile(id+"-kit.css"),
			"__BRIDGE__", screenFile("bridge.js"), "__BUNDLE__", bundle, "__VIEW__", screenFile(id+"-view.js")).Replace(screenFile(id + ".html"))
	}
}
