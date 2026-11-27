package connector

import (
	"net"
	"net/url"
	"strings"
)

// validRedirect is the registration rule (RFC 8252, MCP authorization):
// https anywhere; http only on a loopback address, for an app on the
// person's own machine; or an app's own URL scheme (cursor://, vscode://,
// com.example.app:/), which only that installed app answers. No fragment, no
// credentials in the URL. An app without a secret is held to PKCE, which
// keeps a code sent to a shared or claimed scheme useless to anyone else.
// The old service's rule, as it was; apps registered before it are not
// checked again (authorize matches the registered address exactly).
func validRedirect(raw string) bool {
	if raw == "" || len(raw) > 2000 || strings.ContainsAny(raw, " \t\r\n#\\") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || u.Opaque != "" || u.User != nil || u.Fragment != "" {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Host != ""
	case "http":
		host := u.Hostname()
		if host == "localhost" {
			return true
		}
		ip := net.ParseIP(host)
		return ip != nil && ip.IsLoopback()
	}
	return validAppScheme(u)
}

// blockedRedirectSchemes are schemes a browser or the operating system
// handles itself (scripts, local files, other network protocols, settings
// and troubleshooting tools), so they are never an app's sign-in return.
var blockedRedirectSchemes = map[string]bool{
	"javascript": true, "vbscript": true, "data": true, "blob": true, "file": true,
	"filesystem": true, "about": true, "view-source": true, "resource": true,
	"chrome": true, "edge": true, "opera": true, "brave": true, "intent": true,
	"jar": true, "ftp": true, "ftps": true, "sftp": true, "ws": true, "wss": true,
	"ssh": true, "telnet": true, "smb": true, "nfs": true, "afp": true, "ldap": true,
	"mailto": true, "tel": true, "sms": true, "callto": true, "facetime": true,
	"search": true, "search-ms": true, "shell": true, "hcp": true, "help": true,
	"mk": true, "its": true, "res": true, "urn": true, "smsto": true, "mms": true,
	"facetime-audio": true, "skype": true, "sip": true, "steam": true, "market": true,
	"chrome-extension": true, "moz-extension": true, "safari-extension": true,
	"webcal": true, "feed": true, "itunes": true, "content": true, "irc": true, "magnet": true, "git": true, "svn": true,
}

// blockedRedirectSchemePrefixes cover families of system handlers: Windows
// ms-* tools, Apple's installers and settings (itms-services installs an app
// from a URL), and the operating system's own x-apple handlers.
var blockedRedirectSchemePrefixes = []string{"ms-", "itms", "x-apple", "apple", "microsoft-", "windows", "android", "google-"}

// validAppScheme accepts a private-use scheme (RFC 8252 section 7.1):
// cursor://anysphere.cursor-mcp/oauth/callback, or the reverse-domain
// com.example.app:/oauth2redirect. The address carries no query, so a
// registration cannot smuggle parameters to whatever handles the scheme
// (authorize errors go back before anyone signs in), and a hostless one must
// use a reverse-domain scheme, as RFC 8252 asks.
func validAppScheme(u *url.URL) bool {
	scheme := u.Scheme
	if len(scheme) < 2 || len(scheme) > 64 || blockedRedirectSchemes[scheme] || u.RawQuery != "" || u.ForceQuery {
		return false
	}
	for _, p := range blockedRedirectSchemePrefixes {
		if strings.HasPrefix(scheme, p) {
			return false
		}
	}
	if u.Host != "" {
		return u.Port() == "" && !strings.ContainsAny(u.Host, "[]%")
	}
	return strings.Contains(scheme, ".") && strings.HasPrefix(u.Path, "/")
}
