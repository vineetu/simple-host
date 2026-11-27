package hackevents

import "strings"

// The names Simple Hack refuses on top of the platform's reserved names
// (the old extraEventReserved): no team may take ReservedTeam, and no event
// may take it either or ReservedEvent (the old platform's names refused to
// new claims).
var reservedTeam, reservedEvent = map[string]bool{}, map[string]bool{}

func init() {
	for _, n := range strings.Fields(`www api admin app judge judges vote results e events event join signin sign-in sites site
		team teams manage new help docs status mail blog support report static cdn mcp auth mta-sts autoconfig autodiscover webmail
		lab cname test dev localhost`) {
		reservedTeam[n], reservedEvent[n] = true, true
	}
	for _, n := range strings.Fields(`photos photo-codecs administrator root sys system helpdesk info contact hello security abuse
		postmaster hostmaster webmaster noreply no-reply email smtp apps billing payments pay login signup sign-up oauth sso account
		accounts dashboard console doc media files download downloads setup enterprise legal privacy terms policy staff official
		verify verification update secure simplehost simple-host simplehack simple-hack staging prod internal`) {
		reservedEvent[n] = true
	}
}

// operatorEvents are the operator's two demo events (card 23): only the
// operator may make them, so nobody squats the demo links.
var operatorEvents = map[string]bool{"demo": true, "demo-judging": true}

// OperatorEvent: only the operator may make an event named name.
func OperatorEvent(name string) bool { return operatorEvents[name] }

// ReservedTeam: no team may be named name.
func ReservedTeam(name string) bool { return reservedTeam[name] }

// ReservedEvent: no event may be named name.
func ReservedEvent(name string) bool { return reservedEvent[name] }
