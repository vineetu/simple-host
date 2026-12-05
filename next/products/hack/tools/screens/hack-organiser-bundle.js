// Adapted from the legacy organiser bundle for the current Simple Hack API and lifecycle.
// Entry: products/hack/mcp/apps/entry/organiser.js, bundling products/hack/mcp/apps/legacy/{ui.js,schedule.js,screens/_orgA-util.js,screens/organiser-overview.js,screens/organiser-people.js,screens/organiser-judging.js} with products/hack/mcp/apps/frame/{organiser-nav.js,tour.js,platform.js} swapped in for nav.js/tour.js/platform.js. Carries one __ORIGIN__ placeholder (frame/organiser-nav.js), substituted at serve time.
(() => {
  var __defProp = Object.defineProperty;
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };

  // products/hack/mcp/apps/legacy/navigation-data.js
  var navigation = {
    "version": 1,
    "screens": [
      {
        "id": "organiser-overview",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "overview"
      },
      {
        "id": "organiser-event-page",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "event-page"
      },
      {
        "id": "organiser-announcements",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "announcements"
      },
      {
        "id": "organiser-people",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "people"
      },
      {
        "id": "organiser-teams",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "teams"
      },
      {
        "id": "organiser-team-detail",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "team"
      },
      {
        "id": "organiser-entries",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "entries"
      },
      {
        "id": "organiser-entry-detail",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "entry"
      },
      {
        "id": "organiser-judging",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "judging"
      },
      {
        "id": "organiser-judging-assignments",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "assignments"
      },
      {
        "id": "organiser-results",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "results"
      },
      {
        "id": "organiser-settings",
        "role": "organiser",
        "ability": "manage",
        "path": "/e/{slug}/manage",
        "section": "settings"
      },
      {
        "id": "organiser-create-event",
        "role": "organiser",
        "ability": "manage",
        "path": "/events/new",
        "section": null
      },
      {
        "id": "participant-home",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "home"
      },
      {
        "id": "participant-schedule",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "schedule"
      },
      {
        "id": "participant-announcements",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "announcements"
      },
      {
        "id": "participant-team",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "team"
      },
      {
        "id": "participant-entry",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "entry"
      },
      {
        "id": "participant-website",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "website"
      },
      {
        "id": "participant-results",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "results"
      },
      {
        "id": "judge-home",
        "role": "judge",
        "ability": "judge",
        "path": "/e/{slug}/judge",
        "section": "home"
      },
      {
        "id": "judge-queue",
        "role": "judge",
        "ability": "judge",
        "path": "/e/{slug}/judge",
        "section": "queue"
      },
      {
        "id": "judge-scoring",
        "role": "judge",
        "ability": "judge",
        "path": "/e/{slug}/judge",
        "section": null
      },
      {
        "id": "judge-rubric",
        "role": "judge",
        "ability": "judge",
        "path": "/e/{slug}/judge",
        "section": "rubric"
      },
      {
        "id": "landing-your-events",
        "role": "global",
        "ability": null,
        "path": "/events",
        "section": null
      },
      {
        "id": "account",
        "role": "global",
        "ability": null,
        "path": "/account",
        "section": null
      },
      {
        "id": "public-event-page",
        "role": "visitor",
        "ability": null,
        "path": "{event_url}",
        "section": null,
        "renderer": "server"
      },
      {
        "id": "public-join",
        "role": "visitor",
        "ability": null,
        "path": "/join/{code}",
        "section": null
      },
      {
        "id": "public-apply",
        "role": "visitor",
        "ability": null,
        "path": "/e/{slug}/apply",
        "section": null
      },
      {
        "id": "public-judge",
        "role": "visitor",
        "ability": null,
        "path": "/judge/{code}",
        "section": null
      },
      {
        "id": "public-organiser-invite",
        "role": "visitor",
        "ability": null,
        "path": "/organiser/{code}",
        "section": null
      },
      {
        "id": "public-vote",
        "role": "visitor",
        "ability": null,
        "path": "/e/{slug}/vote",
        "section": null,
        "renderer": "server"
      },
      {
        "id": "public-directory",
        "role": "visitor",
        "ability": null,
        "path": "/directory",
        "section": null,
        "renderer": "server"
      },
      {
        "id": "public-home",
        "role": "visitor",
        "ability": null,
        "path": "/",
        "section": null,
        "renderer": "server"
      },
      {
        "id": "public-team-link",
        "role": "visitor",
        "ability": null,
        "path": "/team/{code}",
        "section": null
      },
      {
        "id": "participant-submissions",
        "role": "participant",
        "ability": "take_part",
        "path": "/e/{slug}/team",
        "section": "submissions"
      }
    ],
    "targets": [
      {
        "id": "o.home",
        "kind": "screen",
        "label": "Home",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=overview",
        "nav": true,
        "icon": "overview",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. This is the organiser's Home: answers what to do next at every stage, Draft to Ended.",
        "order": 10,
        "group": null,
        "action_label": "Edit"
      },
      {
        "id": "o.event-page",
        "kind": "screen",
        "label": "Event page",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page",
        "nav": true,
        "icon": "page",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always editable, even after the event ends (the public page stays up as a record).",
        "order": 20,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.settings",
        "kind": "screen",
        "label": "Settings",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings",
        "nav": true,
        "icon": "settings",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown, including Delete this event, at every stage.",
        "order": 30,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.people",
        "kind": "screen",
        "label": "People",
        "role": "organiser",
        "screen": "organiser-people",
        "section": "people",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=people",
        "nav": true,
        "icon": "users",
        "phone_tab": false,
        "badge": "4",
        "stage_rule": "Always shown. Badge: applications waiting for a decision, the same count as Overview's Needs you line; reads 'Sign-up isn't open yet' before Open.",
        "order": 40,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.teams",
        "kind": "screen",
        "label": "Teams",
        "role": "organiser",
        "screen": "organiser-teams",
        "section": "teams",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=teams",
        "nav": true,
        "icon": "team",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. Fill teams and team-finding controls disable once the event passes Building, with a note why. Badge: people not on a team, from Open through Building.",
        "order": 50,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.entries",
        "kind": "screen",
        "label": "Entries",
        "role": "organiser",
        "screen": "organiser-entries",
        "section": "entries",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=entries",
        "nav": true,
        "icon": "entries",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. The list is empty until teams start saving entries.",
        "order": 60,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.announcements",
        "kind": "screen",
        "label": "Announcements",
        "role": "organiser",
        "screen": "organiser-announcements",
        "section": "announcements",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=announcements",
        "nav": true,
        "icon": "megaphone",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. Post, edit and delete from Draft until the event ends; after End the list stays readable but nothing can be posted or changed.",
        "order": 70,
        "group": "Run",
        "action_label": "Send"
      },
      {
        "id": "o.judging",
        "kind": "screen",
        "label": "Judging",
        "role": "organiser",
        "screen": "organiser-judging",
        "section": "judging",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=judging",
        "nav": true,
        "icon": "rubric",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. Progress, assignments and conflicts; configuration links to Settings \u2192 Judging.",
        "order": 80,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.results",
        "kind": "screen",
        "label": "Results",
        "role": "organiser",
        "screen": "organiser-results",
        "section": "results",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=results",
        "nav": true,
        "icon": "chart",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always shown. Preview standings, choose what the public page shows and download exports. Publishing happens from Home.",
        "order": 90,
        "group": "Wrap up",
        "action_label": "Edit"
      },
      {
        "id": "p.home",
        "kind": "screen",
        "label": "Overview",
        "role": "participant",
        "screen": "participant-home",
        "section": "home",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=home",
        "nav": true,
        "icon": "overview",
        "short": "Overview",
        "phone_tab": true,
        "badge": "1",
        "stage_rule": "Always shown once approved. Shows the pending/rejected message instead of the app if sign-up isn't approved yet. Badge: unseen news (the Needs you card's dismissable rows not yet dismissed).",
        "order": 10,
        "group": null
      },
      {
        "id": "p.schedule",
        "kind": "screen",
        "label": "Schedule",
        "role": "participant",
        "screen": "participant-schedule",
        "section": "schedule",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=schedule",
        "nav": true,
        "icon": "calendar",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Always reachable once approved; shows 'Nothing scheduled yet' until the organiser adds times.",
        "order": 20,
        "group": null
      },
      {
        "id": "p.announcements",
        "kind": "screen",
        "label": "Announcements",
        "role": "participant",
        "screen": "participant-announcements",
        "section": "announcements",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=announcements",
        "nav": true,
        "icon": "megaphone",
        "phone_tab": false,
        "badge": "2",
        "stage_rule": "Always reachable once approved; empty state until the organiser posts one. Badge: announcements posted since this browser last opened this screen, counted client-side and cleared the moment it opens.",
        "order": 30,
        "group": null
      },
      {
        "id": "p.team",
        "kind": "screen",
        "label": "Team",
        "role": "participant",
        "screen": "participant-team",
        "section": "team",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=team",
        "nav": true,
        "icon": "team",
        "short": "Team",
        "phone_tab": true,
        "badge": "1",
        "stage_rule": "Shown Open through Ended. No team: the ways onto a team (Open through Building). On a team: Members, Find people and Settings sub-pages, read-only once the team's deadline passes or entries close. Badge: pending join requests for admins, plus invites addressed to this person, shown to whoever they apply to.",
        "order": 40,
        "group": null
      },
      {
        "id": "p.entry",
        "kind": "screen",
        "label": "Entry",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=entry",
        "nav": true,
        "icon": "file",
        "short": "Entry",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Disabled with 'Join or start a team first' until on a team. Editable Open through Closed (per-team deadline); read-only with a banner from Judging on.",
        "order": 50,
        "group": null
      },
      {
        "id": "p.website",
        "kind": "screen",
        "label": "Website",
        "role": "participant",
        "screen": "participant-website",
        "section": "website",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=website",
        "nav": true,
        "icon": "globe",
        "short": "Website",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Same gating as Entry: needs a team, editable until the deadline, read-only (view-only link) after.",
        "order": 60,
        "group": null
      },
      {
        "id": "p.results",
        "kind": "screen",
        "label": "Results",
        "role": "participant",
        "screen": "participant-results",
        "section": "results",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=results",
        "nav": true,
        "icon": "trophy",
        "phone_tab": false,
        "badge": "New",
        "stage_rule": "Hidden entirely until the organiser publishes results; appears the moment they do.",
        "stages": [
          "results",
          "ended"
        ],
        "order": 70,
        "group": null
      },
      {
        "id": "j.home",
        "kind": "screen",
        "label": "Overview",
        "role": "judge",
        "screen": "judge-home",
        "section": "home",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/judge?s=home",
        "nav": true,
        "icon": "overview",
        "short": "Overview",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Always shown once the judge invite is accepted. Shows a waiting message before judging opens.",
        "order": 10,
        "group": null
      },
      {
        "id": "j.queue",
        "kind": "screen",
        "label": "My teams",
        "role": "judge",
        "screen": "judge-queue",
        "section": "queue",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/judge?s=queue",
        "nav": true,
        "icon": "queue",
        "short": "My teams",
        "phone_tab": true,
        "badge": "3",
        "stage_rule": "Shows 'Scoring opens when the organiser starts judging' instead of a list before Judging. Lists assigned entries from Judging on. Read-only once locked or after results publish.",
        "order": 20,
        "group": null
      },
      {
        "id": "j.rubric",
        "kind": "screen",
        "label": "Rubric & brief",
        "role": "judge",
        "screen": "judge-rubric",
        "section": "rubric",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/judge?s=rubric",
        "nav": true,
        "icon": "rubric",
        "short": "Rubric",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Available as soon as the organiser saves a rubric, even before judging opens, so a judge can read it ahead of time.",
        "order": 30,
        "group": null
      },
      {
        "id": "events",
        "kind": "screen",
        "label": "Your events",
        "role": "global",
        "screen": "landing-your-events",
        "section": null,
        "tab": null,
        "anchor": null,
        "href_pattern": "/events",
        "nav": false,
        "order": 200,
        "group": null
      },
      {
        "id": "account",
        "kind": "screen",
        "label": "Account",
        "role": "global",
        "screen": "account",
        "section": null,
        "tab": null,
        "anchor": null,
        "href_pattern": "/account",
        "nav": false,
        "order": 210,
        "group": null
      },
      {
        "id": "directory",
        "kind": "screen",
        "label": "Find a hackathon",
        "role": "global",
        "screen": "public-directory",
        "section": null,
        "tab": null,
        "anchor": null,
        "href_pattern": "/directory",
        "nav": false,
        "order": 220,
        "group": null
      },
      {
        "id": "o.basics",
        "kind": "setting",
        "label": "Add event basics",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "basics",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=basics",
        "nav": false,
        "order": 230,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.times",
        "kind": "setting",
        "label": "Add start and end times",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "basics",
        "anchor": "f-start-time",
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=basics#f-start-time",
        "nav": false,
        "order": 240,
        "group": "Set up",
        "action_label": "Set"
      },
      {
        "id": "o.about",
        "kind": "setting",
        "label": "Describe the event",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "about",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=about",
        "nav": false,
        "order": 250,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.prizes",
        "kind": "setting",
        "label": "Prizes",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "about",
        "anchor": "prizes",
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=about#prizes",
        "nav": false,
        "order": 260,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.rules",
        "kind": "setting",
        "label": "Rules",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "about",
        "anchor": "rules",
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=about#rules",
        "nav": false,
        "order": 270,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.coc",
        "kind": "setting",
        "label": "Code of conduct",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "about",
        "anchor": "conduct",
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=about#conduct",
        "nav": false,
        "order": 280,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.schedule",
        "kind": "setting",
        "label": "Add a schedule",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "schedule",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=schedule",
        "nav": false,
        "order": 290,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.tracks",
        "kind": "setting",
        "label": "Add tracks",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "tracks",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=tracks",
        "nav": false,
        "order": 300,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.sponsors",
        "kind": "setting",
        "label": "Add sponsors",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "sponsors",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=sponsors",
        "nav": false,
        "order": 310,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.faq",
        "kind": "setting",
        "label": "Add common questions",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "faq",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=faq",
        "nav": false,
        "order": 320,
        "group": "Set up",
        "action_label": "Add"
      },
      {
        "id": "o.look",
        "kind": "setting",
        "label": "Look",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "look",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=look",
        "nav": false,
        "order": 330,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.gallery",
        "kind": "setting",
        "label": "Gallery",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "look",
        "anchor": "gallery",
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=look#gallery",
        "nav": false,
        "order": 340,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.website",
        "kind": "setting",
        "label": "Website",
        "role": "organiser",
        "screen": "organiser-event-page",
        "section": "event-page",
        "tab": "website",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=event-page&tab=website",
        "nav": false,
        "order": 350,
        "group": "Set up",
        "action_label": "Edit"
      },
      {
        "id": "o.signup",
        "kind": "setting",
        "label": "Sign-up",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "signup",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=signup",
        "nav": false,
        "order": 360,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.applications-setting",
        "kind": "setting",
        "label": "Applications",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "signup",
        "anchor": "applications",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=signup#applications",
        "nav": false,
        "order": 370,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.directory",
        "kind": "setting",
        "label": "Directory listing",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "signup",
        "anchor": "directory",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=signup#directory",
        "nav": false,
        "order": 380,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.team-rules",
        "kind": "setting",
        "label": "Team rules",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "teams",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=teams",
        "nav": false,
        "order": 390,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.deadline",
        "kind": "setting",
        "label": "Set the entry deadline",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "entries",
        "anchor": "deadline",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=entries#deadline",
        "nav": false,
        "order": 400,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Set"
      },
      {
        "id": "o.entry-rules",
        "kind": "setting",
        "label": "Choose what teams hand in",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "entries",
        "anchor": "entry-rules",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=entries#entry-rules",
        "nav": false,
        "order": 410,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Choose"
      },
      {
        "id": "o.reminders",
        "kind": "setting",
        "label": "Set reminder times",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "reminders",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=reminders",
        "nav": false,
        "order": 420,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Set"
      },
      {
        "id": "o.rubric",
        "kind": "setting",
        "label": "Set the rubric",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "rubric",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#rubric",
        "nav": false,
        "order": 430,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Set"
      },
      {
        "id": "o.judging-mode",
        "kind": "setting",
        "label": "Choose how judges score",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "mode",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#mode",
        "nav": false,
        "order": 450,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Choose"
      },
      {
        "id": "o.mode",
        "kind": "setting",
        "label": "Choose how judges score",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "mode",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#mode",
        "nav": false,
        "order": 460,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Choose"
      },
      {
        "id": "o.tie-break",
        "kind": "setting",
        "label": "Choose a tie-break",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "tie-break",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#tie-break",
        "nav": false,
        "order": 470,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Choose"
      },
      {
        "id": "o.judging-closes",
        "kind": "setting",
        "label": "Set when judging closes",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "closes",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#closes",
        "nav": false,
        "order": 480,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Set"
      },
      {
        "id": "o.result-rules",
        "kind": "setting",
        "label": "Results rules",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "results",
        "anchor": "ranking",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=results#ranking",
        "nav": false,
        "order": 490,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.voting",
        "kind": "setting",
        "label": "People\u2019s choice",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "results",
        "anchor": "voting",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=results#voting",
        "nav": false,
        "order": 500,
        "group": "Set up",
        "settings_group": "rules",
        "action_label": "Edit"
      },
      {
        "id": "o.details",
        "kind": "setting",
        "label": "Organiser details",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "details",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=details",
        "nav": false,
        "order": 510,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.organisers",
        "kind": "setting",
        "label": "Organisers",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "organisers",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=organisers",
        "nav": false,
        "order": 520,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.links",
        "kind": "setting",
        "label": "Links",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "links",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=links",
        "nav": false,
        "order": 530,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.notifications",
        "kind": "setting",
        "label": "Notifications",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "notifications",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=settings&tab=notifications",
        "nav": false,
        "order": 540,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.leave",
        "kind": "setting",
        "label": "Leave event",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "danger",
        "anchor": "leave",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=danger#leave",
        "nav": false,
        "order": 550,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.handover",
        "kind": "setting",
        "label": "Hand over event",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "danger",
        "anchor": "leave",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=danger#leave",
        "nav": false,
        "order": 560,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.delete",
        "kind": "setting",
        "label": "Delete event",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "danger",
        "anchor": "delete",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=danger#delete",
        "nav": false,
        "order": 570,
        "group": "Set up",
        "settings_group": "event",
        "action_label": "Edit"
      },
      {
        "id": "o.stage",
        "kind": "action",
        "label": "Change stage",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": "ov-change-stage",
        "href_pattern": "/e/{slug}/manage?s=overview#ov-change-stage",
        "nav": false,
        "order": 580,
        "group": null,
        "action_label": "Review"
      },
      {
        "id": "o.end",
        "kind": "action",
        "label": "End the event",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": "ov-end-target",
        "href_pattern": "/e/{slug}/manage?s=overview#ov-end-target",
        "nav": false,
        "order": 590,
        "group": null,
        "action_label": "End"
      },
      {
        "id": "o.announcement",
        "kind": "section",
        "label": "Send an announcement",
        "role": "organiser",
        "screen": "organiser-announcements",
        "section": "announcements",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=announcements",
        "nav": false,
        "order": 600,
        "group": "Run",
        "action_label": "Send"
      },
      {
        "id": "o.applications",
        "kind": "section",
        "label": "Applications",
        "role": "organiser",
        "screen": "organiser-people",
        "section": "people",
        "tab": "applications",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=people&tab=applications",
        "nav": false,
        "order": 610,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.judges",
        "kind": "section",
        "label": "Have judges ready",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "organiser-judges",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#organiser-judges",
        "nav": false,
        "order": 620,
        "group": "Run",
        "action_label": "Choose judges"
      },
      {
        "id": "o.solo",
        "kind": "section",
        "label": "Not on a team",
        "role": "organiser",
        "screen": "organiser-teams",
        "section": "teams",
        "tab": "solo",
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=teams&tab=solo",
        "nav": false,
        "order": 630,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.team-detail",
        "kind": "section",
        "label": "Team",
        "role": "organiser",
        "screen": "organiser-team-detail",
        "section": "team",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=team&team={team}",
        "nav": false,
        "order": 640,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.entry-detail",
        "kind": "section",
        "label": "Entry",
        "role": "organiser",
        "screen": "organiser-entry-detail",
        "section": "entry",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/manage?s=entry&team={team}",
        "nav": false,
        "order": 650,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.conflicts",
        "kind": "section",
        "label": "Conflicts",
        "role": "organiser",
        "screen": "organiser-judging",
        "section": "judging",
        "tab": null,
        "anchor": "jg-conflicts-card",
        "href_pattern": "/e/{slug}/manage?s=judging#jg-conflicts-card",
        "nav": false,
        "order": 660,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.former-judges",
        "kind": "section",
        "label": "Former judges",
        "role": "organiser",
        "screen": "organiser-judging",
        "section": "judging",
        "tab": null,
        "anchor": "jg-former",
        "href_pattern": "/e/{slug}/manage?s=judging#jg-former",
        "nav": false,
        "order": 670,
        "group": "Run",
        "action_label": "Edit"
      },
      {
        "id": "o.lock",
        "kind": "action",
        "label": "Finish judging",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": "ov-next-move",
        "href_pattern": "/e/{slug}/manage?s=overview#ov-next-move",
        "nav": false,
        "order": 680,
        "group": "Run",
        "action_label": "Finish judging"
      },
      {
        "id": "o.scores",
        "kind": "section",
        "label": "Every judge done",
        "role": "organiser",
        "screen": "organiser-judging",
        "section": "judging",
        "tab": null,
        "anchor": "jg-progress-card",
        "href_pattern": "/e/{slug}/manage?s=judging#jg-progress-card",
        "nav": false,
        "order": 690,
        "group": "Run",
        "action_label": "Review"
      },
      {
        "id": "o.ties",
        "kind": "action",
        "label": "Resolve tied places",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": "ov-next-move",
        "href_pattern": "/e/{slug}/manage?s=overview#ov-next-move",
        "nav": false,
        "order": 700,
        "group": "Wrap up",
        "action_label": "Set final places"
      },
      {
        "id": "o.publish",
        "kind": "action",
        "label": "Publish results",
        "role": "organiser",
        "screen": "organiser-overview",
        "section": "overview",
        "tab": null,
        "anchor": "ov-next-move",
        "href_pattern": "/e/{slug}/manage?s=overview#ov-next-move",
        "nav": false,
        "order": 710,
        "group": "Wrap up",
        "action_label": "Publish"
      },
      {
        "id": "o.downloads",
        "kind": "section",
        "label": "Downloads",
        "role": "organiser",
        "screen": "organiser-results",
        "section": "results",
        "tab": null,
        "anchor": "res-downloads",
        "href_pattern": "/e/{slug}/manage?s=results#res-downloads",
        "nav": false,
        "order": 720,
        "group": "Wrap up",
        "action_label": "Edit"
      },
      {
        "id": "o.assignments",
        "kind": "section",
        "label": "Assign judges",
        "role": "organiser",
        "screen": "organiser-judging-assignments",
        "section": "assignments",
        "tab": null,
        "anchor": "jg-grid-rows",
        "href_pattern": "/e/{slug}/manage?s=assignments&grid=manual#jg-grid-rows",
        "nav": false,
        "order": 730,
        "group": "Run",
        "action_label": "Assign"
      },
      {
        "id": "o.public-page",
        "kind": "action",
        "label": "Open event page",
        "role": "organiser",
        "screen": "public-event-page",
        "section": null,
        "tab": null,
        "anchor": null,
        "href_pattern": "{event_url}",
        "nav": false,
        "order": 740,
        "group": "Run",
        "action_label": "Review"
      },
      {
        "id": "j.invite",
        "kind": "section",
        "label": "Accept the judge invite",
        "role": "judge",
        "screen": "judge-home",
        "section": "home",
        "tab": null,
        "anchor": "invite",
        "href_pattern": "/e/{slug}/judge?s=home#invite",
        "nav": false,
        "order": 750,
        "group": null
      },
      {
        "id": "j.conduct",
        "kind": "section",
        "label": "Code of conduct",
        "role": "judge",
        "screen": "judge-home",
        "section": "home",
        "tab": null,
        "anchor": "conduct",
        "href_pattern": "/e/{slug}/judge?s=home#conduct",
        "nav": false,
        "order": 760,
        "group": null
      },
      {
        "id": "j.coc",
        "kind": "section",
        "label": "Accept the code of conduct",
        "role": "judge",
        "screen": "judge-home",
        "section": "home",
        "tab": null,
        "anchor": "conduct",
        "href_pattern": "/e/{slug}/judge?s=home#conduct",
        "nav": false,
        "order": 770,
        "group": null
      },
      {
        "id": "j.conflicts",
        "kind": "section",
        "label": "Check who you know",
        "role": "judge",
        "screen": "judge-queue",
        "section": "queue",
        "tab": "conflicts",
        "anchor": "conflicts",
        "href_pattern": "/e/{slug}/judge?s=queue&tab=conflicts#conflicts",
        "nav": false,
        "order": 780,
        "group": null
      },
      {
        "id": "j.scoring",
        "kind": "section",
        "label": "Score next",
        "role": "judge",
        "screen": "judge-scoring",
        "section": "scoring",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/judge?s=scoring&team={team}",
        "nav": false,
        "order": 790,
        "group": null
      },
      {
        "id": "j.scores",
        "kind": "section",
        "label": "Score each team",
        "role": "judge",
        "screen": "judge-queue",
        "section": "queue",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/judge?s=queue",
        "nav": false,
        "order": 800,
        "group": null
      },
      {
        "id": "j.closes",
        "kind": "section",
        "label": "Judging closes",
        "role": "judge",
        "screen": "judge-home",
        "section": "home",
        "tab": null,
        "anchor": "closes",
        "href_pattern": "/e/{slug}/judge?s=home#closes",
        "nav": false,
        "order": 810,
        "group": null
      },
      {
        "id": "p.summary",
        "kind": "section",
        "label": "Fill in the summary card",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=entry",
        "nav": false,
        "order": 820,
        "group": null
      },
      {
        "id": "p.evidence",
        "kind": "section",
        "label": "Add evidence",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=entry",
        "nav": false,
        "order": 830,
        "group": null
      },
      {
        "id": "p.submit",
        "kind": "section",
        "label": "Submit before the deadline",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=entry",
        "nav": false,
        "order": 840,
        "group": null
      },
      {
        "id": "o.organiser-judges",
        "kind": "setting",
        "label": "Organisers who also judge",
        "role": "organiser",
        "screen": "organiser-settings",
        "section": "settings",
        "tab": "judging",
        "anchor": "organiser-judges",
        "href_pattern": "/e/{slug}/manage?s=settings&tab=judging#organiser-judges",
        "nav": false,
        "order": 621,
        "group": "Run",
        "action_label": "Choose judges"
      },
      {
        "id": "o.panel-assignments",
        "kind": "section",
        "label": "Assign track panels",
        "role": "organiser",
        "screen": "organiser-judging-assignments",
        "section": "assignments",
        "tab": null,
        "anchor": "jg-grid-rows",
        "href_pattern": "/e/{slug}/manage?s=assignments&grid=panel#jg-grid-rows",
        "nav": false,
        "order": 731,
        "group": "Run",
        "action_label": "Assign"
      },
      {
        "id": "o.team-track",
        "kind": "section",
        "label": "Choose team track",
        "role": "organiser",
        "screen": "organiser-team-detail",
        "section": "team",
        "tab": null,
        "anchor": "team-track",
        "href_pattern": "/e/{slug}/manage?s=team&team={team}#team-track",
        "nav": false,
        "order": 732,
        "group": "Run",
        "action_label": "Choose track"
      },
      {
        "id": "p.evidence-video",
        "kind": "screen",
        "label": "Entry",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": "en-video_url",
        "href_pattern": "/e/{slug}/team?s=entry#en-video_url",
        "nav": true,
        "icon": "file",
        "short": "Entry",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Disabled with 'Join or start a team first' until on a team. Editable Open through Closed (per-team deadline); read-only with a banner from Judging on.",
        "order": 987,
        "group": null,
        "action_label": "Add video"
      },
      {
        "id": "p.evidence-code",
        "kind": "screen",
        "label": "Entry",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": "en-code_url",
        "href_pattern": "/e/{slug}/team?s=entry#en-code_url",
        "nav": true,
        "icon": "file",
        "short": "Entry",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Disabled with 'Join or start a team first' until on a team. Editable Open through Closed (per-team deadline); read-only with a banner from Judging on.",
        "order": 988,
        "group": null,
        "action_label": "Add code"
      },
      {
        "id": "p.evidence-screenshot",
        "kind": "screen",
        "label": "Entry",
        "role": "participant",
        "screen": "participant-entry",
        "section": "entry",
        "tab": null,
        "anchor": "en-shot",
        "href_pattern": "/e/{slug}/team?s=entry#en-shot",
        "nav": true,
        "icon": "file",
        "short": "Entry",
        "phone_tab": true,
        "badge": null,
        "stage_rule": "Disabled with 'Join or start a team first' until on a team. Editable Open through Closed (per-team deadline); read-only with a banner from Judging on.",
        "order": 989,
        "group": null,
        "action_label": "Add screenshot"
      },
      {
        "id": "p.submissions",
        "kind": "screen",
        "label": "Submissions",
        "role": "participant",
        "screen": "participant-submissions",
        "section": "submissions",
        "tab": null,
        "anchor": null,
        "href_pattern": "/e/{slug}/team?s=submissions",
        "nav": true,
        "icon": "entries",
        "phone_tab": false,
        "badge": null,
        "stage_rule": "Shown from Judging onward.",
        "stages": [
          "judging",
          "results",
          "ended"
        ],
        "order": 65,
        "group": null
      }
    ],
    "roles": [
      {
        "id": "organiser",
        "who": "Runs the event: Amara, COO at Generation Girl, setting up over weeks then running a live weekend -- approving people, watching teams form, posting updates, judging, publishing results.",
        "nav": [
          {
            "id": "overview",
            "label": "Home",
            "icon": "overview",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. This is the organiser's Home: answers what to do next at every stage, Draft to Ended.",
            "order": 10,
            "group": null,
            "target_id": "o.home"
          },
          {
            "id": "event-page",
            "label": "Event page",
            "icon": "page",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always editable, even after the event ends (the public page stays up as a record).",
            "order": 20,
            "group": "Set up",
            "target_id": "o.event-page"
          },
          {
            "id": "settings",
            "label": "Settings",
            "icon": "settings",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown, including Delete this event, at every stage.",
            "order": 30,
            "group": "Set up",
            "target_id": "o.settings"
          },
          {
            "id": "people",
            "label": "People",
            "icon": "users",
            "phone_tab": false,
            "badge": "4",
            "stage_rule": "Always shown. Badge: applications waiting for a decision, the same count as Overview's Needs you line; reads 'Sign-up isn't open yet' before Open.",
            "order": 40,
            "group": "Run",
            "target_id": "o.people"
          },
          {
            "id": "teams",
            "label": "Teams",
            "icon": "team",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. Fill teams and team-finding controls disable once the event passes Building, with a note why. Badge: people not on a team, from Open through Building.",
            "order": 50,
            "group": "Run",
            "target_id": "o.teams"
          },
          {
            "id": "entries",
            "label": "Entries",
            "icon": "entries",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. The list is empty until teams start saving entries.",
            "order": 60,
            "group": "Run",
            "target_id": "o.entries"
          },
          {
            "id": "announcements",
            "label": "Announcements",
            "icon": "megaphone",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. Post, edit and delete from Draft until the event ends; after End the list stays readable but nothing can be posted or changed.",
            "order": 70,
            "group": "Run",
            "target_id": "o.announcements"
          },
          {
            "id": "judging",
            "label": "Judging",
            "icon": "rubric",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. Progress, assignments and conflicts; configuration links to Settings \u2192 Judging.",
            "order": 80,
            "group": "Run",
            "target_id": "o.judging"
          },
          {
            "id": "results",
            "label": "Results",
            "icon": "chart",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always shown. Preview standings, choose what the public page shows and download exports. Publishing happens from Home.",
            "order": 90,
            "group": "Wrap up",
            "target_id": "o.results"
          }
        ]
      },
      {
        "id": "participant",
        "who": "Siti, a university student on her first hackathon, mostly on her phone: joins, finds a team, describes her idea, lets her AI publish the site, checks results.",
        "nav": [
          {
            "id": "home",
            "label": "Overview",
            "icon": "overview",
            "short": "Overview",
            "phone_tab": true,
            "badge": "1",
            "stage_rule": "Always shown once approved. Shows the pending/rejected message instead of the app if sign-up isn't approved yet. Badge: unseen news (the Needs you card's dismissable rows not yet dismissed).",
            "order": 10,
            "group": null,
            "target_id": "p.home"
          },
          {
            "id": "schedule",
            "label": "Schedule",
            "icon": "calendar",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Always reachable once approved; shows 'Nothing scheduled yet' until the organiser adds times.",
            "order": 20,
            "group": null,
            "target_id": "p.schedule"
          },
          {
            "id": "announcements",
            "label": "Announcements",
            "icon": "megaphone",
            "phone_tab": false,
            "badge": "2",
            "stage_rule": "Always reachable once approved; empty state until the organiser posts one. Badge: announcements posted since this browser last opened this screen, counted client-side and cleared the moment it opens.",
            "order": 30,
            "group": null,
            "target_id": "p.announcements"
          },
          {
            "id": "team",
            "label": "Team",
            "icon": "team",
            "short": "Team",
            "phone_tab": true,
            "badge": "1",
            "stage_rule": "Shown Open through Ended. No team: the ways onto a team (Open through Building). On a team: Members, Find people and Settings sub-pages, read-only once the team's deadline passes or entries close. Badge: pending join requests for admins, plus invites addressed to this person, shown to whoever they apply to.",
            "order": 40,
            "group": null,
            "target_id": "p.team"
          },
          {
            "id": "entry",
            "label": "Entry",
            "icon": "file",
            "short": "Entry",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Disabled with 'Join or start a team first' until on a team. Editable Open through Closed (per-team deadline); read-only with a banner from Judging on.",
            "order": 50,
            "group": null,
            "target_id": "p.entry"
          },
          {
            "id": "website",
            "label": "Website",
            "icon": "globe",
            "short": "Website",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Same gating as Entry: needs a team, editable until the deadline, read-only (view-only link) after.",
            "order": 60,
            "group": null,
            "target_id": "p.website"
          },
          {
            "id": "submissions",
            "label": "Submissions",
            "icon": "entries",
            "phone_tab": false,
            "badge": null,
            "stage_rule": "Shown from Judging onward.",
            "stages": [
              "judging",
              "results",
              "ended"
            ],
            "order": 65,
            "group": null,
            "target_id": "p.submissions"
          },
          {
            "id": "results",
            "label": "Results",
            "icon": "trophy",
            "phone_tab": false,
            "badge": "New",
            "stage_rule": "Hidden entirely until the organiser publishes results; appears the moment they do.",
            "stages": [
              "results",
              "ended"
            ],
            "order": 70,
            "group": null,
            "target_id": "p.results"
          }
        ]
      },
      {
        "id": "judge",
        "who": "Pak Budi, a volunteer product lead judging his third Simple Hack event: accepts the invite, reads the rubric once, scores entries one by one over an evening, declares a conflict on one team he knows personally.",
        "nav": [
          {
            "id": "home",
            "label": "Overview",
            "icon": "overview",
            "short": "Overview",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Always shown once the judge invite is accepted. Shows a waiting message before judging opens.",
            "order": 10,
            "group": null,
            "target_id": "j.home"
          },
          {
            "id": "queue",
            "label": "My teams",
            "icon": "queue",
            "short": "My teams",
            "phone_tab": true,
            "badge": "3",
            "stage_rule": "Shows 'Scoring opens when the organiser starts judging' instead of a list before Judging. Lists assigned entries from Judging on. Read-only once locked or after results publish.",
            "order": 20,
            "group": null,
            "target_id": "j.queue"
          },
          {
            "id": "rubric",
            "label": "Rubric & brief",
            "icon": "rubric",
            "short": "Rubric",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Available as soon as the organiser saves a rubric, even before judging opens, so a judge can read it ahead of time.",
            "order": 30,
            "group": null,
            "target_id": "j.rubric"
          }
        ]
      },
      {
        "id": "visitor",
        "who": "Someone with a shared link or a search hit, deciding whether to sign in: a prospective participant, a parent checking the event is legitimate, or someone browsing finished projects.",
        "nav": [
          {
            "id": "home",
            "label": "Simple Hack",
            "icon": "home",
            "short": "Home",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Always shown; the marketing landing.",
            "order": 10,
            "group": null
          },
          {
            "id": "directory",
            "label": "Find a hackathon",
            "icon": "globe",
            "short": "Explore",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Always shown.",
            "order": 20,
            "group": null
          },
          {
            "id": "sign-in",
            "label": "Sign in",
            "icon": "people",
            "short": "Sign in",
            "phone_tab": true,
            "badge": null,
            "stage_rule": "Always shown.",
            "order": 30,
            "group": null
          }
        ]
      }
    ],
    "resolution": {
      "default_sections": {
        "organiser": "overview",
        "participant": "home",
        "judge": "home"
      },
      "default_tabs": {
        "event-page": "basics",
        "settings": "signup",
        "teams": "teams"
      },
      "preserve_other_parameters": true,
      "replace_history": true,
      "precedence": "Unknown or malformed values use the screen default.",
      "settings_tabs": [
        {
          "id": "signup",
          "label": "Sign-up"
        },
        {
          "id": "teams",
          "label": "Teams"
        },
        {
          "id": "entries",
          "label": "Entries"
        },
        {
          "id": "reminders",
          "label": "Reminders"
        },
        {
          "id": "judging",
          "label": "Judging"
        },
        {
          "id": "results",
          "label": "Results"
        },
        {
          "id": "details",
          "label": "Organiser details"
        },
        {
          "id": "organisers",
          "label": "Organisers"
        },
        {
          "id": "links",
          "label": "Links"
        },
        {
          "id": "notifications",
          "label": "Notifications"
        },
        {
          "id": "danger",
          "label": "Leave or delete"
        }
      ]
    }
  };

  // products/hack/mcp/apps/legacy/navigation.js
  function resolve(targetID, slug, params = {}) {
    const t = navigation.targets.find((t2) => t2.id === targetID);
    if (!t) throw new Error("Unknown navigation target: " + targetID);
    const href2 = t.href_pattern.replace(/\{([^}]+)\}/g, (_, key) => {
      const value = key === "slug" ? slug : params[key];
      if (value == null) throw new Error("Missing navigation parameter: " + key);
      return key === "event_url" ? value : encodeURIComponent(value);
    });
    return { screen: t.screen, section: t.section, tab: t.tab, anchor: t.anchor, href: href2 };
  }

  // products/hack/mcp/apps/frame/organiser-nav.js
  window.__hackOrgOrigin = "__ORIGIN__";
  var IN_FRAME = { overview: 1, people: 1, judging: 1 };
  function href(role, slug, section) {
    if (role === "organiser" && IN_FRAME[section || "overview"]) return "#v=" + (section || "overview");
    return window.__hackOrgOrigin + "/e/" + encodeURIComponent(slug) + "/" + { organiser: "manage", judge: "judge", participant: "team" }[role] + (section ? "?s=" + encodeURIComponent(section) : "");
  }
  function resolve2(id, slug, params) {
    const target = resolve(id, slug, params);
    return { ...target, href: target.href.startsWith("/") ? window.__hackOrgOrigin + target.href : target.href };
  }

  // products/hack/mcp/apps/legacy/ui.js
  var ui_exports = {};
  __export(ui_exports, {
    AGE_RANGE_LABELS: () => AGE_RANGE_LABELS,
    AI_SUGGESTIONS: () => AI_SUGGESTIONS,
    ERROR_MESSAGES: () => ERROR_MESSAGES,
    GENDER_LABELS: () => GENDER_LABELS,
    MATURITY: () => MATURITY,
    TOOL_SUGGESTIONS: () => TOOL_SUGGESTIONS,
    clearFormRegistrations: () => clearFormRegistrations,
    confirm: () => askConfirm,
    confirmDiscardForLeave: () => confirmDiscardForLeave,
    confirmFormLeave: () => confirmFormLeave,
    confirmTyped: () => confirmTyped,
    copyButton: () => copyButton,
    countdown: () => countdown,
    countryName: () => countryName,
    dateOnly: () => dateOnly,
    dateTime: () => dateTime,
    dialog: () => dialog,
    el: () => el,
    entryCard: () => entryCard,
    errText: () => errText,
    esc: () => esc,
    eventBoundaryDate: () => eventBoundaryDate,
    eventBoundaryInput: () => eventBoundaryInput,
    eventBoundaryValue: () => eventBoundaryValue,
    fetchBinary: () => fetchBinary,
    hostLabel: () => hostLabel,
    initials: () => initials,
    isLocalMidnight: () => isLocalMidnight,
    live: () => live,
    localInputValue: () => localInputValue,
    markInk: () => markInk,
    nextDeadline: () => nextDeadline,
    nextLocalMidnight: () => nextLocalMidnight,
    notePath: () => notePath,
    possessive: () => possessive,
    roleLabel: () => roleLabel,
    safeHref: () => safeHref,
    saved: () => saved,
    showImage: () => showImage,
    stageLabel: () => stageLabel,
    stages: () => stages,
    toast: () => toast,
    trackForm: () => trackForm,
    writeLockReason: () => writeLockReason,
    zoneAbbr: () => zoneAbbr
  });
  var esc = (value) => String(value ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
  var stages = { draft: "Not open yet", open: "Sign-up open", building: "Building", closed: "Entries closed", judging: "Judging", results: "Results", archived: "Ended", ended: "Ended" };
  var stageLabel = (stage) => stages[stage] || stage || "";
  var roleLabel = (role) => ({ organiser: "Organiser", participant: "Participant", judge: "Judge" })[role] || "";
  var initials = (name) => String(name || "").split(/\s+/).filter((w) => /[\p{L}\p{N}]/u.test(w)).slice(0, 2).map((w) => w.match(/[\p{L}\p{N}]/u)[0]).join("").toUpperCase();
  function yearInZone(d, zone) {
    if (!zone || !zoneKnown(zone)) return d.getFullYear();
    try {
      return Number(new Intl.DateTimeFormat("en-US", { timeZone: zone, year: "numeric" }).format(d));
    } catch {
      return d.getFullYear();
    }
  }
  function dateTime(value, event, options = {}) {
    if (!value || Number.isNaN(new Date(value).getTime())) return "";
    const d = new Date(value);
    const zone = typeof event === "string" ? event : event?.time_zone;
    const sameYear = yearInZone(d, zone) === yearInZone(/* @__PURE__ */ new Date(), zone);
    const valueIsDateOnly = typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/.test(value);
    const dateOnlyWanted = valueIsDateOnly || options.dateOnly === true || "timeStyle" in options && options.timeStyle === void 0;
    const o = {
      weekday: "short",
      day: "numeric",
      month: "short",
      ...sameYear ? {} : { year: "numeric" },
      ...dateOnlyWanted ? {} : { hour: "numeric", minute: "2-digit", hourCycle: "h12" },
      ...valueIsDateOnly ? { timeZone: "UTC" } : zone ? { timeZone: zone } : {}
    };
    const base = new Intl.DateTimeFormat("en-GB", o).format(d).replace(/^(\S+),\s/, "$1 ");
    if (!options.zone || valueIsDateOnly) return base;
    const label = zoneAbbr(zone, d);
    return label ? base + " " + label : base;
  }
  function dateOnly(value, event) {
    return dateTime(value, event, { dateOnly: true });
  }
  function eventBoundaryInput(value, event) {
    const local = localInputValue(value, event);
    return { date: local.slice(0, 10), time: isLocalMidnight(value, event) ? "" : local.slice(11) };
  }
  function eventBoundaryValue(date, time) {
    return date ? date + "T" + (time || "00:00") : "";
  }
  function eventBoundaryDate(value, event) {
    return dateTime(value, event, { dateOnly: isLocalMidnight(value, event) });
  }
  function isLocalMidnight(value, event) {
    const p = zonedParts(value, typeof event === "string" ? event : event?.time_zone);
    return !!p && p.h === "00" && p.min === "00" && p.s === "00";
  }
  function nextLocalMidnight(value, event) {
    const zone = typeof event === "string" ? event : event?.time_zone;
    const p = zonedParts(value, zone);
    if (!p) return null;
    const z = zoneKnown(zone) ? zone || "UTC" : "UTC";
    const tomorrow = new Date(Date.UTC(Number(p.y), Number(p.m) - 1, Number(p.d) + 1));
    const guess = Date.UTC(tomorrow.getUTCFullYear(), tomorrow.getUTCMonth(), tomorrow.getUTCDate(), 0, 0, 0);
    const offset1 = offsetMinutes(z, new Date(guess));
    if (offset1 == null) return guess;
    let instant = guess - offset1 * 6e4;
    const offset2 = offsetMinutes(z, new Date(instant));
    if (offset2 != null && offset2 !== offset1) instant = guess - offset2 * 6e4;
    return instant;
  }
  var DEADLINES_BY_STAGE = {
    draft: ["Starts", "Entries close", "Ends"],
    open: ["Starts", "Entries close", "Ends"],
    building: ["Entries close", "Ends"],

    judging: ["Judging closes"]
  };
  function nextDeadline(event) {
    const now = Date.now();
    const wanted = DEADLINES_BY_STAGE[event?.stage] || [];
    return [["Starts", event?.starts_at], ["Entries close", event?.submission_deadline], ["Ends", event?.ends_at], ["Judging closes", event?.judging_ends_at]].filter(([label, value]) => wanted.includes(label) && value && !Number.isNaN(new Date(value).getTime())).map(([label, value]) => {
      const dateOnly2 = label !== "Entries close" && isLocalMidnight(value, event);
      const endOfDay = label === "Ends" && dateOnly2 ? nextLocalMidnight(value, event) : null;
      const until = endOfDay ?? new Date(value).getTime();
      return [label, value, dateOnly2, until];
    }).filter((r) => r[3] > now).sort((a, b) => a[3] - b[3]).map((r) => r.slice(0, 3))[0];
  }
  var TOAST_ROW = ".r, .row-flex, .field, .setting, .card, .sticky-foot, .ph, .acts";
  function placeToast(note, near) {
    const main = document.querySelector("main");
    const pageLevel = !near || near === main || near === document.body || main != null && typeof near.contains === "function" && near.contains(main);
    const row = !pageLevel && near.parentNode ? near.closest(TOAST_ROW) || near : null;
    if (row && !row.parentElement?.matches(".subnav-split")) {
      const existing = row.matches(".sticky-foot") ? row.previousElementSibling : row.nextElementSibling;
      if (existing && existing.matches("[data-toast]")) existing.remove();
      row.insertAdjacentElement(row.matches(".sticky-foot") ? "beforebegin" : "afterend", note);
      note.scrollIntoView({ block: "nearest" });
      return;
    }
    const host = near && near.nodeType === 1 && near.matches("main") ? near : main || document.getElementById("app");
    host.querySelectorAll("[data-toast]").forEach((n) => n.remove());
    const ph = host.querySelector(".ph");
    if (ph) ph.insertAdjacentElement("afterend", note);
    else host.insertBefore(note, host.firstChild);
    note.scrollIntoView({ block: "nearest" });
  }
  function toast(text, near, bad = false) {
    if (!text) return;
    const note = document.createElement("p");
    note.className = "note toast " + (bad ? "bad" : "ok");
    note.setAttribute("data-toast", "");
    note.setAttribute("role", bad ? "alert" : "status");
    const span = document.createElement("span");
    span.textContent = text;
    note.append(span);
    if (bad) {
      const dismiss = document.createElement("button");
      dismiss.type = "button";
      dismiss.className = "btn quiet sm";
      dismiss.textContent = "Dismiss";
      dismiss.setAttribute("aria-label", "Dismiss");
      dismiss.addEventListener("click", () => note.remove());
      note.append(dismiss);
    }
    placeToast(note, near);
    let gone = false;
    const keep = () => {
      if (!gone && !note.isConnected) placeToast(note, null);
    };
    setTimeout(keep, 0);
    setTimeout(keep, 400);
    setTimeout(keep, 1200);
    if (!bad) setTimeout(() => {
      gone = true;
      note.remove();
    }, 6e3);
    else note.querySelector("button")?.addEventListener("click", () => {
      gone = true;
    });
  }
  var saved = (near) => toast("Saved", near);
  function live(main) {
    return (msg, kind, near) => {
      if (msg) toast(msg, near || main, kind === "err" || kind === true);
    };
  }
  var ERROR_MESSAGES = {
    coc_required: "Please agree to the code of conduct.",
    invalid_display_name: "Enter your name on one line, without special formatting.",
    already_member: "You are already in this event.",
    admin_cannot_join: "The platform admin cannot join an event.",
    judging_closed: "Judging is closed for this event.",
    event_taken_down: "This event has been taken down.",
    invalid_code: "This link does not work any more.",
    event_closed: "This event has ended.",
    scores_locked: "Judging is locked.",
    scoring_not_open: "Scoring opens when judging starts.",
    judging_setup_locked: "Judging has started. Move the event back to Entries closed to change this.",
    team_not_found: "That team was not found.",
    judge_not_found: "That judge was not found.",
    conflict_not_found: "That conflict wasn't found. It may already be gone.",
    criterion_not_found: "That criterion is not in the event\u2019s current rubric.",
    invalid_request: "Something in that request wasn't right. Reload and try again.",
    rate_limited: "Too many changes at once. Wait a moment and try again.",
    team_finding_off: "Team finding is off.",
    team_action_unavailable: "This team action is not available.",
    invalid_looking_for: "Keep the looking-for note to one line, up to 120 characters.",
    invalid_intro: "Keep your intro to one line, up to 120 characters.",
    invalid_title: "The title must be one line, up to 80 characters.",
    invalid_tagline: "The tagline must be one line, up to 160 characters.",
    invalid_description: "The description is too long or has characters we can't keep.",
    invalid_team_name: "Give the team a name of up to 80 characters, on one line.",
    invalid_track: "Choose a listed track.",
    already_in_team: "You are already on a team.",
    team_full: "That team is full.",
    team_name_taken: "There is already a team with that name.",
    teams_locked: "Teams are fixed now.",
    invalid_url: "Enter a full link starting with https://",
    no_team: "Join or start a team first.",
    submissions_closed: "Entries are closed for your team. Ask the organiser if you need more time.",
    team_sites_not_ready: "Your team's address is still being set up. Try again in a few minutes.",
    image_too_large: "The screenshot must be 2 MB or smaller.",
    unsupported_image: "The screenshot must be a PNG, JPEG or WebP image.",
    team_site_taken_down: "The organiser has taken your team's site down.",
    deleted: "That no longer exists.",
    not_found: "That no longer exists.",
    invalid_events: "Choose at least one notification event.",
    too_many_notifications: "This site already has as many notifications as it can hold.",
    notification_access_ended: "Notifications for this site are no longer available.",
    notifications_not_enabled: "Notifications are unavailable on this server.",
    joining_closed: "Sign-up has closed for this event.",
    // Cosmetic #1 (retest 3): the event address check (GET /names/{slug} and
    // POST /events) wrote its own lowercase, comma-run sentences straight
    // into the help text -- friendly, capitalised copy for Create event's
    // address field.
    invalid_name: "Use 3 to 39 lowercase letters, numbers or hyphens. It can't start or end with a hyphen.",
    name_reserved: "That name is reserved.",
    name_taken: "That name is already in use.",
    name_check_unavailable: "Could not check whether this name is free. Try again.",
    answer_required: "Answer every required question.",
    invalid_answers: "Something in that request wasn't right. Reload and try again.",
    // Teams redesign (2026-10-31): admins, locking, the team link.
    team_admin_only: "Only the team's admins can do that.",
    team_locked: "This team isn't taking new people.",
    last_team_admin: "Make someone else admin first.",
    team_kept: "This team can't take new members.",
    team_link_not_found: "That link or code doesn't match a team in this event."
  };
  function errText(r, { codes, fallback } = {}) {
    const code = r && r.data && r.data.code;
    if (codes && code && codes[code]) return codes[code];
    if (r && r.status >= 500) return "Something went wrong. Try again.";
    if (r && r.data && typeof r.data.error === "string" && r.data.error) return r.data.error;
    return fallback || "Something went wrong.";
  }
  function writeLockReason(ev, adminView, opts = {}) {
    if (adminView) return "You are viewing as a platform admin. Nothing on this page can be changed.";
    if (ev && ev.taken_down) return "This event has been taken down. Nothing on this page can be changed.";
    if (ev && ev.stage === "archived") return opts.settings ? "This event has ended. Settings can't change any more." : "This event has ended. Nothing on this page changes any more.";
    return "";
  }
  function el(tag, attrs = {}) {
    const node = document.createElement(tag);
    for (const [key, value] of Object.entries(attrs)) {
      if (key === "text") node.textContent = value;
      else node.setAttribute(key, value);
    }
    return node;
  }
  function zoneKnown(tz) {
    try {
      new Intl.DateTimeFormat("en-US", { timeZone: tz || "UTC" }).format(0);
      return true;
    } catch {
      return false;
    }
  }
  var ZONE_ABBR = {
    "Asia/Jakarta": "WIB",
    "Asia/Pontianak": "WIB",
    "Asia/Makassar": "WITA",
    "Asia/Jayapura": "WIT",
    "Asia/Tokyo": "JST",
    "Asia/Seoul": "KST",
    "Asia/Singapore": "SGT",
    "Asia/Kolkata": "IST",
    "Asia/Calcutta": "IST"
  };
  var AU_ZONES = {
    "Australia/Sydney": ["AEST", "AEDT"],
    "Australia/Melbourne": ["AEST", "AEDT"],
    "Australia/Hobart": ["AEST", "AEDT"],
    "Australia/Canberra": ["AEST", "AEDT"],
    "Australia/Brisbane": ["AEST"],
    "Australia/Adelaide": ["ACST", "ACDT"],
    "Australia/Darwin": ["ACST"],
    "Australia/Perth": ["AWST"]
  };
  var CET_ZONES = ["Europe/Paris", "Europe/Berlin", "Europe/Madrid", "Europe/Rome", "Europe/Amsterdam", "Europe/Brussels", "Europe/Vienna", "Europe/Prague", "Europe/Warsaw", "Europe/Zurich", "Europe/Stockholm", "Europe/Copenhagen", "Europe/Budapest", "Europe/Luxembourg"];
  function offsetMinutes(zone, date) {
    try {
      const parts = new Intl.DateTimeFormat("en-US", { timeZone: zone, timeZoneName: "shortOffset" }).formatToParts(date);
      const raw = (parts.find((p) => p.type === "timeZoneName") || {}).value || "";
      const m = raw.match(/GMT([+-]\d{1,2})(?::?(\d{2}))?/);
      if (!m) return null;
      const sign = m[1].startsWith("-") ? -1 : 1;
      return sign * (Math.abs(Number(m[1])) * 60 + Number(m[2] || 0));
    } catch {
      return null;
    }
  }
  function gmtOffsetLabel(zone, date) {
    const mins = offsetMinutes(zone, date);
    if (mins == null) return "";
    if (mins === 0) return "GMT";
    const sign = mins < 0 ? "-" : "+";
    const abs = Math.abs(mins);
    const h = Math.floor(abs / 60), m = abs % 60;
    return "GMT" + sign + h + (m ? ":" + String(m).padStart(2, "0") : "");
  }
  function inDaylight(zone, date) {
    const jan = offsetMinutes(zone, new Date(date.getFullYear(), 0, 1, 12));
    const cur = offsetMinutes(zone, date);
    return jan != null && cur != null && cur !== jan;
  }
  function zoneAbbr(zone, date = /* @__PURE__ */ new Date()) {
    zone = zone || Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (!zoneKnown(zone)) return "";
    let raw = "";
    try {
      const parts = new Intl.DateTimeFormat("en-US", { timeZone: zone, timeZoneName: "short" }).formatToParts(date);
      raw = ((parts.find((p) => p.type === "timeZoneName") || {}).value || "").trim();
      if (raw && !/^(GMT|UTC)?[+-]\d/.test(raw)) return raw;
    } catch {
    }
    if (ZONE_ABBR[zone]) return ZONE_ABBR[zone];
    if (zone === "Europe/London" || zone === "Europe/Dublin") return inDaylight(zone, date) ? zone === "Europe/Dublin" ? "IST" : "BST" : "GMT";
    if (CET_ZONES.includes(zone)) return inDaylight(zone, date) ? "CEST" : "CET";
    if (AU_ZONES[zone]) {
      const [std, dst] = AU_ZONES[zone];
      if (!dst) return std;
      const jan = offsetMinutes(zone, new Date(date.getFullYear(), 0, 1, 12));
      const jul = offsetMinutes(zone, new Date(date.getFullYear(), 6, 1, 12));
      const cur = offsetMinutes(zone, date);
      return jan != null && jul != null && cur != null && cur > Math.min(jan, jul) ? dst : std;
    }
    return gmtOffsetLabel(zone, date) || raw;
  }
  var AGE_RANGE_LABELS = { under_18: "Under 18", "18_24": "18-24", "25_34": "25-34", "35_plus": "35+" };
  var GENDER_LABELS = { woman: "Woman or girl", man: "Man or boy", non_binary: "Non-binary", another: "Another gender", prefer_not_to_say: "Prefer not to say" };
  function countryName(code) {
    if (!code) return "";
    try {
      return new Intl.DisplayNames([navigator.language], { type: "region" }).of(code) || code;
    } catch {
      try {
        return new Intl.DisplayNames(["en"], { type: "region" }).of(code) || code;
      } catch {
        return code;
      }
    }
  }
  function possessive(name) {
    const s = String(name || "");
    if (!s) return "";
    return s + (/s$/i.test(s) ? "\u2019" : "\u2019s");
  }
  function zonedParts(iso, tz) {
    const d = new Date(iso);
    if (!iso || Number.isNaN(d.getTime())) return null;
    const zone = zoneKnown(tz) ? tz || "UTC" : "UTC";
    const o = {};
    try {
      new Intl.DateTimeFormat("en-US", { timeZone: zone, year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23" }).formatToParts(d).forEach((p) => {
        o[p.type] = p.value;
      });
    } catch {
      return null;
    }
    if (!o.year || !o.month || !o.day || !o.hour || !o.minute) return null;
    return { y: o.year, m: o.month, d: o.day, h: o.hour === "24" ? "00" : o.hour, min: o.minute, s: o.second || "00" };
  }
  function localInputValue(iso, eventOrZone, { dateOnly: dateOnly2 = false } = {}) {
    const zone = typeof eventOrZone === "string" ? eventOrZone : eventOrZone?.time_zone;
    const p = zonedParts(iso, zone);
    if (!p) return "";
    return dateOnly2 ? `${p.y}-${p.m}-${p.d}` : `${p.y}-${p.m}-${p.d}T${p.h}:${p.min}`;
  }
  async function fetchBinary(ctx, path) {
    const headers = {};
    const key = ctx.api.apiKey();
    if (key) headers["X-API-Key"] = key;
    let res;
    try {
      res = await fetch(path, { headers });
    } catch {
      return { ok: false, status: 0 };
    }
    if (res.status === 401) {
      await ctx.refresh();
      return { ok: false, status: 401, signedOut: true };
    }
    if (!res.ok) {
      let data = {};
      try {
        data = await res.json();
      } catch {
      }
      return { ok: false, status: res.status, data };
    }
    const blob = await res.blob();
    const dataURL = await new Promise((resolve3) => {
      const reader = new FileReader();
      reader.onload = () => resolve3(typeof reader.result === "string" ? reader.result : "");
      reader.onerror = () => resolve3("");
      reader.readAsDataURL(blob);
    });
    return { ok: true, status: res.status, blob, dataURL };
  }
  async function showImage(ctx, img, path) {
    const r = await fetchBinary(ctx, path);
    if (r.signedOut || !r.ok || !r.dataURL) {
      img.hidden = true;
      return;
    }
    img.src = r.dataURL;
    img.hidden = false;
  }
  function markInk(color) {
    const n = parseInt(color.slice(1), 16);
    const f = (v) => {
      v /= 255;
      return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
    };
    const lum = 0.2126 * f(n >> 16) + 0.7152 * f(n >> 8 & 255) + 0.0722 * f(n & 255);
    return lum > 0.45 ? "#2b2925" : "#fff";
  }
  function safeHref(url) {
    const s = String(url || "").trim();
    return /^https?:\/\//i.test(s) ? s : "";
  }
  function hostLabel(url) {
    const href2 = safeHref(url);
    if (!href2) return "";
    try {
      return new URL(href2).hostname;
    } catch {
      return "";
    }
  }
  function copyButton(text, label = "Copy") {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "btn sm";
    button.textContent = label;
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(text);
        button.textContent = "Copied";
        setTimeout(() => button.textContent = label, 2e3);
      } catch {
        toast("Could not copy. Select the text and copy it.", button, true);
      }
    });
    return button;
  }
  var FOCUSABLE_SEL = "a[href],button,input,select,textarea,[tabindex]";
  function focusablesIn(box) {
    return Array.from(box.querySelectorAll(FOCUSABLE_SEL)).filter((el2) => !el2.disabled && el2.tabIndex !== -1 && !el2.hidden);
  }
  var dialogSequence = 0;
  function dialog({ title: title4, body, buttons, escapeValue = false, focus = 0 }) {
    return new Promise((resolve3) => {
      const previous = document.activeElement;
      const scrim = document.createElement("div");
      scrim.className = "scrim";
      const box = document.createElement("div");
      box.className = "dialog";
      box.setAttribute("role", "dialog");
      box.setAttribute("aria-modal", "true");
      const h2 = document.createElement("h2");
      h2.id = "dialog-title-" + ++dialogSequence;
      h2.textContent = title4;
      box.setAttribute("aria-labelledby", h2.id);
      box.append(h2);
      const nodes = body == null ? [] : Array.isArray(body) ? body : body instanceof Node ? [body] : [Object.assign(document.createElement("p"), { id: h2.id + "-body", textContent: body })];
      if (!Array.isArray(body) && !(body instanceof Node) && body != null) box.setAttribute("aria-describedby", h2.id + "-body");
      box.append(...nodes);
      const acts = document.createElement("div");
      acts.className = "acts";
      const els = buttons.map((b) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = b.className || "btn";
        btn.textContent = b.label;
        for (const [k, v] of Object.entries(b.attrs || {})) btn.setAttribute(k, v);
        btn.addEventListener("click", () => done(b.value));
        return btn;
      });
      acts.append(...els);
      box.append(acts);
      scrim.append(box);
      function done(value) {
        document.removeEventListener("keydown", keydown, true);
        scrim.remove();
        previous?.focus();
        resolve3(value);
      }
      function primaryButton() {
        return els.find((b) => b.classList.contains("primary")) || els[els.length - 1];
      }
      function keydown(e) {
        if ([...document.querySelectorAll(".scrim")].at(-1) !== scrim) return;
        if (e.key === "Escape") {
          e.preventDefault();
          done(escapeValue);
          return;
        }
        if (e.key === "Tab") {
          const list = focusablesIn(box);
          if (!list.length) return;
          e.preventDefault();
          const index = list.indexOf(document.activeElement);
          const next = index === -1 ? 0 : (index + (e.shiftKey ? list.length - 1 : 1)) % list.length;
          list[next].focus();
          return;
        }
        if (e.key === "Enter" && !e.shiftKey) {
          const t = document.activeElement;
          if (t && t.tagName === "INPUT" && !["checkbox", "radio", "file"].includes(t.type)) {
            e.preventDefault();
            primaryButton()?.click();
          }
        }
      }
      scrim.addEventListener("click", (e) => {
        if (e.target === scrim) done(escapeValue);
      });
      document.addEventListener("keydown", keydown, true);
      document.body.append(scrim);
      if (focus === "first-field") {
        const list = focusablesIn(box);
        const field = list.find((el2) => !acts.contains(el2));
        (field || els[0])?.focus();
      } else {
        els[focus]?.focus();
      }
    });
  }
  function askConfirm({ title: title4, body, confirmLabel = "Continue", cancelLabel = "Cancel", danger = false, focus = "cancel" }) {
    return dialog({
      title: title4,
      body,
      buttons: [
        { label: cancelLabel, value: false, attrs: { "data-cancel": "" } },
        { label: confirmLabel, value: true, className: "btn " + (danger ? "danger" : "primary"), attrs: { "data-confirm": "" } }
      ],
      escapeValue: false,
      focus: focus === "confirm" ? 1 : 0
    });
  }
  function confirmTyped({ title: title4, body, matchText, confirmLabel = "Confirm", cancelLabel = "Cancel", fieldLabel, danger = true }) {
    return new Promise((resolve3) => {
      const previous = document.activeElement;
      const scrim = document.createElement("div");
      scrim.className = "scrim";
      const box = document.createElement("div");
      box.className = "dialog";
      box.setAttribute("role", "dialog");
      box.setAttribute("aria-modal", "true");
      box.setAttribute("aria-labelledby", "ct-h");
      const h2 = document.createElement("h2");
      h2.id = "ct-h";
      h2.textContent = title4;
      box.append(h2);
      const nodes = body == null ? [] : Array.isArray(body) ? body : body instanceof Node ? [body] : [Object.assign(document.createElement("p"), { textContent: body })];
      box.append(...nodes);
      const field = document.createElement("div");
      field.className = "field";
      const inputId = "ct-input";
      const label = document.createElement("label");
      label.htmlFor = inputId;
      label.textContent = fieldLabel || `Type ${matchText} to confirm`;
      const input = document.createElement("input");
      input.className = "input mono";
      input.id = inputId;
      input.type = "text";
      field.append(label, input);
      box.append(field);
      const acts = document.createElement("div");
      acts.className = "acts";
      const cancelBtn = document.createElement("button");
      cancelBtn.type = "button";
      cancelBtn.className = "btn";
      cancelBtn.textContent = cancelLabel;
      const okBtn = document.createElement("button");
      okBtn.type = "button";
      okBtn.className = "btn " + (danger ? "danger" : "primary");
      okBtn.textContent = confirmLabel;
      okBtn.disabled = true;
      acts.append(cancelBtn, okBtn);
      box.append(acts);
      scrim.append(box);
      function done(value) {
        document.removeEventListener("keydown", keydown, true);
        scrim.remove();
        previous?.focus();
        resolve3(value);
      }
      function sync() {
        okBtn.disabled = input.value.trim() !== matchText;
      }
      input.addEventListener("input", sync);
      cancelBtn.addEventListener("click", () => done(false));
      okBtn.addEventListener("click", () => {
        if (!okBtn.disabled) done(true);
      });
      function keydown(e) {
        if (e.key === "Escape") {
          e.preventDefault();
          done(false);
          return;
        }
        if (e.key === "Tab") {
          const list = focusablesIn(box);
          if (!list.length) return;
          e.preventDefault();
          const i = list.indexOf(document.activeElement);
          list[(i + (e.shiftKey ? list.length - 1 : 1) + list.length) % list.length].focus();
        }
      }
      scrim.addEventListener("click", (e) => {
        if (e.target === scrim) done(false);
      });
      document.addEventListener("keydown", keydown, true);
      document.body.append(scrim);
      input.focus();
    });
  }
  var forms = /* @__PURE__ */ new Set();
  var guardBound = false;
  var leavePending = null;
  var replayingLink = false;
  var lastPath = typeof location !== "undefined" ? location.pathname + location.search + location.hash : "";
  function notePath(path) {
    lastPath = path ?? location.pathname + location.search + location.hash;
  }
  function serializeForm(root) {
    return JSON.stringify(Array.from(root.querySelectorAll('input, textarea, select, [role="radio"], [data-dirty-value]')).filter((n) => !n.closest("[data-no-dirty]") && !["button", "submit", "reset", "image"].includes(n.type)).map((n) => [
      n.tagName,
      n.id,
      n.name,
      n.type,
      n.matches("[data-dirty-value]") ? n.dataset.dirtyValue : n.matches('[role="radio"]') ? n.getAttribute("aria-checked") : n.type === "file" ? Array.from(n.files || [], (f) => f.name) : n.type === "checkbox" || n.type === "radio" ? [n.value, n.checked] : n.tagName === "SELECT" ? Array.from(n.selectedOptions, (o) => o.value) : n.value
    ]));
  }
  function trackForm(ctx, root) {
    const registration = { ctx, root, baseline: serializeForm(root) };
    forms.add(registration);
    bindGuardOnce();
    return { snapshot() {
      return serializeForm(root);
    }, reset(snap) {
      registration.baseline = snap ?? serializeForm(root);
    } };
  }
  function currentDirty() {
    for (const f of forms) if (!f.root.isConnected || f.ctx?.alive && !f.ctx.alive()) forms.delete(f);
    return Array.from(forms).some((f) => serializeForm(f.root) !== f.baseline);
  }
  function clearFormRegistrations() {
    forms.clear();
  }
  async function confirmFormLeave() {
    if (replayingLink) return true;
    if (!currentDirty()) return true;
    if (!leavePending) leavePending = dialog({
      title: "Leave without saving?",
      buttons: [
        { label: "Stay", value: false },
        { label: "Leave", value: true, className: "btn danger primary" }
      ],
      escapeValue: false,
      focus: 0
    }).finally(() => {
      leavePending = null;
    });
    return leavePending;
  }
  function bindGuardOnce() {
    if (guardBound) return;
    guardBound = true;
    document.addEventListener("click", onGuardClick, true);
    window.addEventListener("beforeunload", (e) => {
      if (currentDirty()) {
        e.preventDefault();
        e.returnValue = "";
      }
    });
  }
  async function onGuardClick(e) {
    if (replayingLink || !currentDirty()) return;
    const a = e.target.closest("a[href]");
    if (!a || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || a.target || a.hasAttribute("download") || a.closest('[aria-disabled="true"], [data-menu], [disabled]')) return;
    const url = new URL(a.href, location.href);
    if (!["http:", "https:"].includes(url.protocol)) return;
    if (url.origin !== location.origin) return;
    if (url.pathname === location.pathname && url.search === location.search && url.hash && !a.hasAttribute("data-signout")) return;
    e.preventDefault();
    e.stopPropagation();
    if (await confirmFormLeave()) {
      if (a.hasAttribute("data-signout")) clearFormRegistrations();
      replayingLink = true;
      try {
        if (a.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, view: window }))) clearFormRegistrations();
      } finally {
        replayingLink = false;
      }
    }
  }
  var AI_SUGGESTIONS = ["Claude", "ChatGPT", "Gemini", "Lovable", "Copilot", "Cursor"];
  var TOOL_SUGGESTIONS = ["Canva", "Google Sheets", "Figma", "Supabase", "Python", "Airtable"];
  var AI_SUGGESTIONS_LOWER = AI_SUGGESTIONS.map((s) => s.toLowerCase());
  var MATURITY = {
    working: { label: "Demo-ready", note: "works end to end", cls: "mat-working" },
    partial: { label: "Partly working", note: "some parts are mocked", cls: "mat-partial" },
    concept: { label: "Concept", note: "designs or a plan, nothing runs yet", cls: "mat-concept" }
  };
  function entryCard(entry, opts = {}) {
    const e = entry || {};
    const art = document.createElement("article");
    art.className = "entry-card" + (opts.compact ? " compact" : "");
    const head = document.createElement("div");
    head.className = "ec-head";
    const t = document.createElement("div");
    t.className = "t";
    const h = document.createElement(opts.compact ? "h3" : "h2");
    h.textContent = e.title || "Untitled";
    t.append(h);
    if (e.team_name) {
      const p = document.createElement("p");
      p.className = "ec-team";
      p.textContent = e.team_name + (e.team_members ? " \xB7 " + e.team_members : "");
      t.append(p);
    }
    head.append(t);
    const pills = document.createElement("div");
    pills.className = "ec-pills";
    if (e.track && e.track.name) pills.append(el("span", { class: "pill stage", text: e.track.name + " track" }));
    if (opts.incomplete) pills.append(el("span", { class: "pill warn", text: "Incomplete" }));
    if (pills.childNodes.length) head.append(pills);
    art.append(head);
    const dl = document.createElement("dl");
    dl.className = "ec-rows";
    function row(label, valueNode, isBlank) {
      dl.append(el("dt", { text: label }));
      const dd = document.createElement("dd");
      if (isBlank) {
        dd.className = "missing";
        dd.textContent = "Not filled in yet";
      } else if (typeof valueNode === "string") dd.textContent = valueNode;
      else dd.append(valueNode);
      dl.append(dd);
    }
    row("Problem", e.problem, !e.problem);
    row("Solution", e.tagline, !e.tagline);
    row("For", e.audience, !e.audience);
    const tools = Array.isArray(e.tools) ? e.tools.filter(Boolean) : [];
    if (tools.length) {
      const ul = document.createElement("ul");
      ul.className = "tags";
      tools.forEach((tool) => {
        const li = document.createElement("li");
        li.className = "tag" + (AI_SUGGESTIONS_LOWER.includes(String(tool).toLowerCase()) ? " ai" : "");
        li.textContent = tool;
        ul.append(li);
      });
      row("Tools & AI", ul, false);
    } else row("Tools & AI", "", true);
    if (e.maturity && MATURITY[e.maturity]) {
      const span = document.createElement("span");
      const m = MATURITY[e.maturity];
      const pill = el("span", { class: "pill " + m.cls, text: m.label });
      const note = el("span", { class: "muted small", text: " " + m.note });
      span.append(pill, note);
      row("Works today", span, false);
    } else row("Works today", "", true);
    art.append(dl);
    return art;
  }
  function countdown(el2, deadline, serverNow, opts = {}) {
    if (!el2) return;
    const target = deadline ? new Date(deadline).getTime() : NaN;
    if (!deadline || Number.isNaN(target)) {
      el2.textContent = "";
      return;
    }
    const skew = serverNow ? new Date(serverNow).getTime() - Date.now() : 0;
    const HOUR = 36e5, DAY = 864e5;
    let timer = null;
    function fmt(ms) {
      if (ms <= 0) return "0 s";
      let s = Math.round(ms / 1e3);
      const d = Math.floor(s / 86400);
      s -= d * 86400;
      const h = Math.floor(s / 3600);
      s -= h * 3600;
      const m = Math.floor(s / 60);
      s -= m * 60;
      if (d >= 2) return d + " days";
      if (d === 1) return "1 d " + h + " h " + m + " m";
      if (h > 0) return h + " h " + m + " m";
      if (m > 0) return m + " m " + String(s).padStart(2, "0") + " s";
      return s + " s";
    }
    function tick() {
      if (!el2.isConnected) {
        if (timer) clearTimeout(timer);
        return;
      }
      const ms = target - (Date.now() + skew);
      const slot = el2.querySelector(".v") || el2;
      slot.textContent = fmt(ms);
      const urgent = !opts.quiet && ms > 0 && ms <= HOUR;
      const soon = !opts.quiet && ms > 0 && !urgent && ms <= DAY;
      el2.classList.toggle("urgent", urgent);
      el2.classList.toggle("soon", soon);
      if (ms <= 0) {
        if (timer) clearTimeout(timer);
        return;
      }
      timer = setTimeout(tick, ms <= HOUR ? 1e3 : 6e4);
    }
    tick();
  }
  async function confirmDiscardForLeave() {
    const target = location.pathname + location.search + location.hash;
    const from = lastPath;
    if (!await confirmFormLeave()) {
      history.pushState({}, "", from);
      return false;
    }
    clearFormRegistrations();
    lastPath = target;
    return true;
  }

  // products/hack/mcp/apps/legacy/screens/organiser-overview.js
  var organiser_overview_exports = {};
  __export(organiser_overview_exports, {
    render: () => render,
    title: () => title
  });

  // products/hack/mcp/apps/legacy/checklist.js
  function optional(record, field) {
    return record && field in record ? record[field] : undefined;
  }
  function checklistActionLabel(item) {
    const verb = { "j.rubric": "Read", "j.conflicts": "Check", "j.scores": "Score" }[optional(item, "id") || item.item_id];
    if (verb) return verb;
    return navigation.targets.find((t) => t.id === item.target_id)?.action_label || "Open";
  }
  var blockedText = {
    event_taken_down: "This event has been taken down.",
    entry_rules_closed: "Entry rules are closed.",
    tie_rule_closed: "Tie-break is closed.",
    judging_setup_locked: "Move back to Entries closed to change this.",
    scores_locked: "Scoring is locked.",
    judging_closed: "Scoring is closed.",
    judging_not_open: "Judging is not open yet.",
    nothing_assigned: "No teams assigned yet.",
    join_team_first: "Join a team first.",
    entry_not_ready: "Finish the steps above first.",
    teams_locked: "Teams are closed.",
    entry_unavailable: "Entries are closed.",
    conduct_record_only: "No acceptance recorded."
  };
  function renderChecklist({ ui, checklist, title: title4 = "Checklist", renderAction, before = "", listStyle = "" }) {
    const card = ui.el("section", { class: "card" });
    card.innerHTML = `<h2>${ui.esc(title4)}</h2>${before}`;
    let number = 0;
    function list(items2) {
      const ul = ui.el("ul", { class: "steps" });
      if (listStyle) ul.setAttribute("style", listStyle);
      items2.forEach((item) => {
        number++;
        const done = item.state === "done";
        const opted = item.state === "not_needed";
        const isOptional = optional(item, "optional");
        const canDismiss = !done && optional(item, "can_dismiss");
        const cls = [done ? "done" : "", isOptional || optional(item, "settled") ? "opt" : "", !done && checklist.next?.item_id === item.id ? "now" : ""].filter(Boolean).join(" ");
        const li = ui.el("li", { class: cls, "data-checklist-id": item.id, ...item.id === "j.invite" ? { id: "invite" } : item.id === "j.coc" ? { id: "conduct" } : item.id === "j.closes" ? { id: "closes" } : {}, tabindex: "-1" });
        const tick = done ? '<span class="tick">\u2713</span>' : `<span class="tick"><span class="num">${number}</span></span>`;
        const detail = [isOptional && !done && !opted && item.id !== "j.closes" ? "Optional" : "", opted ? "Not needed" : optional(item, "detail") || !done && blockedText[optional(item, "blocked_reason")] || ""].filter(Boolean).join(" \xB7 ");
        li.innerHTML = tick + `<span class="what"><b>${ui.esc(item.label)}</b><span class="sub">${ui.esc(detail)}</span></span>`;
        const actions = canDismiss ? ui.el("span", { class: "step-actions act" }) : li;
        if (!done && !opted && optional(item, "actionable")) {
          const custom = renderAction?.(item);
          if (typeof custom === "string") li.insertAdjacentHTML("beforeend", custom);
          else if (custom) li.append(custom);
          else if (!renderAction && item.link?.href) actions.append(ui.el("a", { class: `btn${checklist.next?.item_id === item.id ? " primary" : " quiet"} sm${canDismiss ? "" : " act"}`, href: item.link.href, text: checklistActionLabel(item) }));
        }
        if (canDismiss) {
          actions.append(ui.el("button", { class: "btn quiet sm", type: "button", "data-checklist-mark": item.id, "data-restore": String(opted), "data-dismiss": "", text: opted ? "Use this item" : "Not needed" }));
          li.append(actions);
        }
        ul.append(li);
      });
      return ul;
    }
    const items = checklist.items || [];
    for (const [group, label] of [["earlier_required", "Earlier required"], ["current", ""], ["earlier_optional", "Earlier items"], ["history", "History"]]) {
      const rows = items.filter((i) => (optional(i, "group") || "current") === group);
      if (!rows.length) continue;
      if (!label) card.append(list(rows));
      else {
        const details = ui.el("details", {});
        details.open = group === "earlier_required" && rows.some((i) => i.actionable && i.state !== "done");
        details.append(ui.el("summary", { text: label }), list(rows));
        card.append(details);
      }
    }
    return card;
  }
  function bindChecklist(node, { api, slug, refresh, alive = () => true, ui }) {
    const live2 = ui.live(node);
    node.querySelectorAll("[data-checklist-mark]").forEach((button) => button.addEventListener("click", async () => {
      const id = button.dataset.checklistMark;
      button.disabled = true;
      try {
        const r = await api.api(button.dataset.restore === "true" ? "DELETE" : "POST", `/v1/hack/events/${encodeURIComponent(slug)}/checklist/not-needed/${encodeURIComponent(id)}`);
        if (!alive()) return;
        if (!r.ok) {
          button.disabled = false;
          live2(ui.errText(r), "err", button);
          return;
        }
        await refresh();
        const row = document.querySelector(`[data-checklist-id="${id}"]`);
        if (row) {
          const details = row.closest("details");
          if (details) details.open = true;
          (row.querySelector("[data-checklist-mark]") || row).focus();
          ui.live(row.closest("main") || row)("Saved", "ok");
        }
      } catch (_) {
        if (alive()) {
          button.disabled = false;
          live2("Cannot reach the server.", "err", button);
        }
      }
    }));
  }

  // products/hack/mcp/apps/legacy/screens/_orgA-util.js
  function canScoreAsJudge(data) {
    return !!data.can?.judge && ["judging", "results", "archived"].includes(data.event.stage);
  }
  function adminLock(main, admin, ev, endedText) {
    const archived = !admin && ev && ev.stage === "archived";
    if (!admin && !archived) return;
    const banner = document.createElement("div");
    banner.className = "note warn";
    banner.setAttribute("role", "alert");
    banner.textContent = admin ? "Viewing as platform admin. Everything here is read only." : endedText || "This event has ended. Settings can't change any more.";
    main.insertBefore(banner, main.firstChild);
    main.querySelectorAll("button, input, textarea, select").forEach((n) => {
      if (n.hasAttribute("data-admin-live")) return;
      n.disabled = true;
    });
  }
  var STAGE_ORDER = ["draft", "open", "building", "judging", "results", "archived"];
  function backwardEffect(next) {
    if (next === "draft") return "People who joined stay, but the join link stops working until you open it again.";
    if (next === "open" || next === "building") return "Entries open again. People who joined stay.";

    return "Judging opens again. Scores can change; publish again from Home afterwards.";
  }
  var FORWARD_EFFECT = {
    open: "Sign-up opens. Participants can join and apply, and judges can use their invite link.",
    building: "Entries open. Teams can edit their entry and website until their deadline or the start of judging.",

    judging: "Teams can no longer edit their entry, team or website. Judges receive a notification email and can score eligible entries.",
    results: "Scoring and sign-up stop. Publish results when you are ready."
  };
  async function judgingSetupSummary(ctx) {
    const base = "/v1/hack/events/" + encodeURIComponent(ctx.event.event.slug);
    const [settings, dashboard] = await Promise.all([
      ctx.api.api("GET", base + "/judging/settings"),
      ctx.api.api("GET", base + "/judging/dashboard")
    ]);
    if (!settings.ok || !dashboard.ok) throw new Error("Could not load judging setup.");
    const data = settings.data, coverage = dashboard.data.coverage;
    const root = "/e/" + encodeURIComponent(ctx.event.event.slug) + "/manage?s=";
    const setup = root + "settings&tab=judging#";
    const grid = root + "assignments&grid=" + (data.assignment_mode === "panel" ? "panel" : "manual") + "#jg-grid-rows";
    const selection = setup + "organiser-judges";
    const automatic = data.assignment_mode === "automatic";
    const restricted = ["manual", "panel"].includes(data.assignment_mode);
    const range = coverage.min === coverage.max ? String(coverage.min) : coverage.min + "\u2013" + coverage.max;
    const perTeam = automatic ? "Judges per team: " + data.judges_per_team : restricted ? range + " per team" : "Every team can be scored by " + range + (coverage.max === 1 ? " judge" : " judges");
    const lines = [
      ["Mode: " + ({ open: "Open", automatic: "Automatic", manual: "Manual", panel: "Panel" }[data.assignment_mode] || data.assignment_mode), setup + "mode"],
      [perTeam, restricted ? grid : setup + (automatic ? "jg-per" : "organiser-judges")],
      ["Who judges: " + (data.judges.map((j) => j.name + (j.organiser ? " (organiser)" : "")).join(", ") || "No judges"), selection],
      [coverage.short.length ? "Short: " + coverage.short.map((t) => t.name + " (" + t.have + " of " + coverage.target + ")").join(", ") : "Every team has at least " + coverage.min + (coverage.min === 1 ? " judge" : " judges"), root + "judging"]
    ];
    const node = document.createElement("div");
    node.addEventListener("click", (e) => {
      if (e.target.closest("a[href]")) node.closest(".dialog")?.querySelector("[data-cancel]")?.click();
    });
    node.dataset.judgingSetup = "";
    node.short = coverage.short.length > 0 || !data.judges.length;
    node.innerHTML = lines.map(([label, link]) => `<p><a href="${esc(link)}">${esc(label)}</a></p>`).join("");
    return node;
  }
  function stagePicker(current, offered, opts = {}) {
    return new Promise((resolve3) => {
      const order = STAGE_ORDER.filter((s) => offered.includes(s) && s !== "archived");
      const curIdx = order.indexOf(current);
      const choices = order.filter((s) => s !== current);
      if (!choices.length) {
        resolve3("");
        return;
      }
      const nextIdx = curIdx >= 0 && curIdx < order.length - 1 ? curIdx + 1 : choices.length - 1;
      const scrim = document.createElement("div");
      scrim.className = "scrim";
      scrim.innerHTML = `<div class="dialog" role="dialog" aria-modal="true" aria-labelledby="stage-title"><h2 id="stage-title">Change stage</h2><div class="field"><label>New stage<select class="select" id="stage-pick">${choices.map((s) => `<option value="${esc(s)}"${s === order[nextIdx] ? " selected" : ""}>${esc(stageLabel(s))}</option>`).join("")}</select></label></div><p class="note warn" id="stage-warn" hidden></p><div id="stage-setup"></div><div class="acts"><button class="btn" data-cancel type="button">Cancel</button><button class="btn primary" data-confirm type="button">Continue</button></div></div>`;
      const sel = scrim.querySelector("#stage-pick");
      const warn = scrim.querySelector("#stage-warn");
      let painting = 0;
      async function paint() {
        const target = sel.value;
        const back = order.indexOf(target) < curIdx;
        warn.hidden = false;
        warn.textContent = back ? backwardEffect(target) : FORWARD_EFFECT[target] || "";
        const token = ++painting;
        const setup = scrim.querySelector("#stage-setup");
        const confirm = scrim.querySelector("[data-confirm]");
        setup.replaceChildren();
        confirm.textContent = target === "judging" ? "Start anyway" : "Continue";
        confirm.disabled = target === "judging";
        if (target === "judging") {
          try {
            const node = await judgingSetupSummary(opts.ctx);
            if (token !== painting) return;
            setup.append(node);
            confirm.disabled = false;
            confirm.textContent = node.short ? "Start anyway" : "Start judging";
          } catch (e) {
            if (token === painting) warn.textContent = e.message;
          }
        }
      }
      sel.addEventListener("change", paint);
      paint();
      const previous = document.activeElement;
      function done(value) {
        document.removeEventListener("keydown", keydown, true);
        scrim.remove();
        if (previous && previous.focus) previous.focus();
        resolve3(value);
      }
      function keydown(e) {
        if (e.key === "Escape") {
          e.preventDefault();
          done("");
          return;
        }
        if (e.key === "Tab") {
          const items = [...scrim.querySelectorAll("select,button,a[href]")].filter((el2) => !el2.disabled);
          const i = items.indexOf(document.activeElement);
          e.preventDefault();
          items[(i + (e.shiftKey ? items.length - 1 : 1) + items.length) % items.length].focus();
        }
      }
      scrim.querySelector("[data-cancel]").addEventListener("click", () => done(""));
      scrim.querySelector("[data-confirm]").addEventListener("click", () => done(sel.value));
      scrim.addEventListener("click", (e) => {
        if (e.target === scrim) done("");
      });
      document.addEventListener("keydown", keydown, true);
      document.body.append(scrim);
      sel.focus();
    });
  }
  async function formDialog(ui, { title: title4, body, saveLabel = "Save", cancelLabel = "Cancel", focus = "first-field", primary = "save" }, onSave) {
    for (; ; ) {
      const action = await ui.dialog({
        title: title4,
        body,
        buttons: [
          { label: cancelLabel, value: "cancel", className: primary === "cancel" ? "btn primary" : "btn", attrs: { "data-cancel": "" } },
          { label: saveLabel, value: "save", className: primary === "save" ? "btn primary" : "btn" }
        ],
        escapeValue: "cancel",
        focus
      });
      if (action !== "save") return false;
      if (await onSave()) return true;
    }
  }

  // products/hack/mcp/apps/frame/tour.js
  function startTour() {
  }

  // products/hack/mcp/apps/legacy/schedule.js
  var MOVES = {
    open: "Open sign-up",
    building: "Start building",

    judging: "Start judging",
    results: "Finish judging",
    publish_results: "Publish results"
  };
  var SOON_MS = 15 * 60 * 1e3;
  function timeOnly(ui, iso, ev) {
    const full = ui.dateTime(iso, ev);
    const i = full.lastIndexOf(", ");
    return i >= 0 ? full.slice(i + 2) : full;
  }
  function sameDay(ui, a, b, ev) {
    return ui.dateOnly(a, ev) === ui.dateOnly(b, ev);
  }
  function cueHeading(ui, ev, step, now = Date.now()) {
    const c = optional(step, "cue");
    if (!c) return "";
    const label = MOVES[step.kind === "publish_results" ? "publish_results" : optional(step, "stage")] || step.label;
    const nowIso = new Date(now).toISOString();
    const at = sameDay(ui, c.start_at, nowIso, ev) ? timeOnly(ui, c.start_at, ev) : ui.dateTime(c.start_at, ev);
    let phrase;
    switch (c.key) {
      case "entry_deadline":
        phrase = c.now ? "Entries are due now" : "Entries were due at " + at;
        break;
      case "event_start":
        phrase = c.now ? "The event starts now" : "The event started at " + at;
        break;
      case "event_end":
        phrase = c.now ? "The event ends now" : "The event ended at " + at;
        break;
      case "judging_end":
        phrase = c.now ? "Judging closes now" : "Judging closed at " + at;
        break;
      default:
        phrase = c.now ? c.title + " is now" : c.title + " was at " + at;
    }
    return phrase + ". " + label + "?";
  }

  // products/hack/mcp/apps/legacy/stage-announce.js
  function suggestedAnnouncement(move, opts) {
    const back = !!(opts && opts.back);
    if (move === "publish_results") {
      return { title: "Results are out", body: "Results are out. See them on the event page." };
    }
    if (back) {
      switch (move) {
        case "draft":
          return { title: "Sign-up is paused", body: "Sign-up is paused for now. Everyone who joined stays in." };
        case "open":
        case "building":
          return { title: "Entries are open again", body: "Entries are open again. You can edit your entry and website." };

        case "judging":
          return { title: "Judging has reopened", body: "Judging has reopened. Entries stay as they are." };
      }
      return null;
    }
    switch (move) {
      case "open":
        return { title: "Sign-up is open", body: "Sign-up is open. Join with the event link and find a team." };
      case "building":
        return { title: "Building has started", body: "Building has started. Add your entry and website before entries close." };

      case "judging":
        return { title: "Judging has started", body: "Judging has started. Entries, teams and websites can no longer be changed." };
      case "results":
        return { title: "Judging is done", body: "Judging is done. Results are coming soon." };
      case "archived":
        return { title: "The event has ended", body: "The event has ended. Thanks for taking part. The event page stays up as a record." };
    }
    return null;
  }

  // products/hack/mcp/apps/legacy/screens/_stage-announce-dialog.js
  async function offerStageAnnouncement(ctx, { move, back, emailableCount, setLive }) {
    if (back || ctx.noAnnounce) return;
    if (ctx.event.organiser?.counts?.participants === 0) return;
    const ui = ctx.ui;
    const api = ctx.api.api;
    const ev = ctx.event.event;
    const suggestion = suggestedAnnouncement(move, { back, eventTitle: ev.title });
    if (!suggestion) return;
    const announcePath = "/v1/hack/events/" + encodeURIComponent(ev.slug) + "/announcements";
    const body = document.createElement("div");
    body.innerHTML = `<p class="form-intro">Post an announcement about this change. You can edit it first.</p>
<div class="field"><label for="sa-title">Title</label><input class="input" id="sa-title" maxlength="120" value="${ui.esc(suggestion.title)}"></div>
<div class="field"><label for="sa-body">Message</label><textarea class="input" id="sa-body" rows="4" maxlength="3000">${ui.esc(suggestion.body)}</textarea></div>
<label class="check"><input type="checkbox" id="sa-email"${emailableCount ? "" : " disabled"}><span><b>Email ${emailableCount} participants</b><span>${emailableCount ? "Editing it later never sends another email." : "No participant has an email address yet."}</span></span></label>`;
    const q = (sel) => body.querySelector(sel);
    await formDialog(ui, { title: "Tell participants?", body, saveLabel: "Post", cancelLabel: "Don't post", primary: "cancel", focus: 0 }, async () => {
      body.querySelectorAll(".err").forEach((n) => n.remove());
      const t = q("#sa-title").value.trim(), b = q("#sa-body").value.trim();
      if (!t) {
        q("#sa-title").insertAdjacentHTML("afterend", '<p class="err">Title is required.</p>');
        return false;
      }
      if (!b) {
        q("#sa-body").insertAdjacentHTML("afterend", '<p class="err">Message is required.</p>');
        return false;
      }
      const emailChecked = q("#sa-email").checked;
      try {
        const r = await api("POST", announcePath, { title: t, body: b, email_participants: emailChecked });
        if (!r.ok) {
          body.insertAdjacentHTML("beforeend", `<p class="err">${ui.esc(ui.errText(r))}</p>`);
          return false;
        }
        if (!emailChecked) {
          setLive("Posted", "ok");
        } else {
          const queued = r.data.emails_queued || 0;
          if (queued === 0) {
            setLive("Posted. Nobody had an email address on file, so no email was sent.", "err");
          } else {
            const copy = r.data.organiser_copied ? " (including a copy to you)" : "";
            setLive(`Posted and emailed to ${queued} ${queued === 1 ? "person" : "people"}${copy}.`, "ok");
          }
        }
        return true;
      } catch (e) {
        body.insertAdjacentHTML("beforeend", '<p class="err">Cannot reach the server.</p>');
        return false;
      }
    });
  }

  // products/hack/mcp/apps/legacy/screens/_publish-results.js
  function scoresChangedSincePublish(results, preview, previewOk = true) {
    if (!results || !previewOk) return false;
    const totals = (rows) => new Map((rows || []).map((row) => [row.team_id, row.total]));
    const pub = totals(results), cur = totals(preview);
    return [.../* @__PURE__ */ new Set([...pub.keys(), ...cur.keys()])].some((id) => pub.get(id) !== cur.get(id));
  }
  async function loadStandings(ctx) {
    const base = "/v1/hack/events/" + encodeURIComponent(ctx.event.event.slug);
    const [published, preview] = await Promise.all([
      ctx.api.api("GET", base + "/results"),
      ctx.api.api("GET", base + "/judging/preview")
    ]);
    return {
      published,
      preview,
      results: published.ok ? published.data?.results || (Array.isArray(published.data) ? published.data : []) : null,
      rows: preview.ok ? preview.data?.results || [] : []
    };
  }
  function savedPlace(row, group, results) {
    const saved2 = (results || []).find((r) => r.team_id === row.team_id);
    if (!saved2 || saved2.tie_decider !== "organiser" || saved2.total !== row.total) return null;
    const first = Number(row.rank);
    if (saved2.rank < first || saved2.rank >= first + group.length) return null;
    if (!group.every((r) => (results || []).some((old) => old.team_id === r.team_id && old.total === r.total && old.rank >= first && old.rank < first + group.length))) return null;
    return saved2.rank;
  }
  async function publishResults(ctx, { setLive, button, confirmText }) {
    const { ui } = ctx;
    const ev = ctx.event.event;
    button.disabled = true;
    try {
      const state = await loadStandings(ctx);
      if (!ctx.alive()) return;
      for (const r2 of [state.published, state.preview]) {
        if (!r2.ok) {
          setLive(ui.errText(r2), "err");
          return;
        }
      }
      const published = !!ev.results_published || !!state.results?.length;
      const label = published ? "Publish again" : "Publish results";
      const body = [ui.el("p", { text: confirmText || "This replaces the public snapshot with the standings right now. Continue?" })];
      const table = ui.el("table", { class: "t" });
      table.innerHTML = "<thead><tr><th>Rank</th><th>Team</th><th>Score</th></tr></thead>";
      const tbody = ui.el("tbody");
      const byRank = {};
      state.rows.forEach((row) => {
        var _a;
        const tr = ui.el("tr");
        tr.append(
          ui.el("td", { text: row.rank == null ? "Not scored" : "#" + row.rank }),
          ui.el("td", { text: row.team_name || "A team" }),
          ui.el("td", { text: row.total == null ? "No score" : String(row.total) })
        );
        tbody.appendChild(tr);
        if (row.tied && row.rank != null) (byRank[_a = row.rank] || (byRank[_a] = [])).push(row);
      });
      table.appendChild(tbody);
      body.push(table);
      const inputs = [];
      if (Object.keys(byRank).length) body.push(ui.el("p", { text: "Some teams tie. Give each one a final place:" }));
      for (const [rank, rows] of Object.entries(byRank)) {
        body.push(ui.el("p", { class: "small muted", text: "Tied for #" + rank + ":" }));
        const group = ui.el("div", { class: "tie-group" });
        rows.forEach((row) => {
          const id = "pub-tie-" + row.team_id;
          const input = ui.el("input", { "data-help": "ties", class: "input", id, type: "number", min: "1", step: "1", value: String(savedPlace(row, rows, state.results) ?? row.rank) });
          group.append(ui.el("label", { for: id, text: row.team_name || "A team" }), input);
          inputs.push({ team_id: row.team_id, input });
        });
        body.push(group);
      }
      if (!await ui.confirm({ title: label + "?", body, confirmLabel: label })) return;
      const r = await ctx.api.api("POST", "/v1/hack/events/" + encodeURIComponent(ev.slug) + "/results/publish", {
        rank_overrides: inputs.map(({ team_id, input }) => ({ team_id, rank: Number(input.value) }))
      });
      if (!r.ok) {
        setLive(ui.errText(r), "err");
        return;
      }
      if (ev.stage !== "archived") await offerStageAnnouncement(ctx, {
        move: "publish_results",
        back: false,
        emailableCount: optional(ctx.event.organiser?.counts, "emailable_participants") || 0,
        setLive
      });
      await ctx.refresh();
    } catch (e) {
      if (!ctx.api.isSignedOut(e)) setLive("Cannot reach the server.", "err");
    } finally {
      button.disabled = false;
    }
  }

  // products/hack/mcp/apps/frame/platform.js
  function onSubmit(form, button, handler) {
    button.addEventListener("click", handler);
  }
  function hasAssistant() {
    return false;
  }

  // products/hack/mcp/apps/legacy/assistant.js
  var FOCUSABLE_SEL2 = "a[href],button,input,select,textarea,[tabindex]";
  var MAX_MESSAGES = 20;
  var MAX_TOTAL_CHARS = 12e3;
  var MAX_MSG_CHARS = 2e3;
  var MOUNT_RACE_MS = 1500;
  function isPhone() {
    return window.innerWidth <= 760;
  }
  function cpLen(s) {
    return [...String(s || "")].length;
  }
  function storageKey(slug, userId) {
    return userId !== null && userId !== void 0 && userId !== "" ? "sh-assistant-" + userId + "-" + slug : "sh-assistant-" + slug;
  }
  function loadHistory(key) {
    try {
      const raw = localStorage.getItem(key);
      if (!raw) return [];
      const parsed = JSON.parse(raw);
      if (!parsed || !Array.isArray(parsed.messages)) return [];
      return parsed.messages.filter((m) => m && (m.role === "user" || m.role === "assistant") && typeof m.content === "string");
    } catch (e) {
      return [];
    }
  }
  function saveHistory(key, messages) {
    try {
      localStorage.setItem(key, JSON.stringify({ messages, updated: Date.now() }));
    } catch (e) {
    }
  }
  function clearHistory(key) {
    try {
      localStorage.removeItem(key);
    } catch (e) {
    }
  }
  function capMessages(messages) {
    const list = messages.slice();
    while (list.length > MAX_MESSAGES) list.shift();
    let total = list.reduce((n, m) => n + cpLen(m.content), 0);
    while (total > MAX_TOTAL_CHARS && list.length > 0) {
      total -= cpLen(list[0].content);
      list.shift();
    }
    while (list.length && list[0].role === "assistant") list.shift();
    return list;
  }
  function normaliseHref(href2) {
    const h = String(href2 || "").replace(/[\s​-‏⁠﻿]/g, "");
    return /^\/\/(e|v1\/skills)\//.test(h) ? h.slice(1) : h;
  }
  function allowedHref(h, slug) {
    return (h.startsWith("/e/" + slug + "/") || h.startsWith("/v1/skills/")) && !h.includes("..");
  }
  var INLINE_RE = /`([^`]+)`|\[([^\]]+)\]\(([^)]+)\)|\*\*([^*]+)\*\*|\*([^*]+)\*/g;
  function appendInline(node, text, slug) {
    let last = 0, m;
    INLINE_RE.lastIndex = 0;
    while (m = INLINE_RE.exec(text)) {
      if (m.index > last) node.append(document.createTextNode(text.slice(last, m.index)));
      if (m[1] !== void 0) {
        node.append(el("code", { text: m[1] }));
      } else if (m[2] !== void 0) {
        const href2 = normaliseHref(m[3]);
        if (allowedHref(href2, slug)) node.append(el("a", { href: href2, text: m[2] }));
        else node.append(document.createTextNode(m[2]));
      } else if (m[4] !== void 0) node.append(el("strong", { text: m[4] }));
      else if (m[5] !== void 0) node.append(el("em", { text: m[5] }));
      last = INLINE_RE.lastIndex;
    }
    if (last < text.length) node.append(document.createTextNode(text.slice(last)));
  }
  function renderMarkdownInto(container, text, slug) {
    const lines = String(text || "").split("\n");
    let i = 0;
    while (i < lines.length) {
      const line = lines[i];
      if (/^```/.test(line)) {
        i++;
        const codeLines = [];
        while (i < lines.length && !/^```/.test(lines[i])) {
          codeLines.push(lines[i]);
          i++;
        }
        i++;
        const pre = document.createElement("pre");
        pre.append(el("code", { text: codeLines.join("\n") }));
        container.append(pre);
        continue;
      }
      if (line.trim() === "") {
        i++;
        continue;
      }
      if (/^[-*]\s+/.test(line)) {
        const ul = document.createElement("ul");
        while (i < lines.length && /^[-*]\s+/.test(lines[i])) {
          const li = document.createElement("li");
          appendInline(li, lines[i].replace(/^[-*]\s+/, ""), slug);
          ul.append(li);
          i++;
        }
        container.append(ul);
        continue;
      }
      if (/^\d+\.\s+/.test(line)) {
        const ol = document.createElement("ol");
        while (i < lines.length && /^\d+\.\s+/.test(lines[i])) {
          const li = document.createElement("li");
          appendInline(li, lines[i].replace(/^\d+\.\s+/, ""), slug);
          ol.append(li);
          i++;
        }
        container.append(ol);
        continue;
      }
      const paraLines = [];
      while (i < lines.length && lines[i].trim() !== "" && !/^```/.test(lines[i]) && !/^[-*]\s+/.test(lines[i]) && !/^\d+\.\s+/.test(lines[i])) {
        paraLines.push(lines[i]);
        i++;
      }
      const p = document.createElement("p");
      paraLines.forEach((l, idx) => {
        if (idx > 0) p.append(document.createElement("br"));
        appendInline(p, l, slug);
      });
      container.append(p);
    }
  }
  async function readSSE(response, onEvent) {
    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      let idx;
      while ((idx = buf.indexOf("\n\n")) !== -1) {
        const chunk = buf.slice(0, idx);
        buf = buf.slice(idx + 2);
        const line = chunk.split("\n").find((l) => l.startsWith("data:"));
        if (!line) continue;
        const jsonStr = line.slice(5).trim();
        if (!jsonStr) continue;
        let data;
        try {
          data = JSON.parse(jsonStr);
        } catch (e) {
          continue;
        }
        onEvent(data);
      }
    }
  }
  function stageChip(stage) {
    if (stage === "draft" || stage === "open") return "Is my setup done?";
    if (stage === "building") return "When do entries freeze?";
    if (stage === "judging") return "How do I finish judging?";
    if (stage === "results") return "How do I publish results?";
    if (stage === "archived" || stage === "ended") return "Where do I download the results?";
    return "Is my setup done?";
  }
  function checklistChipSafe(checklist) {
    const items = checklist && checklist.items || [];
    const label = checklist && checklist.next && checklist.next.label || (items.find((it) => it.state !== "done") || {}).label;
    return label ? 'What does "' + label + '" mean?' : "What should I do next?";
  }
  function starterChips(stage, checklist) {
    const raw = [stageChip(stage), checklistChipSafe(checklist), "Where do I find the join and judge links?"];
    const seen = /* @__PURE__ */ new Set();
    const out = [];
    for (const c of raw) {
      if (c && !seen.has(c)) {
        seen.add(c);
        out.push(c);
      }
    }
    return out;
  }
  var MONTH_NAMES = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
  function formatResetDate(iso) {
    const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(iso || ""));
    if (!m) return String(iso || "");
    const month = MONTH_NAMES[parseInt(m[2], 10) - 1];
    return month ? parseInt(m[3], 10) + " " + month : String(iso);
  }
  function monthlyBudgetLine(resets) {
    return "The assistant has used this month's budget. It's back on " + formatResetDate(resets) + ".";
  }
  function dailyLimitLine(dailyLimit) {
    return "You've asked " + dailyLimit + " questions today. The limit resets at midnight UTC.";
  }
  var chatStates = /* @__PURE__ */ new Map();
  function getChatState(key) {
    let s = chatStates.get(key);
    if (!s) {
      s = {
        key,
        loaded: false,
        messages: [],
        remainingToday: null,
        limitMessage: "",
        streaming: false,
        turnId: 0,
        turnAcc: "",
        abortController: null,
        open: false,
        // The DOM panel currently showing this chat, shared across mounts
        // (see the H2 note above the map) so an in-flight stream started by
        // an older, now-torn-down mount keeps updating whichever panel is
        // actually on screen right now, not a detached one nobody can see.
        panelEl: null
      };
      chatStates.set(key, s);
    }
    return s;
  }
  var mountedKey = null;
  var mountedState = null;
  var mountPromises = /* @__PURE__ */ new Map();
  var liveCtx = /* @__PURE__ */ new Map();
  var currentScreen = { id: "", tab: "" };
  function setCurrentScreen(screenId, tab) {
    currentScreen = { id: screenId || "", tab: tab || "" };
  }
  function currentTab() {
    try {
      return new URLSearchParams(location.search).get("tab") || "";
    } catch (e) {
      return currentScreen.tab;
    }
  }
  function teardownFloating() {
    if (!mountedState) return;
    document.removeEventListener("keydown", mountedState.onKeydown, true);
    if (mountedState.state.panelEl) {
      mountedState.state.panelEl.remove();
      mountedState.state.panelEl = null;
    }
    mountedState.askBtn.remove();
    mountedState = null;
    mountedKey = null;
  }
  var starterRefs = { stage: "", checklist: void 0 };
  async function mountAssistant(ctx, opts) {
    const mounted = ensureMounted(ctx, opts);
    await Promise.race([mounted, new Promise((resolve3) => setTimeout(resolve3, MOUNT_RACE_MS))]);
  }
  async function ensureMounted(ctx, { api, ev, checklist, screenId, tab }) {
    setCurrentScreen(screenId, tab);
    const detail = ctx.event;
    const eligible = hasAssistant() && ctx.role === "organiser" && !!detail && !!detail.can?.manage && !detail.admin_view;
    if (!eligible) {
      teardownFloating();
      return;
    }
    starterRefs = { stage: ev.stage, checklist: checklist ?? detail.checklist };
    const slug = ev.slug;
    const userId = (ctx.me && (ctx.me.id ?? ctx.me.username)) ?? null;
    const key = storageKey(slug, userId);
    liveCtx.set(key, ctx);
    if (mountedKey === key) return;
    teardownFloating();
    const inFlight = mountPromises.get(key);
    if (inFlight) {
      await inFlight;
      return;
    }
    const building = buildFloating(ctx, { api, ev, checklist, slug, key });
    mountPromises.set(key, building);
    try {
      await building;
    } finally {
      mountPromises.delete(key);
      liveCtx.delete(key);
    }
  }
  async function buildFloating(ctx, { api, ev, checklist, slug, key }) {
    let status;
    try {
      status = await api("GET", "/v1/hack/events/" + encodeURIComponent(slug) + "/assistant");
    } catch (e) {
      return;
    }
    const askingNow = liveCtx.get(key);
    if (!askingNow) return;
    if (askingNow.alive && !askingNow.alive()) return;
    if (!status.ok || !status.data || status.data.enabled !== true) return;
    if (mountedKey === key) return;
    const state = getChatState(key);
    if (!state.loaded) {
      state.loaded = true;
      state.messages = capMessages(loadHistory(key));
      state.remainingToday = typeof status.data.remaining_today === "number" ? status.data.remaining_today : null;
    }
    if (!state.limitMessage) {
      if (status.data.budget_reached) state.limitMessage = monthlyBudgetLine(status.data.resets);
      else if (status.data.remaining_today === 0) state.limitMessage = dailyLimitLine(status.data.daily_limit);
    }
    const askBtn = el("button", { class: "btn assistant-fab", type: "button", "data-tour": "assistant", text: "Ask", "aria-expanded": "false", "aria-controls": "assistant-panel-" + slug });
    document.body.append(askBtn);
    function apiKeyHeader() {
      try {
        return ctx.api.apiKey();
      } catch (e) {
        return "";
      }
    }
    function scrollToBottom(thread) {
      if (thread) thread.scrollTop = thread.scrollHeight;
    }
    function renderHint() {
      if (!state.panelEl) return;
      const hintEl = state.panelEl.querySelector("[data-assistant-hint]");
      if (!hintEl) return;
      if (state.limitMessage) {
        hintEl.textContent = state.limitMessage;
        hintEl.className = "note bad small assistant-hint";
        hintEl.hidden = false;
        return;
      }
      if (typeof state.remainingToday === "number" && state.remainingToday <= 5) {
        const n = state.remainingToday;
        hintEl.textContent = n + (n === 1 ? " question left today." : " questions left today.");
        hintEl.className = "small muted assistant-hint";
        hintEl.hidden = false;
        return;
      }
      hintEl.hidden = true;
    }
    function setRemaining(n) {
      if (typeof n === "number") state.remainingToday = n;
      renderHint();
    }
    function bumpRemainingLocal() {
      if (typeof state.remainingToday === "number") state.remainingToday = Math.max(0, state.remainingToday - 1);
      renderHint();
    }
    function disableForLimit(message) {
      state.limitMessage = message;
      if (!state.panelEl) return;
      const ta = state.panelEl.querySelector("[data-assistant-input]");
      const send2 = state.panelEl.querySelector("[data-assistant-send]");
      if (ta) ta.disabled = true;
      if (send2) send2.disabled = true;
      renderHint();
      refocusAfterTurn();
    }
    function announce(text) {
      const live2 = state.panelEl && state.panelEl.querySelector("[data-assistant-live]");
      if (!live2) return;
      live2.textContent = "";
      requestAnimationFrame(() => {
        if (live2.isConnected) live2.textContent = text;
      });
    }
    function refocusAfterTurn() {
      if (!state.panelEl) return;
      const active = document.activeElement;
      if (active !== state.panelEl.querySelector("[data-assistant-send]") && active !== document.body) return;
      const ta = state.panelEl.querySelector("[data-assistant-input]");
      const close = state.panelEl.querySelector("[data-assistant-close]");
      if (ta && !ta.disabled) ta.focus();
      else if (close) close.focus();
    }
    function syncSendButton() {
      if (!state.panelEl) return;
      const ta = state.panelEl.querySelector("[data-assistant-input]");
      const send2 = state.panelEl.querySelector("[data-assistant-send]");
      const thread = state.panelEl.querySelector("[data-assistant-thread]");
      if (thread) thread.setAttribute("aria-busy", state.streaming ? "true" : "false");
      if (!ta || !send2) return;
      if (state.streaming) {
        send2.textContent = "Stop";
        send2.disabled = false;
        return;
      }
      send2.textContent = "Send";
      send2.disabled = state.limitMessage ? true : ta.value.trim() === "";
    }
    function renderAssistantBubble(thread, text, { thinking, acts } = {}) {
      const bubble = document.createElement("div");
      bubble.className = "assistant-bubble";
      if (thinking) bubble.append(el("p", { class: "assistant-thinking", text: "Thinking\u2026" }));
      else renderMarkdownInto(bubble, text, slug);
      const wrap = document.createElement("div");
      wrap.className = "assistant-msg assistant";
      wrap.append(bubble);
      if (acts) wrap.append(acts);
      thread.append(wrap);
      return wrap;
    }
    function retryActsRow(onRetry) {
      const acts = document.createElement("div");
      acts.className = "assistant-acts";
      const retryBtn = el("button", { class: "btn quiet sm", type: "button", "data-assistant-retry": "", text: "Retry" });
      retryBtn.addEventListener("click", onRetry);
      acts.append(retryBtn);
      return acts;
    }
    function appendErrorLine(thread, message, { retry = true } = {}) {
      if (!thread) return;
      const row = document.createElement("div");
      row.className = "note bad small assistant-error";
      row.append(el("span", { text: message }));
      if (retry) {
        const retryBtn = el("button", { class: "btn quiet sm", type: "button", text: "Retry" });
        retryBtn.addEventListener("click", () => {
          row.remove();
          retryLast();
        });
        row.append(retryBtn);
      }
      thread.append(row);
      scrollToBottom(thread);
    }
    function hideChipsAndSub() {
      if (!state.panelEl) return;
      const chips = state.panelEl.querySelector("[data-assistant-chips]");
      const sub = state.panelEl.querySelector("[data-assistant-sub]");
      if (chips) chips.remove();
      if (sub) sub.remove();
    }
    function renderThread() {
      if (!state.panelEl) return;
      const thread = state.panelEl.querySelector("[data-assistant-thread]");
      if (!thread) return;
      thread.querySelectorAll("[data-assistant-structural]").forEach((n) => n.remove());
      const frag = document.createDocumentFragment();
      state.messages.forEach((m, idx) => {
        const isLast = idx === state.messages.length - 1;
        if (m.role === "user") {
          const node = el("div", { class: "assistant-msg user", text: m.content });
          node.setAttribute("data-assistant-structural", "");
          frag.append(node);
          if (isLast && !state.streaming) {
            const row = document.createElement("div");
            row.className = "assistant-acts";
            row.setAttribute("data-assistant-structural", "");
            const retryBtn = el("button", { class: "btn quiet sm", type: "button", "data-assistant-retry": "", text: "Retry" });
            retryBtn.addEventListener("click", () => retryLast());
            row.append(retryBtn);
            frag.append(row);
          }
          return;
        }
        const acts = isLast && !state.streaming ? retryActsRow(() => retryLast()) : null;
        const wrap = renderAssistantBubble(frag, m.content, { acts });
        wrap.setAttribute("data-assistant-structural", "");
        if (acts) acts.insertBefore(copyButton(m.content, "Copy"), acts.firstChild);
      });
      if (state.streaming) {
        const wrap = renderAssistantBubble(frag, state.turnAcc, { thinking: !state.turnAcc });
        wrap.setAttribute("data-assistant-structural", "");
        wrap.setAttribute("data-assistant-live-turn", "");
      }
      thread.prepend(frag);
      scrollToBottom(thread);
    }
    function updateLiveBubble() {
      if (!state.panelEl) return;
      const thread = state.panelEl.querySelector("[data-assistant-thread]");
      const wrap = thread && thread.querySelector("[data-assistant-live-turn]");
      if (!wrap) {
        renderThread();
        return;
      }
      const bubble = wrap.querySelector(".assistant-bubble");
      bubble.innerHTML = "";
      renderMarkdownInto(bubble, state.turnAcc, slug);
      scrollToBottom(thread);
    }
    async function runTurn() {
      const myTurn = ++state.turnId;
      state.streaming = true;
      state.turnAcc = "";
      renderThread();
      syncSendButton();
      const controller = new AbortController();
      state.abortController = controller;
      const headers = { "Content-Type": "application/json" };
      const k = apiKeyHeader();
      if (k) headers["X-API-Key"] = k;
      let res;
      try {
        res = await fetch("/v1/hack/events/" + encodeURIComponent(slug) + "/assistant", {
          method: "POST",
          headers,
          // screen/tab: point 5 -- read live off the module-level ref, not a
          // value captured when this panel was built, since the panel stays
          // open while the person navigates to a different organiser screen.
          body: JSON.stringify({ messages: state.messages.map((m) => ({ role: m.role, content: m.content })), screen: currentScreen.id, tab: currentTab() }),
          signal: controller.signal
        });
      } catch (e) {
        if (state.turnId !== myTurn) return;
        state.streaming = false;
        renderThread();
        syncSendButton();
        if (!(e && e.name === "AbortError")) appendErrorLine(state.panelEl && state.panelEl.querySelector("[data-assistant-thread]"), "Cannot reach the server.");
        refocusAfterTurn();
        return;
      }
      if (!res.ok) {
        if (state.turnId !== myTurn) return;
        let data = {};
        try {
          data = await res.json();
        } catch (e) {
        }
        if (state.turnId !== myTurn) return;
        state.streaming = false;
        let poppedText = "";
        if (res.status >= 400 && res.status < 500 && state.messages.length && state.messages[state.messages.length - 1].role === "user") {
          poppedText = state.messages[state.messages.length - 1].content;
          state.messages = state.messages.slice(0, -1);
          saveHistory(key, state.messages);
        }
        renderThread();
        syncSendButton();
        const thread2 = state.panelEl && state.panelEl.querySelector("[data-assistant-thread]");
        let msg, retry = true;
        if (res.status === 400) {
          msg = cpLen(poppedText) > MAX_MSG_CHARS ? "That question is too long. Shorten it and try again." : data && typeof data.error === "string" && data.error || "Something went wrong. Refresh the page and try again.";
          if (state.panelEl) {
            const ta = state.panelEl.querySelector("[data-assistant-input]");
            if (ta) {
              ta.value = poppedText;
              ta.dispatchEvent(new Event("input"));
            }
          }
        } else {
          msg = data && typeof data.error === "string" && data.error || "Something went wrong. Refresh the page and try again.";
        }
        if (data && (data.code === "daily_limit" || data.code === "monthly_budget")) {
          disableForLimit(msg);
          retry = false;
        }
        if (data && typeof data.remaining_today === "number") setRemaining(data.remaining_today);
        appendErrorLine(thread2, msg, { retry });
        refocusAfterTurn();
        return;
      }
      let acc = "", abortedByUser = false, midStreamError = "", doneReceived = false;
      try {
        await readSSE(res, (evt) => {
          if (state.turnId !== myTurn) return;
          if (typeof evt.delta === "string") {
            acc += evt.delta;
            state.turnAcc = acc;
            updateLiveBubble();
          } else if (evt.done) {
            doneReceived = true;
            setRemaining(evt.remaining_today);
          } else if (evt.error) {
            midStreamError = evt.message || "The assistant couldn't answer. Try again.";
          }
        });
      } catch (e) {
        if (e && e.name === "AbortError") abortedByUser = true;
        else midStreamError = midStreamError || "Cannot reach the server.";
      }
      if (state.turnId !== myTurn) return;
      if (!doneReceived && !midStreamError && !abortedByUser) midStreamError = "The assistant couldn't answer. Try again.";
      if (!doneReceived && (abortedByUser || midStreamError)) bumpRemainingLocal();
      state.streaming = false;
      state.abortController = null;
      const text = acc.trim() ? acc : "";
      if (text) {
        state.messages.push({ role: "assistant", content: acc });
        state.messages = capMessages(state.messages);
        saveHistory(key, state.messages);
      }
      state.turnAcc = "";
      renderThread();
      if (text && !abortedByUser) announce(acc);
      const thread = state.panelEl && state.panelEl.querySelector("[data-assistant-thread]");
      if (midStreamError) appendErrorLine(thread, midStreamError);
      syncSendButton();
      refocusAfterTurn();
    }
    function retryLast() {
      if (state.streaming) return;
      if (!navigator.onLine) {
        appendErrorLine(state.panelEl && state.panelEl.querySelector("[data-assistant-thread]"), "You're offline. Reconnect and try again.");
        return;
      }
      if (state.messages.length && state.messages[state.messages.length - 1].role === "assistant") {
        state.messages = state.messages.slice(0, -1);
      }
      saveHistory(key, state.messages);
      runTurn();
    }
    function send(text) {
      if (!text || state.streaming) return;
      hideChipsAndSub();
      state.messages.push({ role: "user", content: text });
      state.messages = capMessages(state.messages);
      saveHistory(key, state.messages);
      runTurn();
    }
    function buildPanel() {
      const phone = isPhone();
      const panel = document.createElement("div");
      panel.id = "assistant-panel-" + slug;
      panel.className = "assistant-panel" + (phone ? " sheet" : "");
      panel.dataset.phone = phone ? "1" : "";
      panel.setAttribute("role", phone ? "dialog" : "complementary");
      if (phone) panel.setAttribute("aria-modal", "true");
      panel.setAttribute("aria-label", "Ask about this event");
      const head = el("div", { class: "assistant-head" });
      head.append(el("h2", { text: "Ask about this event" }));
      const acts = el("div", { class: "assistant-head-acts" });
      const newChatBtn = el("button", { class: "btn quiet sm", type: "button", text: "New chat" });
      const closeBtn = el("button", { class: "icon-btn", type: "button", "data-assistant-close": "", "aria-label": "Close", text: "\u2715" });
      acts.append(newChatBtn, closeBtn);
      head.append(acts);
      panel.append(head);
      if (state.messages.length === 0) {
        panel.append(el("p", { class: "assistant-sub small muted", "data-assistant-sub": "", text: "Short answers, with a link to where to act. It can't change anything." }));
      }
      const thread = el("div", { class: "assistant-thread", "data-assistant-thread": "", "aria-busy": state.streaming ? "true" : "false" });
      panel.append(thread);
      if (state.messages.length === 0 && !state.streaming) {
        const chips = el("div", { class: "assistant-chips", "data-assistant-chips": "" });
        starterChips(starterRefs.stage, starterRefs.checklist).forEach((text) => {
          const chip = el("button", { class: "chip", type: "button", text });
          chip.addEventListener("click", () => {
            trySend(text);
          });
          chips.append(chip);
        });
        panel.append(chips);
      }
      const compose = el("div", { class: "assistant-compose" });
      const row = el("div", { class: "assistant-input-row" });
      const ta = el("textarea", { class: "input assistant-textarea", "data-assistant-input": "", placeholder: "Ask about this event\u2026", rows: "1", maxlength: String(MAX_MSG_CHARS) });
      const sendBtn = el("button", { class: "btn primary sm", type: "button", "data-assistant-send": "", text: "Send" });
      sendBtn.disabled = true;
      ta.value = state.draft || "";
      row.append(ta, sendBtn);
      compose.append(row);
      const hint = el("p", { class: "small muted assistant-hint", "data-assistant-hint": "" });
      hint.hidden = true;
      compose.append(hint);
      panel.append(compose);
      panel.append(el("div", { class: "sr-only", role: "status", "aria-live": "polite", "data-assistant-live": "" }));
      function grow() {
        ta.style.height = "auto";
        ta.style.height = ta.scrollHeight + "px";
      }
      function trySend(text) {
        if (!text || state.streaming) return;
        if (!navigator.onLine) {
          appendErrorLine(thread, "You're offline. Reconnect and try again.");
          return;
        }
        ta.value = "";
        state.draft = "";
        grow();
        syncSendButton();
        send(text);
      }
      ta.addEventListener("input", () => {
        state.draft = ta.value;
        grow();
        syncSendButton();
      });
      ta.addEventListener("keydown", (e) => {
        if (e.key === "Enter" && !e.shiftKey && !e.isComposing && e.keyCode !== 229) {
          e.preventDefault();
          trySend(ta.value.trim());
        }
      });
      sendBtn.addEventListener("click", () => {
        if (state.streaming) {
          state.abortController?.abort();
          return;
        }
        trySend(ta.value.trim());
      });
      newChatBtn.addEventListener("click", () => {
        if (state.streaming) state.abortController?.abort();
        state.turnId++;
        state.streaming = false;
        state.abortController = null;
        state.turnAcc = "";
        state.messages = [];
        clearHistory(key);
        document.removeEventListener("keydown", onKeydown, true);
        panel.remove();
        state.panelEl = null;
        openPanel();
      });
      closeBtn.addEventListener("click", () => {
        if (state.streaming) state.abortController?.abort();
        closePanel();
      });
      if (phone) {
        panel.addEventListener("click", (e) => {
          if (e.target.closest("a[href]")) closePanel();
        });
      }
      if (state.limitMessage) {
        ta.disabled = true;
        sendBtn.disabled = true;
      }
      requestAnimationFrame(grow);
      return panel;
    }
    function onKeydown(e) {
      if (!state.panelEl) return;
      if (document.querySelector(".scrim") || document.querySelector(".tour-card")) return;
      if (e.key === "Escape") {
        e.preventDefault();
        if (state.streaming) {
          state.abortController?.abort();
          return;
        }
        closePanel();
        return;
      }
      if (state.panelEl.dataset.phone === "1" && e.key === "Tab") {
        const list = Array.from(state.panelEl.querySelectorAll(FOCUSABLE_SEL2)).filter((x) => !x.disabled && x.tabIndex !== -1 && !x.hidden);
        if (!list.length) return;
        e.preventDefault();
        const idx = list.indexOf(document.activeElement);
        const next = idx === -1 ? 0 : (idx + (e.shiftKey ? list.length - 1 : 1)) % list.length;
        list[next].focus();
      }
    }
    function panelIsLive() {
      return !!(state.panelEl && state.panelEl.isConnected);
    }
    function openPanel() {
      if (panelIsLive()) return;
      state.panelEl = buildPanel();
      document.body.append(state.panelEl);
      state.open = true;
      askBtn.setAttribute("aria-expanded", "true");
      document.addEventListener("keydown", onKeydown, true);
      renderThread();
      renderHint();
      state.panelEl.querySelector("[data-assistant-input]")?.focus();
    }
    function closePanel() {
      if (!panelIsLive()) {
        state.panelEl = null;
        return;
      }
      document.removeEventListener("keydown", onKeydown, true);
      state.panelEl.remove();
      state.panelEl = null;
      state.open = false;
      askBtn.setAttribute("aria-expanded", "false");
      if (askBtn.isConnected) askBtn.focus();
    }
    askBtn.addEventListener("click", () => {
      if (panelIsLive()) closePanel();
      else openPanel();
    });
    mountedKey = key;
    mountedState = { askBtn, state, onKeydown };
    if (state.open) openPanel();
  }

  // products/hack/mcp/apps/legacy/screens/organiser-overview.js
  var STAGE_ORDER2 = ["draft", "open", "building", "judging", "results", "archived"];
  var autoTourTried = false;
  function title(ctx) {
    return "Home";
  }
  function nextStepContent(ev, step, settingsHref, entriesHref) {
    if (!step || step.kind === "none") {
      return { h2: ev.stage === "archived" ? "This event has ended" : ev.taken_down ? "This event is taken down" : "Read-only view", sentence: ev.stage === "archived" ? "The public page stays up as a record." : "", confirmBody: "", button: null };
    }
    if (step.kind === "entry_rules") {
      return { h2: step.label, sentence: "Video or website is selected now. Change it if you want a code link too.", button: step.label, navHref: entriesHref };
    }
    if (step.kind === "publish_results") {
      return {
        h2: "Publish results",
        sentenceHTML: `Teams see their results straight away. Your event page shows them the way you set in <a href="${settingsHref}&amp;tab=results">Settings \u2192 Results</a>.`,
        confirmBody: "Teams see their results straight away. Your event page shows them the way you set in Settings \u2192 Results.",
        button: step.label
      };
    }
    switch (optional(step, "stage")) {
      case "open":
        return { h2: "Open sign-up when your page is ready", sentence: "People can join with your link, and judges can use their invite link.", button: step.label };
      case "building":
        return { h2: "Start building when people are in", sentence: "Entries open. Teams can edit their entry and website until their deadline or the start of judging.", button: step.label };

      case "judging":
        return { h2: "Start judging when every entry is in", sentence: "Judges can score, and the judging setup locks.", confirmBody: FORWARD_EFFECT.judging, button: step.label };
      case "results":
        return { h2: "Finish judging when every judge is done", sentence: "Scoring stops and judging locks. Next you publish results.", button: step.label };
      case "archived":
        if (optional(step, "blocked") === "archive_needs_participants") {
          return { h2: "End the event when you're done", sentenceHTML: `Nobody is in this event, so it can't be ended. Delete it in <a href="${settingsHref}">Settings</a> instead.`, confirmBody: "", button: step.label, blocked: true };
        }
        return { h2: "End the event when you're done", sentence: "Scoring and sign-up lock for good. Team sites stay online. After three idle months, teams receive a warning and have 30 days to use the site before it enters the bin for seven days.", button: step.label, isEnd: true };
      default:
        return { h2: step.label || "", sentence: "", button: step.label };
    }
  }
  function judgingPoolLine(e) {
    const n = e.judged || 0;
    const none = e.no_entry || 0;
    const out = e.excluded || 0;
    const teams = (k) => k + (k === 1 ? " team" : " teams");
    let line = n ? teams(n) + " will be judged." : "No team has an entry to judge yet.";
    if (none) line += " " + teams(none) + (none === 1 ? " has no entry, so it won't be." : " have no entry, so they won't be.");
    if (out) line += " " + teams(out) + (out === 1 ? " you excluded stays out." : " you excluded stay out.");
    return line;
  }
  var END_CONFIRM = {
    title: "End this event?",
    body: "This is final. The event moves to Ended, scoring and sign-up lock for good, and team sites stay online. After three idle months, teams receive a warning and have 30 days to use the site before it enters the bin for seven days. Continue?",
    confirmLabel: "End event",
    danger: true
  };
  async function render(ctx) {
    const { main, api: client, ui, event: data, params } = ctx;
    const api = client.api;
    const ev = data.event;
    const org = data.organiser || {};
    const counts = org.counts || {};
    const admin = !!data.admin_view;
    const $ = (id) => main.querySelector("#" + id);
    const setLive = ui.live(main);
    const archived = ev.stage === "archived";
    const settingsHref = href("organiser", ev.slug, "settings");
    const entriesHandInHref = resolve2("o.entry-rules", ev.slug).href;
    const guidance = data.checklist?.next;
    let step = data.checklist ? guidance || { kind: "none" } : data.next_step || { kind: "none" };
    if (optional(step, "blocked_reason")) step.blocked = step.blocked_reason;
    if (!admin && !ev.taken_down && ["results", "archived"].includes(ev.stage) && ev.results_published) {
      try {
        const state = await loadStandings(ctx);
        if (!ctx.alive()) return;
        if (scoresChangedSincePublish(state.results, state.rows, state.preview.ok)) step = { kind: "publish_results", label: "Publish again" };
      } catch (e) {
        if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err");
      }
    }
    if (["o.publish", "o.ties"].includes(step.item_id) && step.target_id !== "o.lock") step = { ...step, kind: "publish_results", label: "Publish results" };
    if (!admin && !ev.taken_down && ev.stage === "results" && !ev.results_published && step.kind !== "publish_results") step = { kind: "publish_results", label: "Publish results" };
    if (step.kind === "link" && step.target_id === "o.lock") step = { ...step, kind: "stage", stage: "results" };
    const content = nextStepContent(ev, step, ui.esc(settingsHref), entriesHandInHref);
    if (step.kind === "link" && step.link) Object.assign(content, { h2: step.label, sentence: "", button: checklistActionLabel(step), navHref: step.link.href });
    const cue = content.button && !content.blocked ? cueHeading(ui, ev, step) : "";
    if (cue) {
      if (step.kind === "link") content.cueNote = cueHeading(ui, ev, data.next_step);
      else {
        content.h2 = cue;
        content.cueNote = "From your schedule. Nothing changes until you press " + content.button + ".";
      }
    }
    let judgesOnly = counts.judges ?? 0;
    let pendingCount = 0;
    let noTrackTeams = [];
    let judgingEntries = null;
    const atStartJudging = step.kind === "stage" && step.stage === "judging";
    try {
      const base = "/v1/hack/events/" + encodeURIComponent(ev.slug);
      const calls = [api("GET", base + "/judging/settings")];
      if (step.kind === "stage" && step.stage === "building") calls.push(api("GET", base + "/applications"));
      if (atStartJudging) calls.push(api("GET", base + "/judging/settings"), api("GET", base + "/teams"), api("GET", base + "/judging/dashboard"));
      const results = await Promise.all(calls);
      const p = results[0];
      if (p.ok) judgesOnly = p.data.judges.length;
      if (step.kind === "stage" && step.stage === "building") {
        const a = results[1];
        if (a && a.ok && Array.isArray(a.data)) pendingCount = a.data.filter((x) => x.status === "pending").length;
      }
      if (atStartJudging) {
        const settingsRes = results[1];
        const teamsRes = results[2];
        const dashRes = results[3];
        if (dashRes && dashRes.ok && dashRes.data && "entries" in dashRes.data) judgingEntries = dashRes.data.entries;
        if (settingsRes && settingsRes.ok && settingsRes.data && settingsRes.data.assignment_mode === "panel" && teamsRes && teamsRes.ok && teamsRes.data && Array.isArray(teamsRes.data.teams)) {
          noTrackTeams = teamsRes.data.teams.filter((t) => !t.track);
        }
      }
    } catch (e) {
    }
    if (!ctx.alive()) return;
    let headsUp = content.headsUp || "";
    if (step.kind === "stage" && step.stage === "building" && pendingCount > 0) {
      headsUp = pendingCount + (pendingCount === 1 ? " person is" : " people are") + " still waiting for approval. You can approve them later too.";
    } else if (step.kind === "stage" && step.stage === "judging" && judgesOnly === 0) {
      headsUp = "No judges have joined yet. Share the judge link first.";
    } else if (atStartJudging && noTrackTeams.length > 0) {
      const n = noTrackTeams.length;
      headsUp = n + " team" + (n === 1 ? "" : "s") + " with no track won't be judged until " + (n === 1 ? "it picks" : "they pick") + " one, or you assign one.";
    }
    const teamsHref = href("organiser", ev.slug, "teams");
    const noTrackNoteHTML = atStartJudging && noTrackTeams.length > 0 ? `<div class="note warn">${noTrackTeams.length} team${noTrackTeams.length === 1 ? "" : "s"} with no track won't be judged until ${noTrackTeams.length === 1 ? "it picks" : "they pick"} one, or you assign one: ${noTrackTeams.map((t) => ui.esc(t.name || "A team")).join(", ")}. <a href="${ui.esc(teamsHref)}">Go to Teams</a></div>` : "";
    const openWalk = params.get("walkthrough") === "1";
    const needsLines = (data.needs_you || []).map((n) => {
      const section = optional(n, "section");
      const team = optional(n, "team");
      const target = href("organiser", ev.slug, section === "home" ? void 0 : section) + (team ? "&team=" + encodeURIComponent(team) : "");
      const label = n.kind === "application_new" ? "Review applications" : n.kind === "team_inbound" ? "Read and reply" : "Open";
      return `<div class="note info">${ui.esc(n.text)} <a href="${ui.esc(target)}">${label}</a></div>`;
    }).join("");
    const hostHTML = ui.esc(ev.url.replace(/^https?:\/\//, "")).split(".").join(".<wbr>");
    main.innerHTML = `
<div class="ph organiser-home-head"><div class="t"><h1>Home</h1></div><button class="btn quiet sm" type="button" id="ov-change-stage" data-tour="change-stage"${archived ? " disabled" : ""}>Change stage</button>${canScoreAsJudge(data) ? `<a class="btn quiet sm" href="${ui.esc(href("judge", ev.slug, "home"))}">Score as a judge</a>` : ""}</div>
<p class="ov-public-url"><a href="${ui.esc(ev.url)}" target="_blank" rel="noopener">${hostHTML}</a></p>
${content.button ? `<section${content.isEnd ? ' id="ov-end-target"' : ""} class="next${content.warn ? " warn" : ""}"><div class="t"><p class="k">Your next step</p><h2>${ui.esc(content.h2)}</h2><p>${content.sentenceHTML || ui.esc(content.sentence)}</p>${content.cueNote ? `<p class="small" id="ov-cue-note">${ui.esc(content.cueNote)}</p>` : ""}</div>${content.navHref ? `<a class="btn primary lg" id="ov-next-move" data-tour="next-move" href="${ui.esc(content.navHref)}">${ui.esc(content.button)}</a>` : `<button data-help="checklist" class="btn primary lg" type="button" id="ov-next-move" data-tour="next-move"${content.blocked ? " disabled" : ""}>${ui.esc(content.button)}</button>`}</section>` : `<section class="next"><div class="t"><p class="k">Your next step</p><h2>${ui.esc(content.h2)}</h2><p>${content.sentenceHTML || ui.esc(content.sentence)}</p></div></section>`}
${noTrackNoteHTML}
${needsLines}
<h2 class="section-title">Snapshot</h2>
<div class="grid4">
  <div class="stat"><b>${counts.participants ?? 0}</b><span>Participants</span></div>
  <div class="stat"><b>${counts.teams ?? 0}</b><span>Teams</span></div>
  <div class="stat"><b>${judgesOnly}</b><span>Judges</span></div>
  <div class="stat"><b>${counts.on_no_team ?? 0}</b><span>Not on a team</span></div>
</div>
${archived ? "" : `
<h2 class="section-title">Share your event</h2>
<div data-tour="share">
<section class="card"><h2>Join link</h2><div class="copy"><input class="input mono" id="ov-join-url" aria-label="Join link" value="${ui.esc(org.join_url || "")}" readonly><button class="btn" type="button" id="ov-join-copy" data-admin-live>Copy</button></div></section>
<section class="card"><h2>Judge link</h2><div class="copy"><input class="input mono" id="ov-judge-url" aria-label="Judge link" value="${ui.esc(org.judge_url || "")}" readonly><button class="btn" type="button" id="ov-judge-copy" data-admin-live>Copy</button></div></section>
</div>`}
${archived || content.isEnd ? "" : `<section class="danger-zone" id="ov-end-target"><h2>Danger zone</h2><div class="setting"><div class="t"><b>End the event</b><span>Ending locks sign-up and scoring for good. Team sites stay online. After three idle months, teams receive a warning and have 30 days to use the site before it enters the bin for seven days.</span></div>${(counts.participants ?? 0) > 0 ? `<button class="btn danger" type="button" id="ov-end">End event</button>` : `<div class="note">Nobody joined, so there is nothing to end. You can delete the event in <a href="${ui.esc(settingsHref)}">Settings</a>.</div>`}</div></section>`}`;
    if (data.checklist) {
      const card = renderChecklist({ ui, checklist: data.checklist, title: "This stage" });
      main.querySelector(".next").after(card);
      bindChecklist(card, { api: client, slug: ev.slug, refresh: ctx.refresh, alive: ctx.alive, ui });
    }
    adminLock(main, admin);
    async function callStage(target) {
      return api("POST", "/v1/hack/events/" + encodeURIComponent(ev.slug) + "/stage", { stage: target });
    }
    const emailableCount = optional(counts, "emailable_participants") ?? 0;
    async function offerAnnouncement(move, back) {
      await offerStageAnnouncement(ctx, {
        move,
        back,
        emailableCount,
        setLive
      });
    }
    if (!archived) {
      async function copyInput(input, btn) {
        try {
          await navigator.clipboard.writeText(input.value);
          btn.textContent = "Copied";
          setTimeout(() => btn.textContent = "Copy", 2e3);
        } catch (e) {
          setLive("Could not copy. Select the text and copy it.", "err");
        }
      }
      $("ov-join-copy").addEventListener("click", () => copyInput($("ov-join-url"), $("ov-join-copy")));
      $("ov-judge-copy").addEventListener("click", () => copyInput($("ov-judge-url"), $("ov-judge-copy")));
      async function runEnd(btn) {
        const ok = await ui.confirm(END_CONFIRM);
        if (!ok) return;
        btn.disabled = true;
        try {
          await offerAnnouncement("archived", false);
          const r = await callStage("archived");
          if (!r.ok) {
            setLive(ui.errText(r), "err");
            btn.disabled = false;
            return;
          }
          await ctx.refresh();
        } catch (e) {
          setLive("Cannot reach the server.", "err");
          btn.disabled = false;
        }
      }
      const endBtn = $("ov-end");
      if (endBtn) endBtn.addEventListener("click", () => runEnd(endBtn));
    }
    const nextMoveBtn = $("ov-next-move");
    if (nextMoveBtn && !content.blocked && !content.navHref) {
      nextMoveBtn.addEventListener("click", async () => {
        if (step.kind === "publish_results") {
          await publishResults(ctx, { setLive, button: nextMoveBtn, confirmText: content.confirmBody });
          return;
        }
        if (content.isEnd) {
          await runEndFromNext();
          return;
        }
        const bodyNodes = [ui.el("p", { text: content.confirmBody || content.sentence || "" })];
        if (atStartJudging && judgingEntries) bodyNodes.push(ui.el("p", { text: judgingPoolLine(judgingEntries) }));
        if (headsUp) bodyNodes.push(ui.el("p", { class: "note warn", text: headsUp }));
        let short = false;
        if (atStartJudging) {
          try {
            const summary = await judgingSetupSummary(ctx);
            short = summary.short;
            bodyNodes.push(summary);
          } catch (e) {
            setLive(e.message, "err");
            return;
          }
        }
        const ok = await ui.confirm({ title: content.button + "?", body: bodyNodes, confirmLabel: short ? "Start anyway" : content.button });
        if (!ok) return;
        nextMoveBtn.disabled = true;
        try {
          const move = step.stage;
          const r = await callStage(step.stage);
          if (!r.ok) {
            setLive(ui.errText(r), "err");
            nextMoveBtn.disabled = false;
            await ctx.refresh();
            return;
          }
          await offerAnnouncement(move, false);
          await ctx.refresh();
        } catch (e) {
          setLive("Cannot reach the server.", "err");
          nextMoveBtn.disabled = false;
        }
      });
      async function runEndFromNext() {
        const ok = await ui.confirm(END_CONFIRM);
        if (!ok) return;
        nextMoveBtn.disabled = true;
        try {
          await offerAnnouncement("archived", false);
          const r = await callStage("archived");
          if (!r.ok) {
            setLive(ui.errText(r), "err");
            nextMoveBtn.disabled = false;
            await ctx.refresh();
            return;
          }
          await ctx.refresh();
        } catch (e) {
          setLive("Cannot reach the server.", "err");
          nextMoveBtn.disabled = false;
        }
      }
    }
    $("ov-change-stage").addEventListener("click", async () => {
      const target = await stagePicker(ev.stage, ev.stages_offered || STAGE_ORDER2, { ctx });
      if (!target) return;
      const btn = $("ov-change-stage");
      btn.disabled = true;
      try {
        const r = await callStage(target);
        if (!r.ok) {
          setLive(ui.errText(r), "err");
          btn.disabled = false;
          return;
        }
        const back = STAGE_ORDER2.indexOf(target) < STAGE_ORDER2.indexOf(ev.stage);
        await offerAnnouncement(target, back);
        await ctx.refresh();
      } catch (e) {
        setLive("Cannot reach the server.", "err");
        btn.disabled = false;
      }
    });
    await mountAssistant(ctx, { api, ev, checklist: data.checklist, screenId: ctx.screenId, tab: params.get("tab") || "" });
    if (!ctx.alive()) return;
    if (openWalk) startTour("organiser", ctx, { force: true });
    else if (!autoTourTried) {
      autoTourTried = true;
      startTour("organiser", ctx);
    }
  }

  // products/hack/mcp/apps/legacy/screens/organiser-people.js
  var organiser_people_exports = {};
  __export(organiser_people_exports, {
    render: () => render2,
    title: () => title2
  });
  function title2(ctx) {
    return "People";
  }
  function personCategory(p) {
    if (p.role === "organiser") return "Organiser";
    if (p.role === "judge") return "Judge";
    return "Participant";
  }
  async function render2(ctx) {
    const { main, api: client, ui, event: data } = ctx;
    const api = client.api;
    const ev = data.event;
    const admin = !!data.admin_view;
    const path = "/v1/hack/events/" + encodeURIComponent(ev.slug);
    const setLive = ui.live(main);
    let applications = [], people = [];
    try {
      const [a, p] = await Promise.all([api("GET", path + "/applications"), api("GET", path + "/people")]);
      if (a.ok) applications = a.data || [];
      if (p.ok) people = p.data || [];
    } catch (e) {
      if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err");
    }
    if (!ctx.alive()) return;
    let roleFilter = ctx.params.get("role") === "judge" || location.hash === "#judges" ? "Judges" : "Everyone";
    let appSort = "oldest";
    function applicationCard(a) {
      const esc2 = ui.esc;
      return `<section class="card" data-app="${esc2(a.user_id)}"><h2>${esc2(a.display_name)}</h2>
<p class="sub">${esc2(a.email || "")}</p>
<p class="small muted">Applied ${esc2(ui.dateTime(a.joined_at, ev))}</p>
${(a.answers || []).map((q) => `<p><b>${esc2(q.prompt)}</b><br>${q.answer ? esc2(q.answer) : '<span class="muted">No answer</span>'}</p>`).join("")}
<div class="row-flex"><button class="btn" type="button" data-app-approve>Approve</button><button class="btn danger" type="button" data-app-reject title="${esc2(a.display_name)} can't join a team or take part in this event, and you can't change this decision later. They can still leave and apply again while your event takes applications, and you'd decide again.">Reject</button></div></section>`;
    }
    function personRow(p) {
      const bits = [personCategory(p)];
      const notApproved = p.approval_status === "pending" || p.approval_status === "rejected";
      if (p.approval_status === "rejected") bits.push("Not approved");
      if (p.team && (p.team.name || p.team.slug)) bits.push(p.team.name || p.team.slug);
      const when = ui.dateOnly(p.joined_at, ev);
      if (when) bits.push((notApproved ? "Applied " : "Joined ") + when);
      let actions = "";
      if (p.primary_organiser) actions = '<span class="meta">Event creator</span>';
      else if (p.role === "organiser") actions = `<a href="${ui.esc(resolve2("o.organisers", ev.slug).href)}">Organisers</a>`;
      else {
        actions = `<details><summary class="small muted">Actions</summary><button class="btn danger sm" type="button" data-remove-person="${ui.esc(p.user_id)}" data-name="${ui.esc(p.display_name)}" data-role="${ui.esc(p.role)}">Remove from event</button></details>`;
      }
      return `<div class="r"><div class="main"><b>${ui.esc(p.display_name || "Someone")}</b><span>${ui.esc(bits.filter(Boolean).join(" \xB7 "))}</span></div>${actions}</div>`;
    }
    function paint() {
      const $ = (id) => main.querySelector("#" + id);
      const esc2 = ui.esc;
      const pending = applications.filter((a) => a.status === "pending");
      const visiblePeople = people.filter((p) => roleFilter === "Everyone" || roleFilter === "Organisers" && p.role === "organiser" || roleFilter === "Participants" && p.role === "participant" || roleFilter === "Judges" && p.role === "judge");
      const showApplications = pending.length > 0 || ev.stage === "draft";
      let visiblePending = pending.slice();
      if (appSort === "newest") visiblePending = visiblePending.slice().reverse();
      const filtersActive = appSort !== "oldest";
      const filterRow = pending.length ? `<div class="field-row" id="app-filters">
<div class="field"><label>Sort<select class="select" id="app-filter-sort"><option value="oldest"${appSort === "oldest" ? " selected" : ""}>Oldest first</option><option value="newest"${appSort === "newest" ? " selected" : ""}>Newest first</option></select></label></div>
</div>` : "";
      main.innerHTML = `
<div class="ph"><div class="t"><h1>People</h1><p>${pending.length ? pending.length + " application" + (pending.length === 1 ? "" : "s") + " waiting on you" : "Nobody is waiting for approval"}</p></div></div>
${showApplications ? `<h2 class="section-title">Applications</h2>${pending.length ? `${filterRow}${visiblePending.length ? `<div id="app-list">${visiblePending.map(applicationCard).join("")}</div>` : `<div class="note">Nobody waiting matches these filters.${filtersActive ? ' <button class="btn sm" type="button" id="app-filter-clear">Clear filters</button>' : ""}</div>`}` : `<div class="note">Sign-up isn't open yet. Move the event to ${ui.esc(ui.stageLabel("open"))} to start taking applications.</div>`}` : ""}

<section class="card"><h2>Everyone</h2>
<div class="field inline" id="judges"><label for="role-filter">Show</label><select class="select" id="role-filter" data-admin-live><option${roleFilter === "Everyone" ? " selected" : ""}>Everyone</option><option${roleFilter === "Organisers" ? " selected" : ""}>Organisers</option><option${roleFilter === "Participants" ? " selected" : ""}>Participants</option><option${roleFilter === "Judges" ? " selected" : ""}>Judges</option></select></div>
<div class="list" id="people-list">${visiblePeople.length ? visiblePeople.map(personRow).join("") : '<div class="empty">Nobody matches that filter.</div>'}</div>
</section>

<p><a href="${ui.esc(resolve2("o.signup", ev.slug).href)}">Sign-up settings</a> \xB7 <a href="${ui.esc(resolve2("o.organisers", ev.slug).href)}">Organisers</a></p>`;
      adminLock(main, admin, ev, "This event has ended, so you can't approve or remove anyone.");
      $("role-filter").addEventListener("change", () => {
        roleFilter = $("role-filter").value;
        paint();
      });
      const sortSel = $("app-filter-sort");
      if (sortSel) sortSel.addEventListener("change", () => {
        appSort = sortSel.value;
        paint();
      });
      const clearBtn = $("app-filter-clear");
      if (clearBtn) clearBtn.addEventListener("click", () => {
        appSort = "oldest";
        paint();
      });
      main.querySelectorAll("[data-app-approve]").forEach((btn) => btn.addEventListener("click", () => decide(btn, "approved")));
      main.querySelectorAll("[data-app-reject]").forEach((btn) => btn.addEventListener("click", () => decide(btn, "rejected")));
      async function decide(btn, decision) {
        const card = btn.closest("[data-app]");
        const id = card.getAttribute("data-app");
        if (decision === "rejected") {
          const ok = await ui.confirm({ title: "Reject this application?", body: btn.getAttribute("title"), confirmLabel: "Reject", danger: true });
          if (!ok) return;
        }
        btn.disabled = true;
        try {
          const r = await api("POST", path + "/applications/" + encodeURIComponent(id) + "/decision", { decision });
          if (!r.ok) {
            setLive(ui.errText(r), "err", btn);
            btn.disabled = false;
            return;
          }
          const [a2, p2] = await Promise.all([api("GET", path + "/applications"), api("GET", path + "/people")]);
          if (a2.ok) applications = a2.data || [];
          if (p2.ok) people = p2.data || [];
          setLive("Application " + decision + ".", "ok");
          paint();
          ctx.refreshBadges?.();
        } catch (e) {
          setLive("Cannot reach the server.", "err", btn);
          btn.disabled = false;
        }
      }
      main.querySelectorAll("[data-remove-person]").forEach((btn) => btn.addEventListener("click", async () => {
        const id = btn.getAttribute("data-remove-person");
        const name = btn.getAttribute("data-name") || "this person";
        const role = btn.getAttribute("data-role");
        const body = role === "judge" ? name + " is removed from the event. They can rejoin with the current join link unless you regenerate it." : name + " and their team membership are removed. They can rejoin with the current join link unless you regenerate it, or apply again while applications are on \u2014 you\u2019d decide on that application.";
        const ok = await ui.confirm({ title: "Remove " + name + " from this event?", body, confirmLabel: "Remove", danger: true });
        if (!ok) return;
        btn.disabled = true;
        try {
          const r = await api("DELETE", path + "/people/" + encodeURIComponent(id));
          if (!r.ok) {
            setLive(ui.errText(r), "err", btn);
            btn.disabled = false;
            return;
          }
          const p2 = await api("GET", path + "/people");
          if (p2.ok) people = p2.data || [];
          setLive("Removed", "ok");
          paint();
        } catch (e) {
          setLive("Cannot reach the server.", "err", btn);
          btn.disabled = false;
        }
      }));
    }
    paint();
  }

  // products/hack/mcp/apps/legacy/screens/organiser-judging.js
  var organiser_judging_exports = {};
  __export(organiser_judging_exports, {
    render: () => render3,
    title: () => title3
  });
  function title3() {
    return "Judging";
  }
  async function render3(ctx) {
    const { main, ui } = ctx;
    const client = ctx.api;
    const api = client.api;
    const ev = ctx.event.event;
    const slug = ev.slug;
    const base = "/v1/hack/events/" + encodeURIComponent(slug);
    const $ = (id) => main.querySelector("#" + id);
    const setLive = ui.live(main);
    const locked = !!ev.judging_locked_at;
    const adminLockReason = ui.writeLockReason(ev, ctx.event.admin_view);
    const archived = ev.stage === "archived";
    const tieClosed = () => locked || !!adminLockReason || ["judging", "results", "archived"].includes(ev.stage);
    const beforeClosed = () => !["judging", "results", "archived"].includes(ev.stage);
    let rubric = [];
    let settings = { assignment_mode: "open", judges_per_team: 2, score_mode: "raw", tie_criterion_id: "", public_scores: false, public_ranks: false };
    let conflicts = [];
    let people = [];
    let teams = [];
    let assignmentsCount = 0;
    let formerJudges = [];
    let draftMode = settings.assignment_mode;
    let draftPerTeam = settings.judges_per_team;
    const restBlock = `
<section class="card" id="jg-progress-card"><h2>Progress</h2><p class="note">Loading\u2026</p></section>
<section class="card" id="jg-conflicts-card"><h2>Judges who know a team</h2><p class="note">Loading\u2026</p></section>
`;
    const canJudge = canScoreAsJudge(ctx.event);
    main.innerHTML = `
<div class="ph"><div class="t"><h1>Judging</h1><p>Rubric, assignments and scoring progress.</p></div>
${canJudge ? `<a class="btn" href="${ui.esc("/e/" + encodeURIComponent(slug) + "/judge?s=home")}">Score as a judge</a>` : ""}</div>
${adminLockReason ? `<div class="note warn">${ui.esc(adminLockReason)}</div>` : ""}
<p><a href="${ui.esc(href("organiser", slug, "settings") + "&tab=judging")}">Judging settings</a></p>
<section class="card"><h2>Assignments</h2><div class="form-actions"><a class="btn" href="${ui.esc(href("organiser", slug, "assignments"))}">Open the assignment grid</a></div></section>
${restBlock}
${locked && !ev.results_published ? `<p>Publish from <a href="${ui.esc(href("organiser", slug, "home"))}">Home</a> when ready.</p>` : ""}`;
    function paintConflicts() {
      const card = $("jg-conflicts-card");
      card.textContent = "";
      card.appendChild(ui.el("h2", { text: "Judges who know a team" }));
      const judges = (settings.judges || []).map((j) => ({ ...j, display_name: j.name }));
      if (!conflicts.length) card.appendChild(ui.el("p", { class: "muted", text: "None yet." }));
      conflicts.forEach((c) => {
        const setting = ui.el("div", { class: "setting" });
        const t = ui.el("div", { class: "t" });
        t.appendChild(ui.el("b", { text: c.judge_name || "A judge" }));
        t.appendChild(ui.el("span", { text: "Knows someone on " + (c.team_name || "a team") }));
        setting.appendChild(t);
        const rm = ui.el("button", { class: "btn danger sm", type: "button", text: "Remove" });
        rm.disabled = locked || !!adminLockReason;
        rm.addEventListener("click", () => removeConflict(c, rm));
        setting.appendChild(rm);
        card.appendChild(setting);
      });
      if (archived) return;
      if (judges.length && teams.length) {
        const form = ui.el("form");
        const row = ui.el("div", { class: "control-row" });
        const judgeSelect = ui.el("select", { "data-help": "conflicts", class: "select", "aria-label": "Judge" });
        judges.forEach((p) => judgeSelect.appendChild(ui.el("option", { value: p.user_id, text: p.display_name || p.email || "Someone" })));
        const teamSelect = ui.el("select", { "data-help": "conflicts", class: "select", "aria-label": "Team" });
        teams.forEach((t) => teamSelect.appendChild(ui.el("option", { value: t.id, text: t.name || t.slug })));
        const add = ui.el("button", { class: "btn", type: "submit", text: "Add" });
        judgeSelect.disabled = teamSelect.disabled = add.disabled = locked || !!adminLockReason;
        row.append(judgeSelect, teamSelect, add);
        form.appendChild(row);
        onSubmit(form, add, (e) => {
          e.preventDefault();
          addConflict(judgeSelect.value, teamSelect.value, add);
        });
        card.appendChild(form);
        ui.trackForm(ctx, form);
      } else {
        card.appendChild(ui.el("button", { class: "btn", type: "button", text: "Add", disabled: "" }));
      }
    }
    async function addConflict(judgeId, teamId, btn) {
      if (!judgeId || !teamId) {
        setLive("Choose a judge and a team.", "err", btn);
        return;
      }
      btn.disabled = true;
      let r;
      try {
        r = await api("POST", base + "/conflicts", { team_id: teamId, judge_user_id: judgeId });
      } catch (e) {
        if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err", btn);
        btn.disabled = false;
        return;
      }
      btn.disabled = false;
      if (!r.ok) {
        setLive(ui.errText(r), "err", btn);
        return;
      }
      await reloadConflicts();
      setLive("Conflict added", "ok");
    }
    async function removeConflict(c, btn) {
      const ok = await ui.confirm({ title: "Remove this conflict?", body: (c.judge_name || "This judge") + " can be assigned to " + (c.team_name || "this team") + " again.", confirmLabel: "Remove", danger: true });
      if (!ok) return;
      btn.disabled = true;
      let r;
      try {
        r = await api("DELETE", base + "/conflicts/" + encodeURIComponent(c.team_id) + "?judge_user_id=" + encodeURIComponent(c.judge_id));
      } catch (e) {
        if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err", btn);
        btn.disabled = false;
        return;
      }
      if (!r.ok && r.status !== 204) {
        setLive(ui.errText(r), "err", btn);
        btn.disabled = false;
        return;
      }
      await reloadConflicts();
    }
    async function reloadConflicts() {
      const r = await api("GET", base + "/conflicts");
      if (r.ok) conflicts = r.data && r.data.conflicts || [];
      paintConflicts();
      await reloadDashboard();
    }
    function paintProgress(teamsRows, judgeRows) {
      const card = $("jg-progress-card");
      card.textContent = "";
      const head = ui.el("div", { class: "row-flex" });
      head.appendChild(ui.el("h2", { text: "Progress" }));
      if (!archived) {
        const refresh = ui.el("button", { class: "btn quiet sm", type: "button", text: "Refresh" });
        refresh.addEventListener("click", reloadDashboard);
        head.appendChild(refresh);
      }
      card.appendChild(head);
      if (settings.assignment_mode === "automatic" && assignmentsCount === 0) {
        card.appendChild(ui.el("div", { class: "note info", text: "Assignments not generated yet" }));
      }
      if (settings.assignment_mode === "panel") {
        const noTrack = teams.filter((t) => !t.track);
        if (noTrack.length) {
          const note = ui.el("div", { class: "note warn" });
          const n = noTrack.length;
          note.appendChild(document.createTextNode(
            n + " team" + (n === 1 ? "" : "s") + " with no track won't be judged until " + (n === 1 ? "it picks" : "they pick") + " a track, or you assign one: " + noTrack.map((t) => t.name || "A team").join(", ") + ". "
          ));
          note.appendChild(ui.el("a", { class: "btn sm", href: href("organiser", slug, "teams"), text: "Go to Teams" }));
          card.appendChild(note);
        }
      }
      card.appendChild(ui.el("p", { class: "section-title", text: "Teams" }));
      const tlist = ui.el("div", { class: "list" });
      if (!teamsRows.length) tlist.appendChild(ui.el("div", { class: "empty", text: "No teams yet." }));
      teamsRows.forEach((t) => {
        const row = ui.el("div", { class: "r" });
        const mainEl = ui.el("div", { class: "main" });
        mainEl.appendChild(ui.el("b", { text: t.team_name || "A team" }));
        row.appendChild(mainEl);
        const text = t.judges_scored === 0 ? "No scores yet" : t.judges_scored + " judge" + (t.judges_scored === 1 ? "" : "s") + " scored";
        const target = settings.assignment_mode !== "open" ? settings.judges_per_team : 0;
        const short = target > 0 && t.judges_eligible < target;
        row.appendChild(ui.el("span", { class: "meta", text }));
        if (short) row.appendChild(ui.el("span", { class: "pill warn", text: "Needs " + target + " judges, " + t.judges_eligible + " can score it" }));
        tlist.appendChild(row);
      });
      card.appendChild(tlist);
      card.appendChild(ui.el("p", { class: "section-title", text: "Judges" }));
      const jlist = ui.el("div", { class: "list" });
      const visibleJudges = judgeRows;
      if (!visibleJudges.length && !formerJudges.length) jlist.appendChild(ui.el("div", { class: "empty", text: "No judges yet." }));
      visibleJudges.forEach((j) => {
        const row = ui.el("div", { class: "r" });
        const mainEl = ui.el("div", { class: "main" });
        mainEl.appendChild(ui.el("b", { text: j.judge_name || "A judge" }));
        const pct = j.assigned_count ? Math.round(100 * j.done_count / j.assigned_count) : 0;
        const bar = ui.el("div", { class: "bar" });
        bar.appendChild(ui.el("i", { style: "width:" + pct + "%" }));
        mainEl.appendChild(bar);
        row.appendChild(mainEl);
        row.appendChild(ui.el("span", { class: "meta", text: j.done_count + " of " + j.assigned_count + " done" }));
        jlist.appendChild(row);
      });
      if (formerJudges.length) jlist.appendChild(ui.el("h3", { id: "jg-former", text: "Former judges" }));
      formerJudges.forEach((f) => {
        const row = ui.el("div", { class: "r" });
        const mainEl = ui.el("div", { class: "main" });
        mainEl.appendChild(ui.el("b", { text: f.display_name || "A judge" }));
        mainEl.appendChild(ui.el("span", { class: "pill", text: "Left the event" }));
        row.appendChild(mainEl);
        const formerMeta = f.assigned_count >= f.counted_teams && f.assigned_count > 0 ? `Scored ${f.counted_teams} of ${f.assigned_count}, still counted` : `${f.counted_teams} team${f.counted_teams === 1 ? "" : "s"} scored, still counted`;
        const end = ui.el("span", { class: "r-end" });
        row.appendChild(end);
        end.appendChild(ui.el("span", { class: "meta", text: formerMeta }));
        const del = ui.el("button", { class: "btn quiet sm", type: "button", text: "Delete scores" });
        if (locked || adminLockReason) {
          del.disabled = true;
          if (locked && !adminLockReason) del.title = "Move the event back to Judging to change scores.";
        }
        del.addEventListener("click", () => deleteFormerJudge(f, del));
        end.appendChild(del);
        jlist.appendChild(row);
      });
      card.appendChild(jlist);
      if (conflicts.length) {
        card.appendChild(ui.el("p", { class: "note", text: "A judge's conflict excludes their earlier score for that team from coverage and from the team's total and rank, even if it was scored before the conflict was declared." }));
      }
    }
    async function reloadDashboard() {
      let r;
      try {
        r = await api("GET", base + "/judging/dashboard");
      } catch (e) {
        if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err");
        return;
      }
      if (!r.ok) {
        setLive(ui.errText(r), "err");
        return;
      }
      formerJudges = r.data && r.data.former_judges || [];
      paintProgress(r.data && r.data.teams || [], r.data && r.data.judges || []);
    }
    async function deleteFormerJudge(f, btn) {
      const name = f.display_name || "This judge";
      const ok = await ui.confirmTyped({
        title: `Delete ${ui.possessive(name)} scores?`,
        body: `${name} left the event. Their scores and comments for ${f.counted_teams} team${f.counted_teams === 1 ? "" : "s"} will be deleted and stop counting toward totals and ranks. Published results only change when you publish again.`,
        matchText: slug,
        fieldLabel: `Type ${slug} to confirm`,
        confirmLabel: "Delete scores",
        danger: true
      });
      if (!ok) return;
      btn.disabled = true;
      let r;
      try {
        r = await api("DELETE", base + "/judging/former-judges/" + encodeURIComponent(f.user_id), { confirm: slug });
      } catch (e) {
        if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err", btn);
        btn.disabled = false;
        return;
      }
      if (!r.ok && r.status !== 204) {
        setLive(ui.errText(r), "err", btn);
        btn.disabled = false;
        return;
      }
      setLive("Scores deleted", "ok");
      await reloadDashboard();
    }
    let rubricR, settingsR, conflictsR, peopleR, teamsR, assignR;
    try {
      ;
      [rubricR, settingsR, conflictsR, peopleR, teamsR, assignR] = await Promise.all([
        api("GET", base + "/rubric"),
        api("GET", base + "/judging/settings"),
        api("GET", base + "/conflicts"),
        api("GET", base + "/people"),
        api("GET", base + "/teams"),
        api("GET", base + "/assignments")
      ]);
    } catch (e) {
      if (!client.isSignedOut(e)) setLive("Cannot reach the server.", "err");
      return;
    }
    if (!ctx.alive()) return;
    if (rubricR.ok) rubric = rubricR.data && rubricR.data.criteria || [];
    if (settingsR.ok) settings = settingsR.data || settings;
    if (conflictsR.ok) conflicts = conflictsR.data && conflictsR.data.conflicts || [];
    if (peopleR.ok) people = peopleR.data || [];
    if (teamsR.ok) teams = teamsR.data && teamsR.data.teams || [];
    if (assignR.ok) assignmentsCount = (assignR.data && assignR.data.assignments || []).length;
    draftMode = settings.assignment_mode;
    draftPerTeam = settings.judges_per_team;
    paintConflicts();
    await reloadDashboard();
  }

  // products/hack/mcp/apps/entry/organiser.js
  window.__HACKO = { ui: ui_exports, resolve: resolve2, screens: { overview: organiser_overview_exports, people: organiser_people_exports, judging: organiser_judging_exports } };
})();
