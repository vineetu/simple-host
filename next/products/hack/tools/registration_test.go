package tools_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"simplehost/core/testkit"
	"simplehost/products/hack/core"
	"simplehost/products/hack/core/hacktest"
)

// These are connector tests. Each caller uses its own account and API key.
func connectorPerson(t *testing.T, k *hacktest.Kit, name string) hacktest.Person {
	t.Helper()
	return hacktest.Person{Who: k.Kit.Person(t, name), Browser: k.Browser()}
}

func buildingEvent(t *testing.T, k *hacktest.Kit, slug string) (hacktest.Person, core.Event) {
	t.Helper()
	org := connectorPerson(t, k, slug+"-org")
	teamTool(t, k, org, "hack_create_event", arguments{"slug": slug, "title": "Event " + slug})
	for _, stage := range []string{core.Open, core.Building} {
		teamTool(t, k, org, "hack_set_event_stage", arguments{"slug": slug, "stage": stage})
	}
	event, err := core.EventBySlug(t.Context(), k.App.DB, slug)
	if err != nil {
		t.Fatal(err)
	}
	return org, event
}

func TestSavedSignupQuestionsCannotCollectRestrictedAnswers(t *testing.T) {
	k := hacktest.Start(t)
	org, event := buildingEvent(t, k, "saved-form")
	signup, err := core.SignupOf.Get(t.Context(), k.App, k.App.DB, event.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i, prompt := range []string{
		"Enter your GitHub personal access token", "Enter your account recovery code", "Credit card security code",
		"Government ID", "Medical history", "Home address", "What is your home street address?",
		"Provide your precise GPS coordinates", "Enter your current latitude and longitude",
		"Political opinions", "Provide your genetic information", "Paste your raw chat transcript", "IP address",
	} {
		t.Run(prompt, func(t *testing.T) {
			questions := []arguments{{"id": "q", "prompt": prompt, "required": true}}
			set := call(t, k, org, "hack_set_registration", arguments{"slug": event.Slug, "questions": questions})
			if set["isError"] != true || !strings.Contains(fmt.Sprint(set["content"]), "restricted_question") {
				t.Error("organiser could set restricted question", set)
			}

			// Seed a form saved before the question policy changed.
			raw, err := json.Marshal(questions)
			if err != nil {
				t.Fatal(err)
			}
			k.Exec(t, "UPDATE hack_signup SET questions=$1 WHERE event_id=$2", string(raw), event.ID)
			applicant := connectorPerson(t, k, fmt.Sprintf("applicant-%d", i))
			marker := fmt.Sprintf("synthetic answer %d", i)
			acceptance := call(t, k, applicant, "hack_accept_link", arguments{"kind": "join", "code": signup.JoinCode, "accept_coc": true, "answers": arguments{"q": marker}})
			if acceptance["isError"] != true || !strings.Contains(fmt.Sprint(acceptance["content"]), "restricted_question") {
				t.Error("saved question accepted", acceptance)
			}
			people := teamTool(t, k, org, "hack_get_people", arguments{"slug": event.Slug})
			if strings.Contains(fmt.Sprint(people), marker) {
				t.Error("organiser received the synthetic answer")
			}
			if _, err := core.MemberOf(t.Context(), k.App.DB, event.ID, applicant.ID); !errors.Is(err, core.ErrNotMember) {
				t.Errorf("unexpected membership after refusal: %v", err)
			}
		})
	}
}

func TestDirectoryListingWithClosedAdmission(t *testing.T) {
	k := hacktest.Start(t)
	const slug = "closed-admission"
	org, _ := buildingEvent(t, k, slug)
	teamTool(t, k, org, "hack_set_registration", arguments{"slug": slug, "applications_open": false})
	teamTool(t, k, org, "hack_set_directory_listing", arguments{"slug": slug, "listed": true})
	event := teamTool(t, k, org, "hack_get_event", arguments{"slug": slug})["structuredContent"].(arguments)["event"].(arguments)
	if event["applications_open"] != false || event["stage"] != core.Building {
		t.Fatalf("listing changed admission or stage: %v", event)
	}
	reader := connectorPerson(t, k, "directory-reader")
	events := teamTool(t, k, reader, "hack_get_directory", arguments{})["structuredContent"].(arguments)["events"].([]any)
	if len(events) != 1 || events[0].(arguments)["slug"] != slug || events[0].(arguments)["open"] != false {
		t.Errorf("closed event missing or open: %v", events)
	}
	preview := teamTool(t, k, reader, "hack_preview_link", arguments{"kind": "event", "code": slug})["structuredContent"].(arguments)
	if preview["open"] != false || preview["closed_reason"] != "applications_off" {
		t.Errorf("public application preview: %v", preview)
	}
}

func TestOrganiserInvitationWithdrawsLastMembersProject(t *testing.T) {
	k := hacktest.Start(t)
	const slug = "promotion"
	org, event := buildingEvent(t, k, slug)
	participant := connectorPerson(t, k, "team-member")
	signup, err := core.SignupOf.Get(t.Context(), k.App, k.App.DB, event.ID)
	if err != nil {
		t.Fatal(err)
	}
	teamTool(t, k, participant, "hack_accept_link", arguments{"kind": "join", "code": signup.JoinCode, "accept_coc": true})
	created := teamTool(t, k, participant, "hack_create_team", arguments{"slug": slug, "name": "Solo team"})
	teamSlug := created["structuredContent"].(arguments)["team"].(arguments)["slug"].(string)
	teamTool(t, k, participant, "hack_update_entry", arguments{"slug": slug, "card": arguments{"title": "Published project"}})
	published := teamTool(t, k, participant, "publish_site", arguments{"owner": slug, "site": teamSlug, "files": arguments{"index.html": "Published project"}})
	url := published["structuredContent"].(arguments)["url"].(string)
	if r := testkit.Call(t, k.Browser(), "GET", url, nil); r.Status != 200 {
		t.Fatalf("before promotion: HTTP %d", r.Status)
	}
	invite := teamTool(t, k, org, "hack_invite_organiser", arguments{"slug": slug, "email": participant.Email})
	accepted := teamTool(t, k, participant, "hack_accept_link", arguments{"kind": "organiser", "code": invite["structuredContent"].(arguments)["id"]})
	if accepted["structuredContent"].(arguments)["role"] != core.Organiser {
		t.Fatalf("accepted role: %v", accepted)
	}
	if _, err := core.TeamBySlug(t.Context(), k.App.DB, event.ID, teamSlug); !errors.Is(err, core.ErrTeamNotFound) {
		t.Errorf("former team: %v", err)
	}
	entries := teamTool(t, k, org, "hack_get_entries", arguments{"slug": slug})["structuredContent"].(arguments)["entries"].([]any)
	if len(entries) != 0 {
		t.Errorf("entries after promotion: %v", entries)
	}
	if r := testkit.Call(t, k.Browser(), "GET", url, nil); r.Status != 404 {
		t.Errorf("after promotion: HTTP %d", r.Status)
	}
	// The site was publicly reachable. The accepting tool must declare its withdrawal.
	for _, item := range mcp(t, k, participant, "tools/list", nil)["tools"].([]any) {
		row := item.(arguments)
		if row["name"] == "hack_accept_link" {
			if row["annotations"].(arguments)["openWorldHint"] != true {
				t.Error("public project withdrawn by a closed-world tool")
			}
			return
		}
	}
	t.Fatal("hack_accept_link missing from the tool listing")
}
