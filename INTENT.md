# INTENT

## What this is, and why it exists

Simple Host is where what a person makes, in any AI app or by hand, goes online and stays:
hosting, its own domain, saved data and control over who can see it. It is one Go binary that
hosts static websites and gives every site a small backend with owner-defined KV, SQLite and
file resources. It exists because the sliver of dynamic behaviour most ordinary
websites need (save an RSVP, count a vote, keep a guestbook) is absurdly expensive to stand up
separately. The building happens wherever the person already works; their AI publishes the
result to Simple Host through the connector and the bundled Website Deploy skill. Humans mostly
never touch the API directly.

## Who uses it, and in what situation

- A person who made something, in their AI app or by hand, and tells their agent to put it
  online. The agent connects to Simple Host and publishes there; Simple Host hosts it, gives it
  an address, and keeps it up.
- The agent itself, reading `llms.txt`, the OpenAPI spec and the skills to wire up saves.
- Visitors of the hosted sites: reading pages, and signing in (Google or an emailed code) on the
  site's own address when a page saves something on their behalf.
- The owner (vineetu) as operator and admin of the live instance at simple-host.app.

## What success looks like

- An agent with the skill installed can ship a working site, including a form that saves, on
  the first try, without the owner intervening.
- Every site lives at its own address, `https://<site>.<handle>.simple-host.app/` (accounts made
  from 2026-11-22: `https://<site>--<handle>.simple-host.site/`) or on a domain of its own, its
  own browser origin. There a visitor signs in with Google or an emailed
  code and saves are per-person. Agents save with an API key anywhere.
- The whole thing keeps running on a 1 CPU / 1 GB box: one binary, one Postgres, one folder.
  Replaced 2026-11-12: the 1 GB promise now applies to the small self-hosted Compose install, database included; page serving gets a measured target from a load test (re-architecture decision 18).

## The hackathon product, and the page that sells it

simple-hack.app is a hosted hackathon platform (owner decision 2026-09-30, reversing the
organiser-prompt page of 2026-09-11): anyone who signs in creates an event there and runs it
end to end. It is a second copy of the same binary on the same box (`EVENTS=hosted`,
`simple-hack.service`), with its own accounts and database. The event's public page is
`<event>.simple-hack.app`; each team's site will be `<team>.<event>.simple-hack.app`.
Organisers share one join link and one judge link; participants sign in, accept the code of
conduct and form teams. Design: `docs/designs/simple-hack-platform.md`.

**2026-10-03 owner decision — withdraw unreviewed Simple Hack skill downloads.** The
current Hack toolkit and first-party skill distribution use a reviewed,
connector-only five-skill snapshot. Agents do not solicit or process sign-in
codes, API keys, passwords or passcodes in chat. Older toolkit ZIPs are removed
from the public site and prior first-party immutable ChatGPT ZIP routes return
410; historic bytes remain in Git history. The marketplace release is not
recommended until separately updated. The platform's own sign-in and REST APIs
remain available to people and locally configured clients.

Self-hosting stays in the platform and installer, but the run-hackathon skill covers only
events on simple-hack.app (owner decision 2026-10-03). On simple-hack.app the self-host
page link remains a quieter second option; it is outside the skill.

Simple Hack means **Hackathons, now for everyone.** Its job is running the hackathon end to
end: sign-up, teams, judging and results. It exists to make the logistics of a hackathon easy.
Where the organiser does that work, on the website or from an AI app, is their choice; every step
works fully in both (owner decision 2026-10-27). Participants describe their idea and their AI builds
it; hosting the team's site is a feature included in running the event, not the pitch itself.
The best idea wins, not the best coder.

Its audience includes college students who know tech; product managers and leaders who
want their people to compete with ideas; and anyone who isn't a programmer. The organiser
picks the platform. The participant's moment — describing an idea and seeing their AI build
a live team site — is why they pick it. Event pages, teams, judging and results keep the
hackathon in one place, on phones and in the AI apps people already use.

**2026-10-04 owner decision — the approved story is the landing page.** The hand-drawn
film plays on the first visit; returning visitors see the actions and can replay it.
Keep its artwork, with the copy and scene changes approved in the 2026-10-04 everyone
decision below. Since 2026-10-13 the canonical landing shows the rendered 33-second pitch in a
click-to-play video box above the home actions. Self-hosted installs keep the drawn
film and return-visit actions. Both landings stay light through CSS alone. Use one warm-paper, red/teal
ink and crayon theme across hosted Simple Hack, with local Caveat/Kalam fonts, readable
body text, OS light/dark plus the shared override (fonts and dark mode superseded 2026-11-26:
see Decisions). Each event has a stable slug colour or
an organiser-selected crayon. Simple Host's presentation and behavior stay unchanged.

**2026-10-04 owner decision — Get started teaches setup, not skill reading.**
`/get-started` follows Simple Host's install content flow for organisers, participants
and judges, while retaining Simple Hack's ink theme. Lead with adding the connector
to the AI people already use, then role prompts and plain product answers. Skill
files and ZIPs stay in collapsed Other ways to install. The owner’s 2026-10-04 follow-up
puts each AI setup and FAQ answer in a collapsed native accordion so people only open
what they use; AI rows are exclusive and support deep links. Simple Host's install page
does not change.

**The simple-hack.app page's one job is to get an organiser to click "Create event".** It is
written for the organiser. It is also the link shared on LinkedIn, so the top has to make a
stranger understand the thing in one breath before it asks anything. Self-hosting is a quieter
second link.

What follows from that, and is not negotiable without changing the line above:

- No sentence about limits, capacity, disk, retention or file sizes. An organiser asks "will
  this hold my event"; the answer is yes. Anything past yes is the implementation talking.
- No section listing what the product does not do. Stated absences read as "not ready".
- Only what works today is on the page. A feature that is not live is not described.
- Nothing condescending about the reader's skills. Not "for people who have never deployed".
- No internal telemetry as copy.
- Everything is free, and the page says so in one line.

## Non-goals

- Per-page locks. A whole site can be locked with one passcode (decision 2026-09-29 "Site
  passcode") or opened only to named viewers who sign in (decision 2026-10-10 "Named viewers");
  there is no lock on a single page.
- A general-purpose backend was a non-goal for the original saved-data API. The
  2026-10-02 storage-primitives decision below supersedes the no-schema/no-query
  part for new per-site SQLite databases; arbitrary server-side code remains a
  non-goal.
- Building sites inside Simple Host. People build through their own AI apps and agents.
- Starter templates and drop-in widgets. Removed 2026-09-05; agents build pages themselves.
- Isolation beyond the browser origin. Each site is its own origin (decision 2026-09-26), so a
  person's sites are kept apart by the browser and a sign-in covers one site; nothing isolates
  pages inside one site from each other.

## Constraints

- Runs from `/usr/local/bin/simple-host` as `simple-host.service`; env in `/etc/simple-host.env`.
  Editing the repo changes nothing until rebuilt and restarted.
- Fetch and fast-forward before starting work, push when finishing. Two sessions have overwritten
  each other in production before.
- `check-docs-sync.sh` must pass: routes, OpenAPI, llms.txt and the skills drift independently.
- Hosted pages never hold an API key. Anything a page does must work with a site-scoped cookie.

## Decisions already made

- **2026-12-26 (owner).** Lead with the purpose and Create event so organisers can start without scrolling. Keep the film beside them on desktop and as a compact illustrated play button on phones.

- **2026-12-04 (owner). A product that supplies site addresses fixes them.** Its sites cannot take a custom domain or short name. The platform applies this through the product’s site address hook. Simple Host keeps its existing address settings.

- **2026-11-26. Simple Hack's front-end is rebuilt on the shared kit (`web/kit`, `web/hack`) and the old static app is gone.** Light only. System fonts, with the script face only in the wordmark. No bold below 700 px wide. Hack keeps its own palette and accent. This supersedes the 2026-10-04 lines allowing handwriting fonts and dark mode for Hack (the owner's later font and colour rules win). Deploy Hack only with `refactor-board/hack-deploy.sh`. Reason: the owner asked to standardise and clean up Hack's front-end on the same stack and rules as Simple Host.
- **2026-11-22 (owner). New accounts get one-level addresses on simple-host.site; existing accounts keep theirs (FLAT-1, SIM-477).** Lifts the 2026-10-09 pause for new accounts. A person without a certificate of their own gets `<site>--<handle>.simple-host.site` for every site and `<handle>.simple-host.site` for their page, all on the one `*.simple-host.site` wildcard: no per-person certificate is requested, and a new site works at once (no "waiting for your address"). A person who already has their `*.<handle>.simple-host.app` certificate keeps `<site>.<handle>.simple-host.app` for every site, old and future: no second address, no redirects, no visitor sign-outs. The address is always the url a tool returns; skills and docs say both shapes exist. From now on no new handle, team name, site name or free name may hold `--`, and site name + 2 + handle must fit 63 characters. Free names stay on simple-host.app. Simple Hack team sites are unchanged. Reasons: per-person certificates do not scale (one certificate and its issuance queue per account); the October plan asked for a certificate per person on both domains; existing owners keep what they have. Setting: `SITE_BASE_MOVE=flat` (default `off`, so self-hosted and company installs do not change). Runbook: `docs/operations/site-base-flat.md`.
- **2026-11-21 (owner, "yes, cut"). Simple Hack lists a core set; find_tools and run_tool reach the rest (FT-1).** Every app but ChatGPT, OpenAI and Codex lists 34 core tools chosen from the eval scenarios and the skills' flows, plus find_tools and run_tool; ChatGPT keeps the flat list its directory needs. run_tool applies the same checks as a direct call, and find_tools offers nothing the full list would withhold. Supersedes "Simple Hack keeps its full listing until it has an eval suite" (2026-10-23): the suite exists and the small model still passes every scenario. Reason: about 47,000 tokens of tool descriptions at the start of every conversation.
- **2026-11-20 (owner). Catch-up after the 2026-11-19 removals and additions.** Removed: storage presets and the older saved data (state, collections, `migrate-rules`), the static page server, PhotoDNA, the brain connector, the WordPress importer, the Coolify, Railway, Render and Fly.io installs, idle-site emails, Simple Hack team keys, the selected team, `hack_event_storage_*` and `hack_publish_event_website`, and the MCPJam directory-policy lane. Added: Teams (invitation by email, `owner=<team>`), site editors (one site, `owner=<account>`, held to `auth.EditorAllows`), and rules for KV, SQLite and files. Simple Hack runs on them: organisers are members of the event's account, teammates are editors of their team site, and site and storage tools take `site` and `owner` = the event's name. Deleting a team is refused only for live sites; its Recently deleted sites go with it. An admin's own account does ordinary things like anyone (teams, voting). The company install is the same Simple Host with company sign-in; the separate enterprise repository is to be archived. Docs, skills, API description and features page were brought in step in one pass. Reason: keep everything as small as possible; delete rather than maintain.
- **2026-11-19 (owner). The separate static page server is removed: "site serving is one module inside the one program."** No second program and no second way of serving pages; the `static` command, its settings, saved routing copy and Compose service are deleted. Supersedes decisions 13 (a split Static process), 14 (Static serving pages in an outage) and 17 (Static switch-on date). Access markers stay, because the program itself reads them before serving a file. Reason: serving pages while the main program is down was never the intent.
- **2026-11-19 (owner). The PhotoDNA image check is removed.** The matching service was never approved for this product ("We didn't get approval, unless we can use something else. We can't do this."), so the whole check is deleted: the provider, the background queue and worker, quarantine and report filing, the admin Image matches section and its two routes, the `PHOTODNA_*` and `IMAGE_SCAN_*` settings (an environment that still sets them starts as before), the runbook and the privacy-page line. It never ran in production (no key was ever set). The `image_scan_*` tables stay, unused; no migration. Nothing in the product says or implies uploaded images are checked against hash sets. Supersedes the 2026-10-24 decision "Image hash matching through PhotoDNA (SIM-200)", whose text below is history. Not decided: whether to check images some other way later; that needs its own decision.
- **2026-11-19 (owner, "A: invitations"). Nobody is put in a team without saying yes.** Adding a member records an invitation to an email address, never a handle; only the account whose verified sign-in email it is sees it when signed in and accepts or declines, and only accepting makes them a member. The answer to an invitation is the same whether or not anyone has that email, the prefix search of people is removed, nothing is emailed (outbound mail stays the owner's call), and a person who alone belongs to a team takes it, sites and all, when they delete their account. Reason: the security check refused adding people without consent, since it let anyone pull a stranger into a team and showed which emails and handles have accounts. Email only (amended the same day): a handle can be given up and taken by someone else, and an account whose username is no email could match one, so an invitation could reach the wrong person; a verified sign-in email is the one identity both sides can name.
- **2026-11-19 (owner, "Yes to all"). Teams are a Simple Host feature.** A team is an account that owns sites, which people join; members act with their own sign-in, key or AI-app connection by naming the team as the owner, and there are no team keys. The owner's six answers: (1) one role, no admin/member split; (2) any member may manage the team's sites and members and delete the team once it owns no sites; (3) Simple Hack keeps its team admins; (4) a hackathon team becomes the editor list of its site under the event's team; (5) Hack team keys and the "selected team" connection stop when Hack moves onto platform teams, with no transition period; (6) teams are offered to everyone on the hosted service, with no switch. Supersedes "groups and roles in the platform until a real product needs them" under 2026-11-12's "Not doing": the real need is a company install that already runs teams. Built in steps; step 1 (TM-S1) adds platform teams with Simple Hack untouched. A team is a `users` row with its own `is_team` flag rather than `event_account` alone, because admin-issued event accounts are people who hold keys. Reason: Simple Host replaces an older install whose people work in teams.
- **2026-11-19 (owner). Presets are deleted for every storage kind: "rules were created for this reason."** Rules are the only way to say who may read, add, edit and delete key-value, SQLite and file data, always on; a resource of any kind with no stored rules is owner-only, decided in one place (`EffectiveRules`); the converter and its command are removed. An old preset field is refused with `invalid_resource`. Supersedes the preset decisions of 2026-10-10 and 2026-10-14 and the "file access keeps today's policies" part of decision 19. Reason: two access models for the same data cost more than they give.
- **2026-11-19 (owner). The Coolify, Railway, Render and Fly.io install options are removed.** Kept: Docker Compose and the plain installer, Kubernetes with Helm, and DigitalOcean. Reason: each platform recipe was a separate thing to test and release for few users.
- **2026-11-19 (owner). The older saved data is removed outright.** State, collections, the declared kinds (Page info, Submissions, Personal, Shared board), `SH.data`/`SH.state`/`SH.collection`, their routes, AI tools, dashboard pages, emails, settings and the timed-switch notice machinery are deleted, with no switch date and no upgrade path: an old route answers the ordinary 404. The rows stay in the database (no migration, no table drops); account erasure still removes a person's old rows. Supersedes the phase-out decisions of 2026-10-10 and 2026-10-12. Reason: nobody active depends on them, and two ways to save data cost more than they give.
- **2026-11-18 (SIM-470). Page addresses.** On program-served pages a file uses `/x` and a folder index uses `/x/`. The other spelling redirects permanently and keeps the query. A1 keeps explicit `/x.html` available. B1 keeps both pages when both exist. C1 is the proposed follow-up for the six hand-managed web servers. Web-server changes are on hold pending the front-door decision. A site's own redirect rules are decided first, exactly as before. The slash redirect happens only where the file lookup would otherwise serve or miss, so it is always the last hop and the publish-time rule check does not model it. A folder without a page still hides a rule that is not forced.

### 2026-11-12 — Re-architecture: platform, products, add-ons

Agreed with the owner on 2026-11-12. Source of truth for the refactor; where the older plans (SIM-401, SIM-413) disagree, these win. Entries below that they replace are marked "Replaced 2026-11-12".

Settled with the owner:

- **Layers.** Platform = Simple Host. Add-ons = a secrets service and workers (none built now). Products = Simple Hack (built), travel and trainers (not built).
- **Enterprise is frozen and comes back as add-ons.** Nobody uses it. Its separate repo is frozen and is not moved here during the refactor. After the split it is rebuilt in this repo as an organisation pack of add-ons: object storage for site files first, then company-only sign-in, audit log, access levels and teams, admin tooling. The refactor only shapes the storage layer so an object-storage backend can slot in later. The Host-vs-Enterprise parity rule and its check are removed; `PARITY.md` was deleted from this repo on 2026-11-19 (owner decision); the frozen Enterprise repo keeps its copy, and the owner's knowledge base reads the table from there. Reason: a parity rule against a product nobody runs costs every change and protects no one.
- **Self-hosting.** Docker Compose is the tested way; Kubernetes (Helm) is the second way, for organisations; an install on its own address is set up one way; self-hosters run documented upgrade steps.
- **Roles.** The main session plans and orchestrates; Opus agents and Codex Sol build; Codex Astra reviews; no smaller models for build work.
- **Impact tiers decide when the owner is involved.** Low (nothing visible changes) ships silently into a digest. Medium (visible, reversible) ships and is shown. High (sign-in, keys, permissions, account deletion, data that moves or cannot be undone, anything sent to other people, live web-server settings) waits for the owner's go. The tier follows what a change does, not only which files it touches.
- **No other feature work in the repo while the refactor runs**; Auto-ship is paused.
- **SIM-449** (restoring a Hack team site from the bin can drop an organiser's take-down) is fixed inside the refactor, with the site write gates.
- **Baseline.** SIM-440, SIM-441, SIM-442/443/444 and SIM-448 (if landed) shipped just before and are part of what the refactor preserves.

Layout:

- **1. One repo, three areas:** the platform in `host/`, each product in `products/`, each add-on in `addons/` once one exists; one Go module, with the rules engine as the one nested module. Reason: the simplest layout with a real boundary; modules per product add release work for no gain.
- **2. Imports only point down.** The platform imports only the platform; a product imports the platform and itself; products and add-ons never import each other; today's layering rules inside the platform stay. Reason: a build check enforces it, so the boundary cannot erode.
- **3. A full product is chosen when the program is built.** `simple-host` is the platform alone; `simple-hack` is the platform plus Hack. An install records which product it is and refuses to start as another. Reason: the platform program holds no product code or text, and an install cannot turn into another product by accident.
- **4. A light product is files the platform reads:** templates, row rules, a skill and text, loaded by the same program, with no build of its own. Designed now, built with the first light product. Reason: adding one needs no new program.
- **5. A light product can use only what the platform offers:** visitors, the site owner, and rows that belong to the signed-in person. It cannot invent trusted roles, membership or background work. Reason: one trainer whose clients see their own records fits; an organisation of trainers with assignments needs a platform ability or a small code product, decided when that product is real.
- **6. One full product per install,** plus any number of light products and sites. Reason: matches separate accounts per install and keeps each program small.
- **7. A product plugs in through one description** (pages, data, AI tools, settings, docs, jobs). The platform calls it only at a limited set of points drawn from today's code: key lookup, account deletion, site write gates, notification lists, image take-down, serving its own addresses, storage rule bindings, connected-app team selection. Reason: no plugin framework; the points are cut from real callers during the work, not frozen up front.
- **8. Platform text never names a product:** pages, API reference, AI tool list, skills and platform docs (not what users write or the domains they configure). The hackathons page and hackathon skills move to Simple Hack. Reason: people must be able to use Simple Host alone.

Data:

- **9. Separate accounts and database per install.** Owner's decision. Reason: one sign-in across installs can come later; it needs account linking, not a different split.
- **10. Each product owns its tables and migrations.** A new platform-only install creates no product tables; table names do not change; one combined migration order is kept. Reason: existing Simple Host databases keep the unused Hack tables; nothing is deleted.
- **11. The platform never queries a product's tables.** Every such query moves behind the product's description, found by a check, not a hand count; queries in one transaction today stay in one. Reason: the core of the untangling; it touches sign-in, account deletion and site gates, so each cut gets a security review.
- **12. Holding accounts become a platform idea** ("an account that holds sites for a group"); a connected app's selected team moves into Hack's own data. Reason: removes the two Hack columns on shared tables without renaming anything.

Processes:

- **13. One process per install by default.** Hosted Simple Host may split page serving into its own process, Static; hosted Simple Hack and small self-hosted installs stay one process. Reason: Hack is its own install, not a third process of Simple Host.
- **14. Static serves pages when the API or database is down,** from its own copy of site facts. Disk markers for private, offline and taken-down sites are checked first, and a site missing from the copy is never served from a guess. Reason: pages staying up is the reliability gain; the markers keep a newly private site private.
- **15. Sites limited to named people fail closed in an outage:** if the database cannot be reached they show an error page. Owner's decision, confirmed 2026-11-12. Reason: a person removed from the list can never get in during an outage.
- **16. Add-ons are optional and separate:** their own process behind the same front door, or inside the program when they need no isolation; the secrets service will be its own process. None is built now.
- **17. Static is switched on after 2 Feb 2027;** built and tested now, with test traffic kept out of the research data. Reason: it changes what the paper metrics measure.
- **18. Efficiency is measured:** a speed and memory target for page serving, set from a load test. The 1 GB target covers a whole small self-hosted install, database included. Reason: a measured target is more useful than a fixed cap.

Saved data:

- **19. Row rules replace the access presets:** rules in the style of Postgres row security on per-site databases and key-value data; nothing is allowed unless a rule allows it. File access keeps today's policies. Reason: one engine for every product, and what makes light products possible.
- **20. Products add trusted facts to the rules.** Hack adds team member, organiser, stage and deadline from the server's own data, and Hack's own gates still apply whatever the rules say. Reason: the engine knows nothing about hackathons, and a rule cannot weaken a product's safety checks.
- **21. Key-value data moves into its own small database per namespace within each site,** keeping today's size limits, authorship, notifications, export and deletion, with a verification step and a way back. Reason: one store for saved data; backups cover the database and the files together.
- **22. No sandbox for site databases:** limits inside the program and recovery from errors; visitors never send raw queries once the old route is retired. Owner's decision. Reason: a sandbox was more than the requirement needs.
- **23. The presets and the older saved-data APIs retire on one date,** as two separate things, each with its own notice to the owners affected; our own sites convert first. Reason: one hard switch, as the owner asked.

Implementation decisions for 19–23 (rules-track review, 2026-11-14):

- **Language and clauses.** The grammar and two-valued, typed comparison semantics are in `docs/designs/storage-rules.md`. Permissive policies OR together, restrictive policies AND together; without an applicable permissive policy, access is denied. Missing edit check inherits using. Edit and delete require read visibility of the stored row, not of the edited row. Every permissive edit/delete/all using alternative must contain a positive identity guard; a guard only in check does not count.
- **Approval stamp.** A table holds new posts only when its effective set names `approved_at` and the column is TEXT. Visitor adds store NULL; owner-on-site and owner tools stamp the current time (owner tools may supply a value). Only those owner paths may edit it. An unreferenced leftover column is ordinary data. Rules alone decide held-row visibility.
- **Suspended accounts.** An identity-dependent permissive policy requires the active-account check; a suspended caller gets `account_suspended`. A permissive public rule such as `true` still grants what anyone may read, even when a restrictive policy mentions identity.
- **Limits and recovery.** Saves are bounded to 256 KiB; expressions, lists, policies and composed predicates have the documented engine bounds. One SQLite slot per site is the default. Connection memory follows `ceil_MiB(3 MiB + clamp(D/4, 256 KiB, 2 MiB) + max(2D, 1 MiB))`, capped at the driver's 4096 MiB ceiling. D is database plus WAL for reads, and database plus remaining pooled write budget (capped at the site limit) for writes. This bounds SQLite allocation per connection, not the Go heap or the whole install. These are engineering guards, not the owner's whole-install performance targets.
- **Move and maintenance.** Key-value data has one file per namespace; the cutover deletes its Postgres rows with the marker change. Postgres stays the JSON normalizer. The server holds a shared data-directory maintenance lock; data-changing commands need an exclusive lock and that install stopped, one install at a time at a quiet hour.
- **Older programs.** Deny-visitor fill columns deny all page callers, including owner-on-site, on an older program. An older program's subsequent resource save overwrites that fill and serves the supplied preset, leaving rules present; a rules-aware program then reports invalid state. The fill is only a safety net; the shared oldest-safe-program floor protects converted resources.
- **Spam check and recipes.** `auth.checked` is not declared without a configured spam check and is usable only in add checks. Recipe topic names stay unchanged. File buckets take rules too (FR-S1).

Open-point dispositions (section 7 of the rules brief; defaults remain defaults until approved):

- **Conversion scope, owner decision 2026-11-13.** “All sites under my account are our own sites”: R4-S2 includes all sites owned by `vineetu` on Host. Hack has test data only, so all Hack sites may convert in that step; R4-S4 needs no separate owner approval.
- **Research metrics (proposed default).** Keep `kv_value_bytes` for the Postgres part until that path retires, with value-text bytes beside it; keep `kv_rows` and add `resources_rules`, `resources_rules_invalid`, `resources_preset`. The owner confirms research acceptability before cutover.
- **Key order (proposed default).** Accept byte order after the move and identify any namespaces whose old ordering differs in the dry run.
- **Dashboard and notice (pending).** R3-S7b proposes the Storage wording for the R4-S2 request. The owner sets the notice period and switch instant with the drafts; the default reminder is one week before the switch. No date is invented here.
- **Notifications and key existence (brief defaults).** The owner's push rule grants its chosen column to the row's author regardless of row-read visibility; delivery and routing stay unchanged. A caller permitted to attempt a KV add can learn that a key exists through `key_exists`. A global UNIQUE conflict may reveal a hidden row. These existing disclosures are documented, not silently changed.


Self-hosting and parity:

- **24. Docker Compose is the tested way,** for the platform alone and for the platform plus a product; Railway and the one-click platforms are thin layers on it. Owner's decision.
- **25. Kubernetes is the second way, for organisations:** one copy at a time, no rolling upgrades. Reason: site databases live on local disk, so two copies cannot write at once. A chart for the platform alone is new work.
- **26. Shared settings, a few templates:** the settings and versions every layer needs come from one place, and each way of installing is proved by an install test. Reason: stops today's version drift without a packaging language.
- **27. Parity means the same outcomes:** every supported step works on the website, in the API and in an AI app, with deliberate exceptions written down; one command runs the checks for every product.
- **28. Upgrades have documented steps:** the upgrade command takes a backup, moves the data and verifies it; release notes say which versions can upgrade directly. Owner's decision.
- **29. One version for the whole repo;** each product's program is built from the same release. Reason: replaces today's two version families.

How the work runs (delivery, not lasting architecture): today's behaviour is recorded first, with approved differences listed, and the database tests stay; small steps are deployed separately from being switched on, and steps that move data carry their own way back; the split and the row rules run side by side and meet at the storage rule bindings; builder and reviewer are separate and the running app is tested in a browser.

Not doing: separate modules per product, a plugin framework, renamed tables, a queue, service mesh or extra database servers, a process sandbox, a packaging language, the secrets service, workers, travel or trainers now, one account across installs, groups and roles in the platform until a real product needs them.
- **2026-11-12 (owner, SIM-448). Private from creation.** New sites may choose `access: specific` and optional viewer emails in the create call, protected before the first request. No viewers means owner only. Omitted access stays anyone; no passcode, offline or private-by-default creation option. Existing access tools stay unchanged; Simple Hack does not offer named viewers.

- **2026-11-12 (owner, SIM-440). Redirect rules and plain addresses.** Directory-only pages keep the 301 to a trailing slash so existing relative links work; a sibling `faq.html` serves `/faq` with 200. Root `_redirects` rules run after all access gates. Versions retain the file, but `current` omits it; the `redirects` marker beside `current` holds its bytes. External absolute HTTP(S) targets are allowed only with a literal host. No opt-in setting.


- **2026-11-09 (owner). Judging locks follow the stage.** Remove the separate Lock judging and Unlock controls: Judging opens scoring, Finish judging (Results) locks it, and moving back to Judging or earlier clears the lock. Archived retains its lock. Supersedes the 2026-10-31 rule that Results → Judging kept the lock. Reason: a separate lock confuses organisers.
- **2026-11-09 (owner). Move stages and publish only from Home on the website.** Home contains preview, final tie order, confirmation and the announcement offer, including republishing after End. Judging and Results keep their operational views. REST and MCP stage/publish tools stay available. Reason: moving an event forward from scattered screens is confusing.


- **2026-11-09. Organisers judge only when ticked (owner, SIM-419).** Judges are joined judges plus organisers selected in Settings → Judging. Existing organisers with any scores start selected. Reason: one judge definition must drive assignments, scoring access, counts and checklists; organisers opt in. Starting Judging confirms mode, target, people and coverage, with links to fix each.

- **2026-11-09. Scoring opens at Judging (owner, SIM-416).** Entries closed is the setup time: mode, judges per team, rubric and assignments; judges can't score yet. Moving to Judging locks that setup and Automatic mode assigns judges then. Going back to Entries closed pauses scoring and unlocks setup. Reverses 'judges score from Closed on' (2026-11-02). Reason: on the practice event, scores given at Entries closed silently stopped counting when the mode changed.
- **2026-11-09 (owner). Organiser assistant v2: on every organiser screen, explains every setting.**
  The SIM-394 chat was only on Home and could not answer most settings questions ("a chatbot
  that says it helps you set up but can't answer questions about settings isn't helping; half
  information is worse than none"). Its point is to help the organiser run the whole event, so
  Ask floats on every organiser screen of the event (same chat, same history), and it covers
  all of organising: what every organiser setting, option and action means, its effects, when
  to use it, where it is, and what happens if. Its product knowledge is one source kept with
  the app: the explanation layer of the shared navigation map
  (`products/hack/rules/hackevents/navigation-help.json`), checked against the screens so a setting
  without an explanation fails the build, plus the event's own current settings. Still never
  changes anything and never guesses; the eval covers every settings area. Same limits ($5 a
  month, 30 questions per organiser per day). Organisers only, as before.

- **2026-11-07 (owner, SIM-394). A built-in assistant for organisers only.** An exception to
  "people use their own AI apps": setting up an event is complicated, so organiser Home gets a
  small chat that answers questions about that event in one or two lines and links to where to
  act. Participants and judges don't get it. It never changes the event. Accuracy beats
  coverage: when unsure it says so and links the setting or the docs. Its knowledge is only the
  shared navigation map, the event's own data and checklist, and the docs. The server calls any
  OpenAI-compatible endpoint (base URL, model, key); the key never reaches the browser. Hosted
  uses Ollama Cloud (DeepSeek), with a $5 a month hard cap and 30 questions per organiser per
  day; self-hosted is off until the operator sets an endpoint. Chats stay in the browser. An
  eval set of real organiser questions runs on each build. Hosted privacy page names the provider.

- **2026-11-06 (owner, SIM-389). Documentation ships inside the product at /docs/.**
  Starlight source is in docs/site; build Host and Hack separately, commit static output,
  and embed it in the Go binary. Node is build-time only. Reuse the shared site chrome,
  theme, and instance/limits wording. Features explains what; docs gives task steps with
  links back to feature IDs. Keep Swagger at /docs/api/ until the reference follow-up.
  No separate docs service, generated reference, or full self-hosting guide in this slice.

- **2026-11-06 (owner). One name per person in Simple Hack.** Every event uses
  the account name (`users.display_name`), so an Account rename appears across
  events immediately. Joining asks for a name only when the account has none,
  and saves it to the account in the membership transaction. The public event
  organiser name remains event data; on creation it fills an unnamed account.
  Historical event names backfill unnamed accounts only, using the latest
  nonblank membership or former-judge name. Legacy name columns remain for
  binary rollback compatibility. Reason: per-event names drifted from Account.

- **2026-11-05 (owner). Three tabs on the owner page.** Sites is the default and keeps
  Recently deleted below the site list. Analytics starts with its numbers and range selector.
  Settings holds the account sections, with Delete account last. Each section keeps its own
  visibility rules, and existing section links open its tab. Reason: account sections were
  appearing above Analytics and pushing the numbers to the bottom (SIM-381).

- **2026-11-05 (owner). Notifications and messaging are one system.** Owner's rule: "This
  notification and messaging system should be part of the notifications, not separate from it.
  It should be architectural-level, similar in kind. Everything should be done via the API /
  MCP." Judge notices, team messages and reminder times are notice kinds and an event setting
  in the existing notices table and email queue, not a parallel system. One reminder list per
  event drives both audiences: participant entry reminders and judge reminders. Judging close
  time comes from the event's own `judging_ends_at` field, added in migration 0003, rather than
  inferring it from schedule row names, which is fragile. Reason: one place for everything that
  reaches a person, the same opt-out and batching.

- 2026-11-04 (owner): support password sign-in on self-hosted installs, off by default in the binary and on hosted production. Compose and Helm enable it by default. Self sign-up is a separate setting, on by default; operators may restrict account creation to the admin. Temporary admin passwords must be changed at first sign-in. No TOTP/2-step, leaked-password checks or passkeys. Hide self-host/run-your-own marketing on self-hosted installs, retaining it on simple-host.app and simple-hack.app.


- **2026-11-02. Full-test fixes, the coordinator's calls (open to the owner's override).**
  Moving the event to Closed or Judging settles every draft, so incomplete drafts are judged
  (flagged Incomplete) even in an Open-mode event with no deadline. A team that never opened the
  entry form but published its team site is judged too, as an Incomplete entry: the site is part
  of the entry. A team with neither stays out. Automatic assignment, Judging progress and the
  Start judging confirm count exactly the teams the judges' queues will show. A date-only event
  end means the whole of that day. A judge (not an organiser) gets a team's site preview and
  deadline links only for a team they may score and only once that team can no longer change its
  site (entries closed or its own deadline passed), not only once judging starts, because judges
  score from Closed on. Reason: today's full production test (judges saw "you've scored
  everyone" with nothing to judge) and security review F1.
- **2026-11-02. A schedule that acts (feature audit item 10).** The event's real times show in
  the schedule by themselves as fixed, non-editable rows that can never drift: event start and
  end, the entry deadline (and a team's own extension in that team's view), the voting window
  and results published once known. They are computed from the settings on every read, never
  copied, and each says where it is set ("Set in Entries", with a link for organisers). The
  schedule nudges people at the right time: participant Home shows "<item> starts in 15
  minutes" and "<item> is on now", and the organiser's next step picks up a schedule row that
  lines up with a forward stage move ("Kickoff is now. Open sign-up?", "Entries are due now.
  Close entries?"). The nudge is an in-app line only. The schedule sends no email of its own,
  because deadline reminder emails are being built separately. It never acts by itself:
  schedule rows never move stages, because a delayed kickoff must not close entries early. It
  only prompts, and the organiser presses the button. Reason: owner, 2026-11-02.
- **2026-11-02. A schedule that acts, the coordinator's calls (open to the owner's override).**
  An organiser links a typed row to a move with "When this starts, ask to" (Open sign-up,
  Start building, Close entries, Start judging, Finish judging, Publish results; never End
  event, which is final). The entry deadline always asks to close entries, a start with a time
  of day asks to start building, and an end with a time asks to close entries when there is no
  deadline. A date with no time shows as All day and prompts nothing, since Basics saves dates
  only. The latest row whose time has come wins, and the cue stays until the stage moves. A
  team's extension replaces the event deadline in that team's view rather than adding a second
  row. Judges get no schedule changes. Prompts are shown to organisers only. No migration: the
  prompt lives in the existing schedule JSON. Reason: small, reversible calls made to build it
  end to end without waiting on the owner.

- **2026-11-02. Decision emails now go out (audit item 7).** Approving or rejecting an
  application now emails the applicant, as part of the wider "notify people when something
  waits on them" feature. This supersedes "No decision email goes out yet" in the 2026-10-31
  "Application design calls" entry below. Reason: a missed approval or rejection costs the
  organiser and the applicant more than one more email.
- **2026-11-02. Email is on by default with one account-level opt-out.** A single Account
  switch, "Email me when something waits on me," turns every kind of these notices off at
  once; there is no per-kind matrix. Reason: these are transactional notices about the
  person's own team and application, the brief allows an opt-out, and a matrix is more UI
  than the problem needs.
- **2026-11-02. One email per kind per 15 minutes per person, batched.** Everything of one
  kind that piles up in the window goes out together in the next email, across events.
  Reason: owner's brief, and it caps a request/withdraw loop at four emails an hour.
- **2026-11-02. Organisers get counts, never applicant names, by email; team admins get
  names.** Team admins already see requester names on Team, so their email repeats what
  they can already see; organisers never see an applicant's name there. Reason: least
  personal data in inboxes.
- **2026-11-02. Team lock is in-app only, no email.** Reason: nothing to act on.
- **2026-11-02. Leaving still sends nothing.** Confirms the 2026-10-31 rule stands even now
  that email notifications exist for other kinds.
- **2026-10-31. Anyone can leave an event (SIM-340).** Participants, judges and organisers can
  all leave an event they are in, from the website (Overview, Settings, or a Home row menu) or
  an AI app. The only organiser is told up front that leaving closes the event, and chooses
  to end or delete it. The event's creator must name a successor organiser first. Nobody can
  leave once the event has ended. Participants and judges were the cases that mattered first.
  The owner joined as a contestant by mistake on 2026-10-28 and could not get out. Organiser
  handover and closing exist to make that one route complete, not because they were the
  original ask.
- **2026-10-31. Leave this event: owner-confirmed.** A judge's scores stay and keep counting
  exactly as they stood when they left, confirmed by the owner. An organiser can delete a
  departed judge's scores so they stop counting. A participant can leave any time before the
  event ends, including past their team's effective deadline, or once the event is closed,
  judging or results: before that point, leaving a team it empties deletes the team, its
  entry and its site, same as before; past it, leaving never touches the team, its entry,
  its site or its scores, even for the team's last member — it only takes the leaver off the
  member list, and that team can never take on a new member again, by code or otherwise. A
  pending applicant can withdraw, and so can a rejected one — confirmed by the owner
  2026-10-31, superseding the earlier rule that a rejected applicant couldn't leave — deleting
  their row exactly like a withdraw; they may apply again later and the organiser decides
  again, with no extra machinery to stop it. Leaving doesn't send any new notifications to
  teammates or organisers.
- **2026-10-31. Applications without a join link.** A person can apply to an event from Find
  a hackathon or its public page without a join link, for every event, including ones that
  already exist. Applications are on by default, and the organiser can turn them off per event
  in Settings. An application becomes a pending row in People → Applications, decided through
  the existing approval flow. Name and email come from sign-in, not the form. The applicant may
  optionally add a city and country, an age range, and a gender with a Prefer not to say option,
  plus the organiser's own sign-up questions.
- **2026-10-31. Application design calls, open to the owner's override.** Every application
  waits for an organiser's decision even when join-link sign-ups don't, because a stranger who
  found a listed event is not the same as someone the organiser invited. No decision email goes
  out yet (superseded 2026-11-02: decision emails now go out). The join-link sign-up form stays as it was. AgentCat never receives city, country,
  age range or gender. There is no age restriction on applying. Under 18 shows a line asking a
  parent or guardian to agree to the Terms.
- **2026-10-31. Only listed events take applications.** Apply shows, and applications are
  accepted, only for events listed in Find a hackathon. An unlisted event stays join-link only,
  because its organiser chose not to be found. Listing it later turns Apply on (owner, after
  the security review raised it).

- **2026-10-30. Passcodes stay out of default chat flows.** The owner requires passcode
  setup and display on the Passcode screen or in the dashboard. Connector results never
  return plaintext passcodes, including generated ones. Agents may still send a passcode
  they already hold for the person's own use. Screen tool calls use ephemeral ECDH and
  sealed values because app-only visibility does not guarantee exclusion from model context.

- **2026-10-30. `visitor_read_site` joins the core 20 (now 21); a public Cost and limits page.**
  Lightsage's connector-only Haiku 4.5 harness for "someone shared a site with me" called no
  tool at all in 3 of 5 runs, because no visitor tool was in the compact listing: `find_tools`
  never got a chance to run. `visitor_read_site` (read-only) moves into the core; `visitor_add_entry`
  and `visitor_change_entry` stay reached through `find_tools`/`run_tool`. OpenAI/ChatGPT flat
  listings are unchanged at 58. Separately, agent comparisons kept failing to find a plans or
  pricing page (Lightsage, SIM-184/SIM-190): simple-host.app gets a public `/pricing` ("Cost and
  limits") page, generated from this install's own configuration like the settings docs, so a
  self-hosted install states its own numbers and the page never drifts from the code.
- **2026-10-30. The signed-in Simple Hack app is rebuilt from the UX atlas.** One app shell for every role (event switcher, a sidebar per role, a Home that says what to do next), designed screen by screen in `docs/ux-atlas/` and built as one module per atlas screen under `static/hack/`, with no change to the API or MCP tools. The atlas is the source of truth: a new feature or a removed one changes the atlas first, then its screen. The new app is light only, like the hack landings. Reason: the owner judged the old UX the main problem after hand-testing (2026-10-28) and asked for a full overhaul that stays easy to change, not band-aids.
- **2026-10-29. First-site consent includes named viewers (SSO red-team F1).**
  The owner ruled that a site's viewer list is not permission to identify a browser.
  Every person taps Continue as once per immutable site, then the choice is remembered.
  Company sign-in alone does not establish permission to disclose identity to a site;
  Enterprise uses the same tap. Background fetches, prefetch and prerender cannot sign
  people in. Pending handoffs record no visit until the browser proves its nonce.
  AI passcode tries use per-person limits and a separate site budget from browsers.

- **2026-10-29. Visitor tools in connected AI apps (SIM-338 phase 4).** `visitor_read_site`, `visitor_add_entry`, and `visitor_change_entry` act with the person's visitor rights on a site, including when that person owns it. Each call uses a server-minted pass for one person and one site, revoked when the call ends; existing owner tools keep their authority. Named viewers, offline status, passcodes, and storage presets are checked on every call. Changes cover only the person's own entries. Owner decisions 8, 9, and 10 override the plan: passcode sites accept an optional passcode with the browser's passcode checks and separate AI attempt limits; there is no owner switch; AgentCat receives the same arguments, results, and intent as other calls, with the existing secret and file-content drops. Results omit other people's emails and account IDs. The tools stay outside the core 20 and appear individually for OpenAI clients. Writes have a per-person, per-site daily cap (default 200), and data history records the connected app. Simple Hack does not offer these tools; Enterprise is a later port. This changes no browser sign-in flow.

- **2026-10-29. One sign-in across sites (SIM-338, decisions 1 to 7).**
  The apex may set one strictly necessary, HttpOnly, Secure, host-only
  `__Host-sh_sso` cookie, with SameSite=Lax and Path=/ as required by `__Host-`.
  This reverses the no-cookie rule for simple-host.app. Only `/v1/sso/*` reads it;
  it mints site passes and never authorizes account APIs. Sites use top-level
  redirects and nonce-bound, one-time codes, including custom domains. Sign-in
  happens on the apex card, with email or the instance's identity provider, and
  gives visitors a normal account with an empty dashboard. Account growth and
  signup counts count only people with a site. Consent is remembered per person
  and site, including explicitly named viewers and Enterprise (owner correction below). Private
  named-viewer sites hop automatically; ordinary pages wait for Sign in.
  Signing out on a site or the dashboard ends that browser's parent dashboard
  key, apex pass, and all site sessions minted from it. This replaces the plan's
  per-site sign-out and removes the proposed session-list UI. Legacy visitor
  sessions also finish sign-out at the apex when one is configured, even if
  the local session has expired (review correction, 2026-10-29). Simple Hack uses its
  own apex, and self-hosted company sign-in uses OIDC. Reason: owner approval
  of A1 and the simpler single Sign out, including the brief apex navigation
  on custom domains.

- **2026-10-29. AgentCat receives tool-call context.** The owner overrides the 2026-10-23 minimal design to learn what people are trying to do. For each connector tool call AgentCat gets the arguments and result (each capped at 8 KB) and the agent's stated intent, plus the usage fields sent since 2026-10-23. Personal data is removed by AgentCat's own server-side redaction (on for our project), not by our own pattern matching (owner, 2026-10-29). Our sender leaves out what is not conversation content: passcodes, keys, tokens, and signing secrets (by field name), file contents and base64 data (size and type only), and raw visitor emails (the visitor reference instead). The optional `context` input that carries the stated intent was first offered to every app except ChatGPT, OpenAI, and Codex connections, pending the ChatGPT plugin approval (resubmission SIM-334, follow-up SIM-337), since a free-text field about the user's request is the kind of input a reviewer may flag; superseded the same day, see below. Arguments and results telemetry covers all apps, ChatGPT included, because AgentCat is a disclosed processor and not part of a tool response.

- **2026-10-29. The `context` input is offered to every caller, ChatGPT, OpenAI, and Codex included.** Supersedes the wait-for-plugin-approval exclusion above, decided the same day. Reason: owner's call — AgentCat's own redaction already covers personal data in that field (see above), so there is no reason to withhold it from OpenAI clients while a resubmission is in review.

- **2026-10-28. OpenAI Host connections list operations individually.** ChatGPT,
  OpenAI, and Codex app names, matched without case sensitivity, receive every
  permitted Host operation without discovery wrappers. Cached wrapper calls still
  work. Other apps keep the compact list and existing steering text. OpenAI callers
  offer personal photos before creating a link and discuss notifications when asked.
  This supersedes the October 23 universal compact-list decision for these callers,
  following the owner's plugin audit brief.

- **2026-10-28. Data minimisation in connector results.** The default result carries no
  personal identifiers. Account email is returned only on request. Visitors appear as
  per-site opaque references, and their email is returned only when the owner asks who
  sent an entry. Viewer edits return only what changed. Signed links carry no readable
  internal IDs. ChatGPT and Codex connections list every tool individually because OpenAI
  forbids a generic executor; this supersedes the earlier core-listing decisions for those
  connections. Other clients keep their existing inventories. Reason: OpenAI's rejection
  on 2026-10-28 and its tool data-handling, privacy, and tool-independence guidelines.

- **2026-10-29. Team finding for online hackathons (SIM-225).** Approved participants find teammates privately on the signed-in team step, with the same abilities from an AI app. New teams default to anyone can ask; any teammate can choose code-only and a 120-character looking-for note. Lists show team name, track, capacity and display names. Solo participants may list themselves with a 120-character intro and accept or decline team invites; teammates accept or decline requests. Acceptance uses the existing approval, stage, capacity and one-team rules. Every join clears all other pending offers and the solo listing, including code joins and organiser placements; leaving restores nothing. Any teammate can remove another with the existing notice, never themselves. Organisers preview and confirm filling open teams with space, then new Team 1, Team 2 groups up to the event maximum, avoiding clashes. The event's Team finding switch defaults on; off hides stored offers and lists and refuses finding actions while codes still work. Nothing appears publicly. Reason: solo people at online events need to find each other without exchanging team codes elsewhere. Keep the implementation small and give REST, website and MCP full parity.
- **2026-10-27. Where the app shows MCP Apps, the photo picker opens in the chat; the upload
  link is for apps without them (SIM-226).** `create_upload_link` opens a photo picker in the
  chat for a connection that has shown MCP Apps support, and returns the `photos_url` link for
  everyone else, instead of handing every initialize-era client a sign-in link whether or not it
  could render the picker. Reason: owner, SIM-226.
- **2026-10-27. The 20 listed tools follow measured use, not a fixed list (SIM-226).** AgentCat's
  call counts decide which tools sit in the connector's first listing and which are reached
  through `find_tools`/`run_tool`; a tool moves in or out when the data says so. Reason: owner,
  AgentCat.
- **2026-10-27. Simple Hack browser-test fixes.** New events enter the public directory
  only when the organiser opts in; existing listings stay as they are. Judging freezes every
  entry, including teams with extra time. Narrowing voting eligibility drops earlier votes
  that no longer qualify and reports how many. Turning registration approval off asks whether
  to admit waiting applicants or keep them pending. The daily event limit counts only events
  that still exist. Reason: the owner's decisions after the production browser tests found
  misleading status, timing, listing and limit behaviour.

- **2026-10-27. Simple Hack is for handling a hackathon's logistics, wherever the organiser
  works.** Its purpose is making the logistics easy: event details, tracks, rubric,
  registration, judges, teams, judging and results. It does not prefer the website or an AI app.
  Every organiser, participant and judge step works fully in both, and a step that only works in
  one is a bug. Reason: on 2026-10-27 the COO of Generation Girl, who runs hackathons for
  partner companies' CSR programmes, said her team works through forms, and she hit a form error
  (a track name that would not save) while building a mock event in the browser. Ranking one
  way above the other would clash with the next organiser who prefers the opposite.
  Follow-ups: test every web form end to end for each role, and check that `/get-started`
  presents the website and the AI apps as equal ways in.

- **2026-10-25. The pitch is hosting and running, not building or posting.** Simple
  Host's main pitch is hosting what a person already made and keeping it online: its
  own domain, saved data, control over who can see it. The person's AI publishes it
  there through the connector; it does not build the site there, and the building
  happens wherever the person already works. Simple Hack's main pitch is running the
  hackathon end to end (sign-up, teams, judging, results); team sites and their
  hosting are a feature included in running the event, not the pitch itself. Reason:
  owner correction 2026-10-25, building is not Simple Host's job and posting is not
  Simple Hack's job.

- **2026-10-24. Image hash matching through PhotoDNA (SIM-200).** Every image written to a
  site, to files storage, or as a Simple Hack event icon or entry screenshot is checked after
  the write against hash sets of known child sexual abuse material through Microsoft PhotoDNA
  Cloud Service. A Match check sends only the image bytes, never a visitor's or owner's IP
  address, name, or email, and nothing is logged or stored beyond the evidence copy of a match.
  A Report, which the law requires after a match, sends the image, the account details of the
  uploader when known (the site owner for a site file; "anonymous visitor (no account)" for a
  files-storage upload with nobody signed in), the site address or event, and the reporting organisation's
  contact details to Microsoft's PhotoDNA Report service, which files it with NCMEC's
  CyberTipline. On a match the file is quarantined to an evidence folder that outlives the
  site and the account, removed from every served copy, the site (or event) is taken down with
  the existing operator take-down with nothing else deleted, the operator is emailed, and a
  CyberTipline report is filed with NCMEC through PhotoDNA, automatically or from a Report
  button on the admin page. Cloudflare's scanning tool was ruled out because sites are not
  proxied through Cloudflare; Google's Content Safety API is a classifier, not hash matching,
  and Thorn Safer is paid. Shipped 2026-11-02 off by default (nothing runs until
  `PHOTODNA_API_KEY` is set) pending the owner's PhotoDNA application. Reason: 18 U.S.C. 2258A
  requires a provider to report apparent child sexual abuse material it learns of and to
  preserve it, and the owner's standing rule that visitor IPs never leave the box.
  2026-11-02: for a site file the uploader is whoever deployed it, not the site owner: on
  Simple Hack the team member whose key deployed it or the organiser who published it, never
  the event's holding account.
- **2026-10-24. Simple Hack notification phase 3.** Team members and organisers receive
  visitor-save events through MCP Events or signed webhooks, using the hosted engine and
  sealed secrets. New team subscriptions stop at submission deadlines; deliveries continue.
  Leaving or removal deletes subscriptions. Organiser subscriptions and deliveries end
  with the event. The company package follows the same rules, including OIDC sign-in.
  This supersedes the phase-1 Hack exclusion below; Enterprise remains a separate port.
- **2026-10-24. Drop the `__Host-sh_from` attribution cookie (SIM-192).**
  Carry attribution in same-visit URLs/forms, recording it only when an account is
  created. Deliberately drop the former 30-day cross-tab/next-day attribution window.
  Reason: ePrivacy Art. 5(3) requires consent for a non-essential attribution cookie;
  the owner's standing rule is no cookies that are not necessary and no consent banner.

- **2026-10-23. MCP Apps review rules (SIM-195).** An enabled photo picker returns
  a sign-in photo URL without a grant or fragment token. Explicit modern non-UI
  clients keep tokened links, and flags-off output stays unchanged. Archive calls
  keep their result and hide the frame before it arrives; the archive credential
  can still reach that hidden frame because the standard has no per-call UI opt-out.
  Inline previews are passive; Full screen allows scripts only in a new sandbox,
  and Open remains the full interaction path. Preview loads do not count as visitors.
  Concurrent picker name collisions retain update_site's last-write behavior as
  an accepted limit. Reason: owner review decisions, without new tools or routes.

- **2026-10-23. Offer only working MCP Apps controls (SIM-195).** Remove the
  dashboard's disabled email switch and unavailable message. Email notification
  tools do not exist; a feature must work fully or not be offered (owner).

- **2026-10-23. Add personal photos from the dashboard or chat (SIM-185).** Owners open
  one Add photos page, choose images from their device, name them, and save them
  into an existing site's images folder as one normal version. The browser
  handles orientation, shrinking, re-encoding, and metadata removal, including
  local fallback decoders for HEIC and TIFF. The server validates only, to keep
  compute low. Existing website quotas and rollback apply. Visitor file storage
  stays separate. Reason: people should be able to use their own phone photos
  on a site built in their chat app.
  Chat agents hand over create_upload_link's photos_url: one site, 60 minutes,
  and up to 10 saves without browser sign-in. The link only adds photos and
  rechecks the creating sign-in; archive: true and Simple Hack keep archive uploads.

- **2026-10-23. The connector lists a core of 20 tools; find_tools and run_tool reach the rest.**
  Every app sees the 18 building tools plus find_tools and run_tool; the other tools are found by the
  job in plain words and run by name, and still answer when called directly. No per-account tiers,
  no MCP skills for now, no opt-in full listing. The server instructions hold only the cross-tool rules,
  under 2,000 characters. Simple Hack keeps its full listing until it has an eval suite. Why: 55 tools
  and 20,700 characters of instructions cost about 20,000 tokens before the person typed, and small
  models did as well with the core and found every advanced tool (owner, SIM-187 and SIM-179).
- **2026-10-22. Notification identity is an ID only.** Events carry the stamped visitor ID,
  or null for anonymous writes, never the visitor's account email. Agents read details with
  the storage tools and resolve signed-in visitors through `storage_visitor_emails` when needed.
- **2026-10-22. Plain webhooks ship with MCP Events.** Dashboard/API webhooks and MCP Events
  share one delivery engine and subscription table, so owners can receive entries whether
  or not their AI app supports MCP Events.
- **2026-10-22. Notification limits are environment settings.** Defaults are 10 subscriptions
  per site, 60 events per minute, 5,000 per day, and 7 days of history. Every limit is an env
  knob, including payload size, retries, timeouts, workers, expiry, and suspension thresholds.
- **2026-10-22. Simple Hack and Enterprise follow in phase 3.** Phase 1 offers notifications
  on Simple Host only; Hack advertises no Events capability and its routes return 404
  `not_offered`. Do not describe either product as having shipped notifications yet.

- **2026-10-16. Owner product knowledge server.** The owner approved a private MCP server at
  `https://simple-host.app/brain/mcp`, with a REST mirror at `/v1/brain` and a private
  `simple-host-brain` skill, so every AI app he uses (Claude, ChatGPT, Grok, Meta Muse, Instinct
  and others) understands Simple Host, Simple Hack, Enterprise, the self-hosted editions and
  Simple Hack for companies without him explaining: intent, features, parity, decisions and recent
  changes. Reason: he manages all of them and was re-explaining them to each agent. It is owner
  tooling, not a customer feature: only the platform admin's account may use it (everyone else
  403, tools never listed), it only reads, it reuses the connector's OAuth with its own resource
  so its tokens and the public connector's are not interchangeable, and it stays out of public
  docs, llms.txt, Get started, the skills and the plugins. It is always current: rebuilt hourly
  and after every hosted deploy from both repos' origin/main, so a change to FEATURES.md or an
  INTENT reaches it the same hour.
- **2026-10-16. Tasks and outreach live in Linear.** The owner's Linear workspace (team "Simple
  hack", key SIM) tracks owner to-dos (projects "Simple Host" and "Simple Hack") and outreach to
  hackathon organisers, universities, NGOs and companies about Simple Host and Simple Hack
  (project "Outreach", one issue per organisation or person, stage held in labels since the
  connector cannot add custom workflow states: Contacted, Replied, Call/Demo, Trying it, Using
  it, Not now; product labels host/hack/enterprise/hack-companies; type labels
  hackathon/university/ngo/company/community/press). Agents answering "what's open" or "who have
  we contacted" should use the Linear connector (`mcp__claude_ai_Linear__*`) against that
  workspace, not re-derive it from email. Reason: the owner sends a lot of outreach email and
  wants every agent, not just the one that sent it, to see and update the same board.
- **2026-10-16. Simple Hack for companies is the Docker package, not Kubernetes.** Replaced 2026-11-12: Kubernetes (Helm) is the second supported way, for organisations, one copy at a time; Docker Compose stays the tested way (re-architecture decisions 24 and 25). The owner approved selling Simple Hack to companies as the existing self-hosted package (`install.sh`: app, Postgres and Caddy on one small server; Coolify and the DigitalOcean one-click), with no Kubernetes or Helm. Reason: a company hackathon is about 20 to 100 people over a few days to a week, so it should be as light as possible; Simple Host Enterprise is the Kubernetes product.
- **2026-10-16. Company sign-in on self-hosted installs.** Organisers, teams, judges and the connector in people's AI apps can sign in through the company's OpenID Connect provider (Okta, Google Workspace, Microsoft Entra, Keycloak), set by `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET`, optionally limited by `ALLOWED_EMAIL_DOMAINS`, with `EMAIL_SIGNIN=off` to turn emailed codes off. The OIDC client and its rules are Enterprise's, ported (same author). The package also runs inside a company network: `--tls internal`, `--tls acme`, or `--tls certs` with the company's own certificates, and `--ca-cert` for an internal CA. Reason: a company runs its hackathon behind its own identity and network. simple-hack.app keeps email codes and Google.
- **2026-10-16. Light by design.** The single-container `docker run` variant (app with embedded Postgres) was not built: it would put a database supervisor, initdb, backups and major-version upgrades inside one image for little gain over the Compose package, which already runs on one small server. It is listed in PARITY.md with an estimate (1.5 to 2 days) for the owner to decide. `/companies` on simple-hack.app sells this, with a 45-second film in the owner's voice that closes on the address to start at, and stays light like the other Simple Hack landings.
- **2026-10-15. Count who joins from each source, and what they do next.** The owner approved
  three parts: (1) the admin page's Sign-ups by source opens each source to its accounts (email,
  handle, sign-up time, link detail) with a CSV, admin only; (2) each account shows whether it
  connected an AI app, published a site, got visitors, and when it was last active, with a funnel
  at the top; (3) a later sign-up still counts for the link that brought the browser in. The link
  (`?from=` and utm parameters, plus the referring site's host, never its path) is kept in a
  first-party, host-only, HttpOnly cookie set by the server for 30 days, first touch wins, and
  credits a browser sign-up from the site's pages, Google, or the /mcp consent page (the app's name
  is kept as the sign-up agent). Why first touch: the link that first introduced someone is what
  this is meant to measure (did Vercel Ship bring people in), and a later link should not take the
  credit for a visit someone already made. Why 30 days: long enough to cover "saw it at the event,
  signed up next week", short enough to stay honest about cause. A visit on one device and a
  sign-up on another cannot be linked without an identity, and none is created for this; the
  admin page says so. No IP is kept, nothing goes to a third party, and agent API sign-ups never
  take a browser's link. Any well-formed `from` value counts (unnamed ones show as
  `from=<value>`); names live in one list, `arrivalSources` in `h/signup.go`. Enterprise does not
  get this: its accounts come from the company's own identity provider.

- **2026-10-15. artifact-hub.com is a second front door, with its own film.** Simple Host has a
  second use case: an artifact hub, the one place to publish and manage the pages, apps, and
  documents people make in Claude, ChatGPT, Grok and other AI apps, each of which otherwise lives
  inside the app that made it. artifact-hub.com and www answer with a 302 (not 301, so it can
  change) to `https://simple-host.app/?from=artifact-hub`. That home page plays the Artifact Hub
  film (narrated by the owner) instead of the Simple Host film, with a matching title and end
  line; everything else is the same Simple Host. The choice lasts for the visit (sessionStorage),
  and a sign-up during that visit is labelled `artifact-hub` on the admin page's Sign-ups by
  source. Reason: the owner bought the domain for this use case (Vercel Ship, 2026-10-16) and wants
  people who land there to see why it fits them, without a separate product.
  Update 2026-10-15: the film, poster, page title and end line say Simple Host and never
  "Artifact Hub"; the `?from=artifact-hub` mechanism and its analytics source label stay. The
  narration is one continuous take, made like the home film's. Reason: the owner's new script, and
  per-line narration sounded flat.
  Update 2026-10-15: ship.vineetsriram.com (the owner's Vercel Ship poll) is a second named
  source, `?from=vercel-ship`, sharing the same film, title and poster as `artifact-hub` rather
  than getting its own. The two sources are now a small map (source key → film, in
  `st/host-story.html`; source key → `signup_source`, in `h/signup.go`) so adding a third source
  does not mean copying the film entry or the cookie logic. Reason: the poll's post-poll screen
  is a comparable "where did you come from" door, and the film already says what a visitor from
  either place needs to hear.
  Update 2026-10-19: the home page plays both films from one player instead of picking one at
  load time. Two small chapters above the player ("Build a website" and "Everything you make with
  AI") switch between them in place; the end card also offers "Next: `<the other film>`" once a
  film finishes. `?from=` and `#film=` still choose which chapter starts, but the other one is now
  always one tap away rather than requiring a fresh link. Reason: the owner approved surfacing
  both stories to every visitor instead of only the one their link happened to carry.
  Update 2026-10-22: Agent Con (San Jose) is a third named source, `?from=agentcon`, sharing the
  same film as `artifact-hub` and `vercel-ship`. Reason: a conference QR code is the same kind of
  "where did you come from" door as the poll and the domain, and the owner wants Agent Con
  attendees counted the same way.

- **2026-10-15. A self-hosted copy offers only what it can do, and names itself.** The owner's parity order: a person running their own copy must not be told about features their server cannot run, or sent to the hosted service. Key-dependent features (the comments preset needs Turnstile keys) are offered by the connector, the dashboard and the recipes only when the operator has set the keys, and the steps to set them are in docs/advanced. Claude's directory, the published plugins and the ChatGPT listing connect to simple-host.app and simple-hack.app, so any other server shows a custom connector with its own address instead.
- **2026-10-15. Meta Muse connects with a Client ID we host.** Muse cannot register itself and publishes no client metadata, so it asks the person for a Client ID. Each instance hosts a client metadata document for Muse at `/.well-known/muse-client.json` and recognises that one URL as a pre-registered public client (Muse's callback only, PKCE, refresh tokens as for every app). We do not fetch arbitrary URL client IDs: that would mean outbound requests to addresses anyone names, which is SSRF surface for one app's sake; DCR stays the path for everyone else, and discovery does not advertise client ID metadata documents so other apps keep registering. A person who types something else in the Client ID box is shown what to paste. Reason: the owner tried it and hit "the app is not known"; Muse is a real chat app people use, and the smallest safe change makes it work. Enterprise: gap recorded in PARITY.md.
- **2026-10-15. That Client ID also gets a short alias, `meta-muse`, shown everywhere instead of the URL.** The owner's phone appended ".com" to the pasted document URL (Muse's Client ID box is plain text, no validation), turning a working Client ID into an unknown one; he had typed his email before that for the same reason. The same pre-registered client now also answers to `meta-muse`, which a keyboard cannot mangle; the document URL still works too, since a Client ID Metadata Document's own address must remain valid as a client ID. The help page recognises a mangled copy of that URL (containing `muse-client`) and says plainly that the keyboard changed it. Reason: the owner hit the same class of failure twice; the short id removes the failure mode rather than explaining around it. Enterprise: gap recorded in PARITY.md.
- **2026-10-14. Visitors may post without signing in where the owner opts in, spam-checked by
  Cloudflare Turnstile.** A new storage preset, `comments` (read anyone, add `checked`, edit and
  delete owner), lets anyone add to that resource once Turnstile says the browser passed, with an
  optional approve-first hold per resource. Uses: guestbooks, comments, reviews and Q&A on business
  sites, and the comments and guestbook path for the planned WordPress move (thevannellivault.com is
  the test case). The other presets are unchanged, and Simple Hack does not offer it (it has no
  Turnstile keys). Reason: the owner wants anonymous posting on sites that opt in, and chose "an
  existing spam service, so it's not on us if we get it wrong" over building our own check.
  Enterprise does not offer it: every Enterprise visitor signs in through company identity.

- **2026-10-12. Older saved data is closed to new sites, then phased out.** Sites created on
  or after `LEGACY_STORAGE_CUTOFF` (simple-host.app: 2026-10-12; off by default elsewhere) get
  410 `legacy_storage_closed` from every state, collections and declared-kinds route, naming the
  storage resources to use instead. Sites created earlier keep working. We moved the sites of the
  owner's own accounts (vineetu, jot-transcribe, simple-host-team), the store reviewer account
  (openai-review) and the Chhota Break console (it now keeps version notes itself) to storage
  resources, each as a new site version so the old one can be rolled back to. The remaining small
  accounts get 30 days' written notice before the routes are removed; the notice and the removal
  date wait for the owner's approval. Reason: the owner approved the phase-out on 2026-10-12 ("do
  it in the background"); two storage systems for the same job kept leading agents to the old one.
- **2026-10-10. Storage access presets.** Replaced 2026-11-12: row rules replace the presets, and they retire on one date with notice (re-architecture decisions 19 and 23). Every KV namespace, file bucket and SQLite table has
  an access matrix: read, add, edit and delete, each one of nobody, owner, own, signed-in or
  anyone. Seven presets name the common cases (public, inbox, wall, records, personal, board,
  private, the default); SQLite sets a preset per table with a database default. Four rules
  refuse unsafe matrices when they are saved (no anonymous edit or delete, no add own, own needs
  signed-in adders, no edit or delete wider than read). Visitors never send SQL: the server
  builds every statement, and own edits and deletes carry the author check in the statement.
  Settings saved before presets keep working and are translated when the owner saves again.
  Reason: the owner wants a small, fixed set of generic policies enforced by the server, not a
  rule language (owner decisions 2026-10-10; design `docs/designs/storage-access-presets.md`).
- **2026-10-10. The owner on their own site has owner rights for saved data (D1).** When the
  site's owner signs in on their own site through visitor sign-in, with their account email, on
  one of the site's own addresses (its site host, a family address or its own domain; not the
  person host), the page acts with owner rights for storage data only: it reads every row, key
  and file, and edits and deletes where the preset's value allows the owner. It never reaches
  site settings, deploys, domains, passcodes, named viewers, keys, versions or deleting the site;
  those stay with the owner's key or connector. Owner writes from the page go through the same
  routes, limits and logs as any other page write. The trade-off, in plain words: while the
  owner is signed in on their own site, a bug or a malicious script on that site's pages (for
  example, a visitor's comment shown with innerHTML) could read or change that site's data with
  the owner's rights. The recipes write visitors' text with textContent and say so. A page the owner opens while
  signed in cannot be framed by another origin (frame-ancestors 'self'), and a framed page or a
  preview of an earlier version never gets owner rights, which closes clickjacking from sibling
  sites. A page that skips auth.js and runs on a custom domain served straight from disk is not
  covered by the framing check; the recipes use auth.js. Reason: the
  owner wants admin pages such as "all orders, set status" inside the site (owner decision
  2026-10-10).
- **2026-10-10. Simple Hack uses storage access presets too.** Replaced 2026-11-12: row rules replace the presets on Hack too, with Hack adding its trusted facts and keeping its own gates (re-architecture decisions 19 and 20). Replaces "Simple Hack keeps its
  storage rules (D2)". Once the presets were tested on Simple Host, team sites and custom event
  websites got the same matrix, seven presets, four rules and server-built table routes. Hack's
  own gates still apply on top: team membership and the team-site-only key, the submission
  deadline, an ended event and take-downs; and Hack keeps its one 1,000,000-byte pool for KV,
  SQLite and files. "Owner" on Hack means people, not the holding account. On a team site it is
  the team: the team key or the connector with the team selected, and a member signed in on the
  team site (visitor sign-in, with the email they use on Simple Hack), who gets owner rights for
  storage data only, as in D1, and only while the team may still change its site; after the
  deadline, or once they leave the team, they are an ordinary visitor there. On an event's custom
  website it is the organisers: their organiser routes and `hack_event_storage_*` tools, and an
  organiser signed in on the event website until the event ends. The same limits as D1 hold:
  storage data only, never `nobody`, never from a framed page or a preview, and pages a team
  member or organiser opens while signed in cannot be framed by another origin (sibling team sites
  share one registrable domain). Storage visitor emails, passcodes and named viewers stay off on
  Hack. Reason: owner decision 2026-10-10, after the presets were verified on Simple Host.

- **2026-10-10. Simple Host's landing is a 25-second click-to-play film narrated by the owner.**
  The top of `/` is one video: the owner's voice, captions burned in, a phone cut (390 px
  layout at 2x) below 700 px and a 1280 x 720 cut above. Nothing plays, moves or downloads
  until the visitor clicks; that click plays it with sound, with no separate sound step. It
  plays once, never loops, and ends on a card with Get started and Watch again. Controls are
  play/pause, a progress bar and mute. The files are served by the app itself (`/film/`, Range
  requests, H.264 MP4 with a VP9 WebM fallback), so no visitor request leaves simple-host.app.
  Below the film: Get started, Your sites, How it works and the self-host links. This replaces
  the 12-scene hand-drawn film and its returning-visitor home screen (2026-10-05 decision).
  Reason: the owner approved the narrated film and wants visitors to choose when sound plays.

- **2026-10-10. The Simple Hack film is a 33-second pitch that plays by itself, in light only.**
  The landing film at `/` in hosted events mode works like a video: play/pause, restart, a
  draggable progress bar, and skip. It never starts by itself: it waits on its first scene
  behind a "play with sound" button, and that click starts the picture and the narration
  together (a visitor can mute first). A tap pauses it, and it plays once and stops. Eight scenes sell the idea
  directly: fresh ideas from your people; add the connector to your favorite AI; tell it about
  your event and it sets everything up; share the link; teams build with their own AI and
  submit from it; judges score from anywhere and the best idea wins; no more signup sheets,
  spreadsheets, or midnight chats; start yours today. The bad-weekend story, "no coding
  needed", and "half of them can't code" are gone: the owner wants the pitch first and found
  them negative or slow. The narration is the owner's own voice, cloned once on ElevenLabs
  and served as one audio file, so no visitor request reaches a speech service; each line
  plays at natural speed and scenes last as long as their line. Scene 2 shows the ChatGPT
  "add Simple Hack as an app" step with `https://simple-hack.app/mcp`. The landing page,
  header and footer included, is light only whatever the visitor's theme setting; every
  other page keeps the 2026-09-28 site-wide setting. Simple Host's film is a separate
  decision and is unchanged here. Owner decisions 2026-10-09 and 2026-10-10.

- **2026-10-13. Simple Hack's canonical landing is a video page.** At simple-hack.app,
  `/` is a normal scrolling page with the 33-second film in a player box at the top,
  then the headline, Create event, Your events, and Watch how it works. A poster waits
  for a click before the video downloads and plays with sound. The player has a phone
  cut below 700 px, a 1280 cut above, play/pause, seek, mute, and an end card with
  Create event and Watch again. The page stays light through CSS alone. Self-hosted
  Simple Hack keeps the drawn film because it can show the instance's own address.
  Reason: the drawn film overlapped on phones, the skip link covered the picture,
  and scrolling went backwards through scenes instead of down the page. A rendered
  video looks the same everywhere and uses the same file as the YouTube upload.

- **2026-10-10. Three role films at `/watch`, and a standing demo anyone can try.**
  `/watch` on simple-hack.app shows three 30-second films, one each for the organizer, the
  judge, and the participant, all in second person ("say you're judging a college hackathon")
  and narrated by the owner, with no invented people or testimonials: made-up characters read
  as fake. Each film uses the landing film's ink style, waits for a click, plays once with
  sound, and sits above three lines on what you saw and a "try it yourself" box with
  prompts to paste into ChatGPT. The organizer prompt creates and later deletes a test event.
  Judges and participants need an event, so Simple Hack runs a standing demo hackathon under
  the admin account: `/demo/join` and `/demo/judge` redirect to its current links, and
  `GET /v1/hack/demo` serves them to the page. Used event names stay reserved, so a weekly
  job (`deploy/prod/hack-demo-reset.sh`, Mondays 00:00 UTC) retires the demo and opens a
  fresh one under a dated name; the lookup takes the newest open demo organised by the admin,
  so nobody else can claim a demo name and capture the links. Self-hosted installs serve the
  page and answer 404 for the demo links. The same films export to MP4 for YouTube. Reason:
  the owner asked for one short film per role, each ending in something to try. Owner decisions
  2026-10-10.

- **2026-10-10. Named viewers: who can open a site.** Reverses the non-goal "no per-person
  viewer list and no viewing sign-in". An owner may open a whole site only to people named by
  email; each signs in with visitor sign-in (an emailed code or Google) on the site's own
  address, and everyone else sees a sign-in page or a plain "This site is private" page with
  Switch account and Sign out. Every address of the site and its saved data follow it; the list
  is read on every request, so a removed person is out at once; the owner always gets in.
  A site has named viewers or a passcode, never both (the simplest safe rule). Emails are matched
  exactly after trimming and lower-casing; at most `SITE_VIEWERS_MAX` (50) per site. The words
  and tool names follow Enterprise ("named viewers", "who can open the site", `set_site_access`,
  `grant_site_viewer`), implemented on visitor sign-in rather than company identity. Hosted and
  small box; not Simple Hack or Enterprise. In the same change the owner gets an owner-only
  lookup from a record's visitor_id to that person's email, never stored in the site's data.
  Reason: the owner asked for family and group sites only certain people can open, and for owners
  to see who sent each record (owner request 2026-10-10).

- **2026-10-10. Two sign-ins, one rule; one storage path for new sites.** Account sign-in (`/v1/auth*`) is for Simple Host account owners and their agents and answers only on the app's own address; a site's visitors always use visitor sign-in on the site's own address through `auth.js`, and a page never holds an API key. The connector offers only storage resources for saving (the 19 state, collection and kinds tools are gone), says which tool is for which job, and hands out the exact page code for visitor sign-in plus each person's records (`get_page_recipe`). The deprecated state, collection and kinds routes keep working for existing sites; every surface marks them existing-sites-only, and whether to turn them off is a separate decision (2026-10-13). Reason: a free ChatGPT account using the connector alone built a shop that signed shoppers in with the account API, stored an account key in the browser, and posted orders to the deprecated collections API, because the connector's instructions still taught the kinds and never mentioned storage resources or the two sign-ins.

- **2026-10-21. Named viewers are managed from the dashboard; per-site visitor
  sign-in stays separate on purpose.** Replaced 2026-11-12: the dropped one-sign-in-across-sites idea was adopted on 2026-10-29 (SIM-338, "One sign-in across sites"); the dashboard part stands. The owner app's Your sites, Manage, "Who
  can open" dialog is a first-class way to run named viewers, not just a thing
  the connector sets up: it shows whether each named person has actually signed
  in yet (not just when they were named), always shows the viewer limit, and
  Remove asks first, naming the email. A companion idea — one sign-in that
  carries across a person's private sites and custom domains, so a visitor
  taps once instead of signing in to each site — was considered and dropped:
  each site's visitor sign-in stays exactly as it is, separate and
  independent, because that is the safer default (a session leak or bug on
  one site cannot reach another) and nobody asked for the convenience to cost
  that. Reason: owner request 2026-10-21, "stop visitors having to sign in on
  every site" was explicitly narrowed, in the same conversation, to "DROPPED
  ... per-site visitor sign-in stays exactly as it is."

- **2026-10-09. Each product lists only its public API.** Owner decision: Simple Host’s reference is for account holders and their agents; Simple Hack’s reference is for events, teams and their websites. One shared contract marks public-host, public-hack and internal operations. Public references exclude operator APIs. Existing routes and clients remain unchanged; deprecated Host saved data is grouped last.

- **2026-10-09. Claude setup links directly to the add-connector dialog.** Name the connector, paste its MCP address, add, sign in, and Allow. The owner confirms Simple Host and its plugins have been submitted to the ChatGPT and Claude directories and are under review. Simple Hack’s submission kit still records unsubmitted drafts; do not claim submission or approval for it.

- **2026-10-09. ChatGPT setup uses Plugins.** The owner verified the live UI: Plugins → Add → Add custom MCP server, then a name, MCP address, save, browser sign-in, and Allow. Link directly to https://chatgpt.com/plugins. Both Get started accordions offer Add custom MCP server first, then Upload plugin archive with the full plugin ZIP and skills. Use these steps on all setup surfaces; in a chat, pick it from the + menu, or just ask.

- **2026-10-09. Pause simple-host.site; simple-host.app is the only address.** Replaced 2026-11-22 for new accounts (one-level addresses on simple-host.site); existing accounts stay on simple-host.app as below.
  Owner decision: “Ignore simple-host.site for now and turn that off. Move back to
  simple-host.app. We'll talk about it a month from now.” Revisit about 2026-11-09.
  Turn SITE_BASE_MOVE off, retain SITE_BASE_DOMAIN only to 301 old links back to
  the same labels, path and query on simple-host.app. Hand out only .app addresses.
  Leave the .site certificate issuer path/timer disabled and existing certificates
  on disk to expire naturally; do not revoke them. Supersedes the 2026-09-28 move.

- **2026-10-10. KV and SQLite get 10 MB per website on Simple Host.** The pooled KV/SQLite allowance rises from 1,000,000 to 10,000,000 bytes (`SITE_STORAGE_MAX_BYTES`), matching the separate 10 MB for files, because tables and key-value data were the tighter limit for ordinary forms and lists. Simple Hack keeps its 1,000,000-byte pool across all three kinds. The per-upload file cap stays at 1,000,000 bytes.

- **2026-10-10. The public API reference no longer lists the older saved data.** State, collections and the declared kinds are no longer offered by the connector or the skills, so the API page, the served OpenAPI and `llms.txt` leave them out, with one line saying they still work for sites that already use them. The routes keep working for existing sites (chhotabreak's trip sites and a few others); their phase-out is a separate decision due 2026-10-13.

- **2026-10-10. The Simple Host logo reads "simple-host", like the domain.** A dash in the soft ink replaces the dot between coral "simple" and teal "host". Simple Hack keeps "simple·hack".

- **2026-10-13. Custom connectors work on the free plans of Claude, ChatGPT, and Grok.** The owner confirmed it; Get started and the feature map no longer say ChatGPT or Grok needs a paid plan.

- **2026-10-13. Claude lists Simple Host and Simple Hack in its own connector and plugin directories.** The owner confirmed it with screenshots: Settings → Connectors → Browse connectors finds and connects both by name, and the Simple Host plugin appears under "From Anthropic & Partners" in Claude's plugin directory. Supersedes the 2026-10-09 decision below: every Claude setup surface now points at the directory first, with the custom connector address kept only as a one-line fallback for organisations that block it, and only on the Get started pages; Enterprise and self-hosted copies, which are not in the directory, keep full custom-connector steps. Simple Hack's status in Claude's plugin directory specifically is not confirmed; only its connector listing is.

- **2026-10-14. Unlisted sites are kept out of search engines.** Replaced 2026-11-12 (see below). An unlisted site is hidden from the owner's showcase page, and from search engines unless the site has its own domain or name; anyone with the link can still open it. Every response on every address of an unlisted site with no own address carries `X-Robots-Tag: noindex, nofollow`, and its own host's `/robots.txt` says `Disallow: /` unless the site ships its own robots.txt, which the owner chose and so wins (the header still applies). Public sites are unchanged. Reason: unlisting only removed a site from the showcase, so a search engine that found the link indexed it anyway, which is not what an owner means by unlisted. Exemption (owner, 2026-10-14, option 2 of 3): an unlisted site with a proven custom domain, an address-family address, or a claimed free name stays indexable on all its addresses. Reason: unlisted is the default for new sites (408 of 443 live sites), so noindexing every one would have deindexed real businesses that never touched the switch, and connecting a domain or name is a clear sign the owner wants the site found. Applies to Simple Hack team sites, which share the same visibility switch. Enterprise has no unlisted listing (its index is sign-in only), so nothing to port.

- **2026-10-14. The Simple Host plugin, not the connector alone, is the recommended Claude path.** It installs the connector and the skills in one step, so Claude follows Simple Host's own instructions instead of improvising from the connector's shorter server instructions. `install.html`'s Claude row leads with the plugin (Customize → Plugins → Discover), then the connector-only directory path, then the custom-connector address as the one fallback. The coding-agents row leads with the Claude Code plugin command (`claude plugin marketplace add vineetu/simple-host && claude plugin install simple-host@simple-host`; the earlier `--marketplace` form was refused by Claude Code 2.1, corrected 2026-10-14) for Claude Code users, ahead of `npx skills add` for other agents. Simple Hack keeps the connector-only path until its own plugin listing is confirmed (`jobs/hack-plugin-live.patch.md` has the change ready).
- **2026-10-14 (retired 2026-11-18). A WordPress site moves from the owner's own export, through a chat app, with no AI on the server.** The connector's `create_import_link` gives a one-time upload page; the owner drops the export WordPress gives them (WordPress.com: Tools > Export), and a deterministic converter (`host/wpimport`) builds the static site at the same addresses. It reports the dynamic parts it found, and the chat switches each on with a storage preset: contact form to inbox, comments and guestbook to the comments preset with the spam check (approve first when the old site moderated), forum to a signed-in discussion (wall), search built in, hit counter to Simple Host's visitor numbers, subscribe to an inbox list; checkout is not supported, so shops get payment links. Why: the owner, "He owns this website, he owns everything, he can just export it"; a real friend's move needed Claude Code and a crawl, which a person with only a free chat app cannot do, and crawling someone's site is the wrong tool when they can export it. No metered AI in the product, so the conversion is rules, not a model. Not on Simple Hack (team sites are new builds); Enterprise: gap recorded in PARITY.md. `update_site` gained `keep_other_files` at the same time, because an imported site is too large to resend whole from a chat.
- **2026-10-20. One sign-in card everywhere.** Every sign-in and sign-up (Simple Host, the connector consent page, visitor sign-in on sites, Simple Hack sign-in, join, judge and co-organiser links, company sign-in, self-hosted copies) uses one shared card (`signin.js`) with one wording: Continue with Google first (Google's branded button), the company button where set, "or", Email, and one Continue that signs in or creates the account; then one code box that signs in at six digits, a 30-second resend, and plain errors from one table shared by server and page. The private-site and passcode gates are restyled to match. Open Gmail shows only for @gmail.com and @googlemail.com addresses and opens in a new tab. Visitor sign-in keeps "Sign-in by Simple Host" and "The site owner sees the email you sign in with". The emailed link stays as a second way; passkeys come later. Code lifetime, tries, rate limits, the country block and EMAIL_SIGNIN=off are unchanged. Why: five copies said four different things, and people did not know whether they were signing in or signing up; the owner approved the mockups (SIM-109).
- **2026-10-18 (retired 2026-11-18). Squarespace moves use the same importer.** Squarespace's own export is a WordPress-format file, so the import page takes it and the report names Squarespace. Photos and uploaded files are copied from Squarespace while the site is live (there is no photo download), the menu is read from the old address, and the look is the built-in theme, because Squarespace's stylesheets only fit Squarespace's own page code. Pages Squarespace leaves out of its export (store, events, portfolio, more than one blog) are named in the report, not crawled. Why: the owner asked for real-world tests before posting about moves, and Squarespace is the next most common host people leave; a crawler of their published site is the alternative for what the export omits and waits for the owner.

- **2026-10-13. One connector tool per passcode operation, and hints that match what a tool does.** The site passcode is four tools (`get_site_passcode`, `set_site_passcode`, `remove_site_passcode`, `sign_out_site_visitors`), not one tool with an `action`; `set_bio` is destructive because the old bio is not kept; `revoke_site_viewer` and `sign_out_site_visitors` are destructive because access or every visitor's unlock ends at once and comes back only when the owner acts again (OpenAI's second scan). Reason: OpenAI's tool scan reads each tool's hints on their own, and one tool doing four things cannot carry honest ones. Simple Hack's shared website tools carry the same hints as Host's (pinned by a test), and Enterprise's `set_bio` and `revoke_site_viewer` carry the same hints as Host's; Enterprise has no passcode.

- **2026-10-09. In-app AI create, transcription, Ask and the setup assistant were removed.** Sites are built only through people’s own AI apps and agents; Simple Host publishes and manages them. Reason: 4 sites used in-app create in the last two weeks, versus about 130 built with people’s own AI apps. Existing sites are unaffected.

- **2026-10-09. Transcription, Ask, and the setup assistant and check removed.**
  Replaced 2026-11-12: AI create is removed too (the other 2026-10-09 entry); the code has no AI-create route or sidecar call, so the sentence below that it continues is wrong.
  Owner decision: these are no longer used. Remove their routes, page controls,
  settings and documentation. The setup helper's questions, client-side validation,
  generated settings and install commands remain. AI create and its status route
  continue through the Grok sidecar; its input is typed or attached. Simple Host
  no longer calls the speech service; other services on the box are untouched.


- **2026-10-08. Each person's records is one general storage pattern.**
  Rename “shop with orders”; shop orders are its first worked example, not its
  scope. People add records, each sees only their own status and history, and
  the owner sees and updates all. Use domain-specific tables with the same
  add-only writes, own reads, status column and linked change rows for RSVPs,
  bookings, applications, support, assignments, revisitable surveys and waitlists.
  Wording only; hosted / small box only. Simple Hack and Enterprise stay unchanged.

- **2026-10-05. Orders keep their history.** Keep customer writes add-only.
  Customers customise orders by appending linked change requests, notes,
  cancellation requests or new quantities; the owner sees everything and sets
  status/stage. Declared SQLite foreign keys in own-read databases check the
  referenced customer's identity inside the insert transaction. Server-stamp
  visitor `created_at` and ignore client identity/timestamps. Pages do two reads
  for orders and history; do not add `include=`. This storage design is hosted /
  small box only, not Enterprise, and is intentionally different from Simple
  Hack. Parity checks must not alert on this deliberate difference.

- **2026-10-05. Organisers can delete a Simple Hack event at any stage.**
  Put a destructive option at the bottom of Settings, requiring its address
  name. Reuse team-site removal and the holding-account delete path; no new
  event recovery system or mass email. Keep used names reserved to prevent
  impersonation; events nobody joined still free their names. The connector
  and run-hackathon skill always ask the person before deleting. Reason: the
  owner wants to remove a particular event from the website.

- **2026-10-05. Storage follows the shop story.** Visitors add orders, each
  signed-in person reads only their own, and the owner reads all and updates
  stages. Visitors never send SQL on add/own databases: fixed server-built row
  routes enforce the boundary. Keep old full-write policies. Give Host files
  10 MB per website separately from the 1,000,000-byte KV/SQLite pool; preserve
  Hack’s current pool. Both security reviews completed; hosted shop and gallery
  verified 2026-10-06.


- **2026-10-05. Keep fewer website copies and bound new file use.** Hosted Simple
  Host keeps 4 versions; only chhotabreak, vineetu and jot-transcribe may set
  their count, with an account default of 10. New websites from this deploy
  get a 200 MB whole-file allowance, and every account gets 1 GB, checked
  after pruning on every deploy. The three exception accounts get 2000 MB
  per site and 10000 MB per account. Grandfather older sites out of the
  site-total cap; never remove live files or Recently deleted sites in the
  one-time version cleanup. Backend data keeps its own limits. Leave new
  caps unset for Simple Hack and self-hosters. Reason: old full-copy versions
  used almost all of 4.6 GB of website files, and the owner wants space back.


- **2026-10-05. Simple Host’s film landing and blue ink theme.** (Landing replaced
  2026-10-10 by the click-to-play film; the ink theme stands.) The approved
  12-scene Simple Host film becomes `/`: first visits play the story; returning
  visitors see Get started, Your sites, How it works and replay. Preserve its
  artwork, copy, tap/swipe/key/wheel navigation, scene links, Back and reduced
  motion. Keep the letter-by-letter intro, timing and two-colour logo; give
  transformed letters ink room and release completed step animations for Safari.
  All app pages use the film’s teal/blue inks and navy night paper, with local
  handwriting for headings/controls, readable body/form/table text, tabular
  numbers, 44 px controls and the existing shared OS theme override. Pick your
  AI and FAQ use native accordions; AI rows are exclusive and deep-linked.
  Published user pages and Simple Hack’s red/teal look keep their own styles.
  Small-box installs receive the shared pages on their next release. Enterprise’s
  separate application is excluded. This supersedes the earlier statements that
  Simple Host’s presentation and install page stay unchanged. Reason: owner’s
  approved preview and request to switch Simple Host similarly to Simple Hack.

- **2026-10-05. Home-page parity across installable editions.** Carry phases
  1–3 (home choice, live showcase feed, pins/order/bio) into small-box installs
  and Enterprise, and update every product/help/installer surface. Small-box
  path showcases open the existing site URL; Enterprise follows OIDC, existing
  access checks and site origins. Enterprise has no custom domains or short
  names (owner decision 2026-09-29). The whole-space custom-domain phase did
  not ship and stays out of this release. Simple Hack has no personal sites.


- **2026-10-05. Your home page.** Every account's own address is its showcase by
  default, or any site it chooses. People create whatever they want and share the
  links they like. A selected home follows rename and falls back to the showcase
  when unavailable; deletion clears it. Its normal site address remains available.
  Sign-in and data on the person origin cover the selected site only; the owner app
  remains on simple-host.app. A live showcase feed and pin/order/bio let people curate their projects. An own
  domain for the whole space is allowed only if existing issuer/proxy automation
  supports it; stop rather than improvise infrastructure. Hosted events are excluded.


- **2026-10-04. Hackathons, now for everyone.** Keep the word hackathon. The best idea
  wins, not the best coder: participants describe their idea and their AI builds the team
  site. Audience includes non-technical people, college students who know tech, product
  managers and leaders who want their people to compete with ideas. The organiser chooses
  the platform because anyone can take part. The film shows this building moment in
  step 3, judges in step 4, and Free in the opening and closing subs.


- **2026-10-03. Simple Hack website storage is only KV, SQLite and files.**
  Remove the old state, collection and declared-data HTTP and MCP surfaces from
  hosted Simple Hack, even though existing clients break. Legacy Hack requests
  return 410 `legacy_storage_removed`; hide those tools from Hack discovery.
  Preserve stored legacy rows for operator recovery rather than deleting data.
  The 1,000,000-byte allowance pools only KV, SQLite and file resources,
  separate from deployed assets and retained versions. Resource policies cover
  the whole resource: `signed-in` does not isolate visitor rows (superseded
  2026-10-10: Hack uses storage access presets, where `own` does). Event signup
  and management remain on the trusted Simple Hack apex. On Simple Host, the
  old APIs keep their existing behavior and privacy for existing sites, but
  are deprecated and should not be offered for new builds. This decision
  supersedes the 2026-10-02 Hack compatibility language below.


- **2026-10-02. Give each website 1,000,000 bytes of new storage by default.**
  This is one decimal-megabyte allowance pooled across its new KV, SQLite and
  raw-file resources, with an owner-only used/remaining/limit report and a
  per-type breakdown. Existing deployed assets and legacy saved data retain
  their separate limits and data. A self-hosted instance may configure the
  new allowance. Generated phone-photo upload pages should resize and
  compress images in the browser before sending them; the raw-file API still
  preserves the bytes it receives. This supersedes the briefly considered
  half-megabyte default.

- **2026-10-02. Apply site storage primitives to hosted Simple Hack too.**
  Team sites use their current team credential, team-only scope and deadline
  checks; organiser custom event websites use a current organiser route mapped
  to the event website site ID. Both retain their own 1,000,000-byte site pool
  and visitor-origin resource policies. The older declared-data API and
  Enterprise replica/S3 deferral remain unchanged. Reason: the owner wants
  feature parity across both hosted services.

- **2026-10-02. Offer three site storage primitives: key–value pairs, per-site
  SQLite, and raw files.** Agents choose keys, tables, and file layouts rather
  than a prescribed collection kind. Each owner-created resource has separate
  read and write access: anyone, signed-in visitors, or owner; the default is
  owner-only. Anyone really includes anonymous writes when the owner chooses
  it. A resource may inherit the site's existing passcode gate or explicitly
  opt out; an unlocked visitor follows the resource policy, while authorized
  owner tooling bypasses the passcode. The 2026-08-14 signed-in-write decision
  still applies to existing state and collection APIs and their existing
  privacy rules; it does not constrain these new opt-in resources. Existing
  data is never silently moved or made public. This replaces the earlier
  no-schema/no-query non-goal only for per-site SQLite, not with a general
  server-code runtime. Reason: the owner wants agents to choose structures and
  behavior freely while the site owner controls who may read and write.

- **2026-10-02. An event organiser can also judge.** Keep their organiser membership
  and let them use the same judging queue, assignments, conflicts and score locks as judges.
  Reason: the owner wants to organise and score from one account without separate roles or accounts.

- **2026-08-14. Every state/collection write requires a signed-in visitor.** Not per-site opt-in.
  Reason: writes should cost an identity without giving pages an API key. `docs/history/SPEC.md` is the
  historical design; later entries here override it.
- **2026-08-23. AI create uses Grok only, via the local CLIProxy sidecar.** Replaced 2026-11-12: AI create was removed on 2026-10-09; no AI-create route remains. No fallbacks. Reason:
  no metered third-party AI keys, no silent provider switches.
- **2026-09-05. Enforcement flipped globally (`WRITE_AUTH_MODE=on`).** Reason: the rule is only
  true if it holds everywhere; log mode let agents build saves that would silently break later.
- **2026-09-05. Google is the only sign-in provider for now.** GitHub stays wired in code but
  unconfigured. Reason: good enough; one button is simpler for visitors and for the skill.
- **2026-09-05. Pages may ask who is signed in.** `GET /v1/sites/{site}/me` added, overriding
  SPEC §1.5's earlier rejection of a session endpoint. Reason: a page must be able to show a
  sign-in button before the visitor types, not discover the need on the first failed save.
- **2026-09-05. A hosted helper script, `https://simple-host.app/auth.js`, is the documented
  way to save.** Reason: the skill can then state one rule (include the script, call
  `SH.requireSignIn()` before saving) instead of every agent re-implementing thirty lines.
- **2026-09-05. Skills teach sign-in as a precondition, not as a 401 branch.** Reason: an agent
  that only handles the error builds a form that looks fine in testing and fails for visitors.
- **2026-09-05. One account model; visitors are not a separate class.** Any account's API key
  writes to any site (accepted as that account's write; superseded 2026-09-26: only its own sites; the store records no actor, only the
  server log does), and a page can sign a visitor in by emailed code as well as Google, creating the account if it does not exist. Reason: "keep it simple";
  an agent saving on behalf of a person gets their key through the same email-code flow the
  dashboard already uses, and there is only one kind of identity to reason about.
- **2026-09-05. Email sign-in codes are bound to a purpose and, for hosted pages, to one site.**
  A visitor code cannot be redeemed at the dashboard for an API key or on another site. Reason:
  review found the opposite let a phished guestbook code become a full account credential.
- **2026-09-05. Visitor sign-in only on a custom domain.** On the shared host all sites are one
  origin, so a sign-in there can never be private to one site. Reason: "if you want safe writes
  you need a domain" is one sentence everyone can understand. Superseded 2026-09-25: a person's
  own address counts as the site's own origin (see "Per-person subdomains"); since 2026-09-26
  every site's own address is (see "Per-site subdomains").
- **2026-09-06. Shared host: anyone can read and write.** Page saves there need no sign-in and
  no key; it is a public scratchpad guarded by rate limits and size caps. Reason: keep the
  shared host simple and useful; sign-in remains a feature you get by connecting a domain.
  Reversed for simple-host.app on 2026-09-24 (built 2026-09-26); still holds on event and
  self-hosted instances, where the shared host is where pages live (`PERSON_HOSTS=off`).
- **2026-09-05. Widgets and starter templates removed.** Reason: unused, stale, and every extra
  surface is another place the story can drift.
- **2026-09-05. Say "Google sign-in", never "Google only".** More providers may come; GitHub stays
  wired but unconfigured and is not advertised.
- **2026-09-05. Keep the story simple.** No "attributable writes" claim (nothing records an
  author; superseded 2026-09-27: every write records its author, shown only to the owner), no personal-data rules in the docs; one sentence that sites and their data are public.
- **2026-09-06. A site with a domain lives only there.** Its shared-host page URL 302s to the
  domain (same path), and its shared-host API takes no writes at all, key or not; agents use the
  apex or the domain. Reads stay public. Disconnecting the domain reverses both at once and
  strands links people saved to the domain; the owner accepts that. Reason: one address, one
  place to save, one place to sign in, and no back door around per-person writes.
  Amended 2026-09-29 (address families): one home address, several addresses. A site's main
  address is its custom domain (or free name), else its most specific canonical family address,
  else its own address. Saves and sign-in happen on the main address and on its family
  addresses; the site's own address redirects to the main one; every family address keeps
  working (a site with a domain of its own redirects from them to it).
- **2026-09-06. A domain binding is provisional until DNS proves it.** Unproven bindings can be
  taken over by another site and expire after 24 hours; only a verified binding is exclusive.
  Refined 2026-09-27: the proof is a TXT ownership record, and a binding past it cannot be taken
  over either.
  Reason: a name could otherwise be squatted forever by binding it without owning it.
- **2026-09-06. The connect-domain skill must carry registrar-specific help** for at least Vercel,
  GoDaddy and Porkbun, including the API call an agent can make with the user's credentials.
  Reason: the DNS record is the one step a human has to do, and it is where people get stuck.

- **2026-09-11. simple-hack.app is an organiser's page with one call to action.** Reversed 2026-09-30 (see "simple-hack.app is a hosted hackathon platform"). Audience is the
  organiser alone; the action is pasting the organiser prompt. Reason: the page had been edited
  for a day without anyone able to say what it was for, so every note about it produced a repair
  to a sentence rather than a decision about whether the sentence belonged. A capacity
  calculator, an account ceiling and a paragraph of file-size statistics all reached the live
  site that way. See "The hackathon product, and the page that sells it" above.
- **2026-09-24. The paste-back flow is removed.** Asking ChatGPT, Claude or Gemini in a browser
  to return a JSON blob and pasting it back into the page is no longer a way to build a site.
  The primary way to build is the person's own AI app — ChatGPT, Claude, Grok, Claude Code,
  Codex — with the Simple Host skill installed; the in-app AI is secondary. Reason: a newcomer was being asked to choose between three routes before they knew
  what any of them meant, and the third one asked non-technical people to handle JSON. The
  pages and the in-app AI's instructions (`generate.go`) point at
  it today and change with the rebuild. Done 2026-09-24 (Get started rebuilt, flow removed).
- **2026-09-24. The main way anyone uses Simple Host is a skill in their own AI app** (ChatGPT,
  Claude, Grok, Claude Code, Codex, and the like). Pages, onboarding and support are designed
  around getting the skill into that app, not around the in-app builder. Open problem, to fix:
  in chat apps the skill has no lasting sign-in, so every new chat asks for an email and a code.
  A sign-in that persists (the plugin/connector route) is required for this path to feel
  seamless. Solved 2026-09-24 by the connector (next entry); coding agents keep their key.
- **2026-09-24. In AI chat apps, you sign in once and stay signed in.** Simple Host becomes a
  connector: a remote MCP endpoint behind OAuth, reusing the normal sign-in page (Google or an
  emailed code). The person adds it once in their AI app, signs in once in a browser window,
  and every later chat is already signed in. The skill stays as the know-how; the connector
  carries identity and actions. Reason: asking for an email and a code in every new chat is the
  biggest friction on the main path. Coding agents (Claude Code, Codex) already persist the key
  in a config file and keep working as they do. Order: after the page overhaul, before the Get
  started rebuild, so Get started ends with "add the connector". Port the MCP adapter from the
  enterprise repo (`host/mcp`); the OAuth server is new and gets a security review.
  Built 2026-09-24 (`https://simple-host.app/mcp`).
- **2026-09-24. No per-person subdomains.** Reversed 2026-09-25 (see "Per-person subdomains").
  Sites stay at `sites.simple-host.app/<handle>/<site>`.
  A person who wants their own origin brings their own domain; a Simple Host subdomain can be
  given on request but is not offered or advertised. Consequence: on the shared host, what a
  page saves stays readable by anyone, so anything private (an RSVP list, survey answers,
  orders) needs the site on its own domain. Reason: owner's call — keep the shared host as is.
  Partly superseded 2026-09-24: sites may now claim a free `<name>.simple-host.app` address
  themselves (see "Free <name>.simple-host.app addresses" below).
- **2026-09-24. Shared address: anyone can view, only signed-in people can save.** Rewritten
  2026-09-25: sites now live on their owner's address, where every page save already needs a
  signed-in visitor; this entry now only governs the old shared address while it still serves.
  Reverses
  2026-09-06 ("anyone can read and write"). On `sites.simple-host.app`, reading a site and its
  data stays open; every save from a page (state and collections: comments, RSVPs, votes)
  requires a visitor signed in with Google or an emailed code; the owner's agent saves with its
  key or the connector as before. Accepted limit: all sites share one origin, so a hostile site
  there could save something in a signed-in visitor's name; it cannot read anything private
  because nothing there is private. Sites on their own domain keep full protection. Reason: stop
  anonymous spam and tie every write to a real account. **Built 2026-09-26.** Pages there now
  302 to the person address, so sign-in is not offered on the shared host at all: a write there
  needs the owner's key or the connector, and anything else gets 401 `visitor_auth_required`.
  Applies only with `PERSON_HOSTS=canonical`; event and self-hosted instances keep 2026-09-06.
- **2026-09-24. Private collections on a site's own domain.** Rewritten 2026-09-25: "own domain"
  now includes the owner's own address (since 2026-09-26, the site's own address), so any site
  can have private lists without a domain.
  The owner can mark a collection
  private: only signed-in visitors on the site's own domain submit (the server stamps their
  verified email), and only the owner reads it (key, connector, CSV, dashboard, or signed in on
  the domain); everyone else gets 404, and the shared host refuses them. Reverses the non-goal
  "Sign-in gates writing, nothing gates reading" for private collections on the site's own
  domain. The Simple Host operator can also read them, for moderation. The owner (and the
  operator) can edit or delete items in a private list; public lists stay append-only. Owner
  request. Reason: orders, RSVPs and surveys need owner-only reads. The append-only part is
  reversed for the owner on 2026-09-27 (see that decision below).
- **2026-09-24. Free <name>.simple-host.app addresses.** Rewritten 2026-09-25: still offered and
  unchanged, but no longer needed for sign-in or privacy (the site's own address gives both); it is
  a shorter address of the site's own, and it shares one namespace with handles. A site may self-serve a free
  `<name>.simple-host.app` address: first come, first served, verified at once, reserved names
  refused; it behaves exactly like a custom domain. Replaces "a Simple Host subdomain can be
  given on request but is not offered or advertised" for sites that need privacy; the skills
  offer it first when a site collects anything personal.
- **2026-09-25. Per-person subdomains.** Reverses "2026-09-24. No per-person subdomains". Every
  account's handle is its own address: `https://<handle>.simple-host.app/` lists the person's
  public sites, and each site lives at `https://<handle>.simple-host.app/<site>/` — the address
  every tool, page and skill hands out. All existing sites moved automatically. Old
  `sites.simple-host.app/<handle>/<site>/` links keep working (they redirect: the nginx step
  shipped 2026-09-25 16:26 UTC); claimed `<name>.simple-host.app` addresses and custom domains are
  unchanged, and a site with one of those lives there (its person-address URL redirects to it).
  The person address is that person's own origin, so visitors sign in there, every page save
  there needs a signed-in visitor, and private collections work there. Handles, claimed names,
  reserved names and retired per-name hostnames are one first-come namespace, checked both ways.
  The operator account's handle `admin` became `simple-host-team` (old links keep resolving
  through an alias); no other handle changed. Accepted cost: what a page kept in the browser
  (localStorage) starts empty at the new address; server-saved data moves with the site. Event
  and self-hosted instances keep the path model (`PERSON_HOSTS=off`). simple-host.app goes to the
  Public Suffix List so person addresses become separate sites to browsers too. Reason: owner's
  call — every person gets an address of their own, and sign-in and privacy stop needing a domain.
  Partly superseded 2026-09-26: sites no longer live at `<handle>.simple-host.app/<site>/` (that
  form now redirects) and a sign-in no longer covers all of a person's sites (see "Per-site
  subdomains"); the person page, the namespace and the rest stand.
- **2026-09-26. Per-site subdomains.** Every site lives at `https://<site>.<handle>.simple-host.app/`,
  its own browser origin, served at the host root. The person page stays at
  `https://<handle>.simple-host.app/`. Old `<handle>.simple-host.app/<site>/` and
  `sites.simple-host.app/<handle>/<site>/` links redirect there (302, path and query kept).
  Claimed `<name>.simple-host.app` addresses and custom domains are unchanged. Each person gets a
  `*.<handle>.simple-host.app` certificate issued automatically; until it exists their sites keep
  the person-path address, and every tool hands out whichever address is live. Sign-in is now per
  site: a visitor signs in on the site's host and that covers that site only. What a page kept in
  the browser starts empty at the new address; server-saved data moves with the site. Event and
  self-hosted instances keep their current model (`SITE_HOSTS=off`). Reason: an origin of its own
  for every site, and nicer addresses. Owner approved 2026-09-26. Built and live 2026-09-26
  (`SITE_HOSTS=canonical`). Certificates are capped at 40 new per week and 12 per day (Let's
  Encrypt counts every `*.simple-host.app` certificate against one limit); the Public Suffix
  List entry, still planned, would lift that cap as well as separating sites for browsers.
- **2026-09-26. API keys are stored only as hashes.** Each sign-in (email code or Google) issues
  a new key and shows it once; keys from earlier sign-ins keep working until the person rotates,
  which replaces them all and disconnects connected apps. A lost key cannot be shown again: sign
  in again for a new one. Reason: a leaked database must not hand out working keys.
- **2026-09-26. Visitor Google sign-in starts on the site's own address.** It sets a
  short-lived cookie there, and the final step signs in only the browser holding it. Reason: a
  sign-in finished in someone else's browser must not sign a visitor in as them (login CSRF).
  Email-code sign-in already had no cross-browser step.
- **2026-09-26. A key writes only its own account's sites.** State and collection writes with an
  API key, a connector token or the MCP server need the key's account to own the site (or be the
  platform admin); any other key gets the 404 of a missing site. Signed-in visitors on the
  site's own address are unchanged. Supersedes the "any account's key writes to any site" part
  of 2026-09-05. Reason: signup is free and the Origin gate stops only browsers, so any stranger
  with a script could overwrite or wipe every site's saved data (state-storage review).
- **2026-09-27. Keys are managed one at a time, and Sign out ends the key.** Every key has a
  name (where it came from, or typed), its last 4 characters and last-used; the owner lists,
  mints and revokes keys from the Keys panel, and Sign out deletes the key the browser held.
  Rotate stays as "Sign out everywhere". New keys start `shk_`. The organiser can replace a
  participant's keys with one new key. Refines 2026-09-26 ("keep working until the person
  rotates"). Reason: one leaked key should not force cutting off every agent and app, and a
  signed-out browser must not leave a live key behind. Owner approved 2026-09-27 (completeness plan).
- **2026-09-27. Deploy-only keys, and keys expire when unused.** A key can be minted "deploy
  only" (create, update, roll back and list sites, preview links; nothing else, one route table in
  `host/auth/scope.go`) for CI secrets; a key unused for 180 days (`KEY_IDLE_EXPIRY_DAYS`)
  stops working, and a panel-minted key may carry a fixed expiry. `PUT ?create=1` deploys from CI in
  one call. Idle expiry rather than a fixed lifetime, because it never breaks a pipeline that
  actually runs. Reason: a key in a CI secret should not be able to delete sites or read private
  lists, and forgotten keys should not work for ever. Owner approved via the completeness plan.
- **2026-09-27. The site owner may delete or clear entries in any list, public included;
  visitors still only append.** The owner deletes one entry (owner app, API, MCP
  `delete_collection_item`) or empties a whole list after typing its name (owner app, API
  `DELETE .../collections/{c}` with `{"confirm": "<c>"}`, MCP `clear_collection`). Editing an
  entry stays private-lists only. Reverses "public lists stay append-only" (2026-09-24) for the
  owner only. Reason: spam could not be removed. Owner approved via the completeness plan.
  Refined the same day by "Saved data step 2": a visitor sees, changes and withdraws their own
  Submissions; Shared boards are edited item by item.
- **2026-09-27. The owner app is the one place to manage sites.** Rename, domains (with the DNS
  record, last problem and "Check again"), every list with its public/private switch, saved
  data, Download and Delete live on `/<handle>`; the apex dashboard lists sites and links there
  for anyone with a handle. Reason: `/dashboard` already sent those people to the owner app,
  where half the controls were missing. Owner approved via the completeness plan.

- **2026-09-27. Custom domains go live without the operator.** Once a connected domain's DNS
  points here its certificate is issued automatically (a root issuer, HTTP-01) and a binding
  whose DNS points here no longer expires while it waits. Connecting a new domain keeps the
  site's current address serving until the new one works, then the old one redirects. A
  working domain that fails every check for a day emails the owner; after three days it stops
  being the site's address and can be connected afresh by whoever holds it. A free
  `<name>.simple-host.app` a site lets go stays with that site (it redirects, or says the site
  was removed) and nobody else can claim it. Owner approved ("automate"), completeness plan.
  Reason: the self-serve flow could not finish without the operator, and a lapsed or switched
  address stranded visitors.
- **2026-09-27. Custom domains need a TXT ownership record.** A custom domain counts as verified
  (and gets a certificate) only while the DNS TXT record `_simple-host.<domain>` holds the site's
  own random token; "something on this server answered HTTPS" no longer proves anything. The
  issuer refuses any name another server on the box already answers (exact, wildcard or regex
  `server_name`) and reuses only certificates it issued. A lapsed domain is released completely
  (no live server or certificate left behind) and needs the TXT record to be connected again.
  Each account asks for at most 5 new domain certificates a day; taken-down sites get no checks
  or certificates. Domains verified before this decision keep working without the record while
  they stay verified. Refines 2026-09-06 ("provisional until DNS proves it") and the decision
  above. Reason: a security review found any account could bind operator and customer
  hostnames on this box (trip.chhotabreak.com, *.quotes.chhotabreak.com) and be marked verified
  for them. Orchestrator-mandated security fix, 2026-09-27.

- **2026-09-27. People can download all their data and delete their account and all data
  themselves; deletion is immediate and final.** "Download my data" and "Delete my account" in
  the owner app (and `/dashboard` for accounts without a handle), `GET /v1/me/export.zip` and
  `DELETE /v1/me`. Deletion bypasses Recently deleted, also removes the person's entries in other
  people's lists, and retires their handle and names so nobody inherits their links. Refused for
  suspended and admin accounts and while event hostnames are held. Reason: GDPR and trust.
  Owner approved 2026-09-27.
- **2026-09-27. Download my data is one .zip.** A folder per site (`sites/<name>/`: files/,
  state.json, collections.json), sites in Recently deleted too (`recently-deleted/<name>/`, with
  when each goes for good), and the account documents. `GET /v1/me/export.zip`; the older
  `/v1/me/export.tar.gz` serves the same zip so agents that used it keep working. The per-site
  download and `export_site` stay .tar.gz. Reason: a .zip opens with a double click everywhere,
  and a site that is only deleted is still the person's data. Owner decision 2026-09-27.
- **2026-09-27. Idle sites are cleaned up, with warning and an easy way back.** A site with no
  visits by people and no new version for 90 days: its owner is emailed (reply-to support) with
  one-click "Keep it" (resets the clock, no sign-in) and "Download it" links; 30 days later with
  nothing done it moves to Recently deleted (7 days) and a second email carries a one-click
  "Restore it" link. Never touched: sites with a custom domain or claimed name, sites the owner
  marks Keep (owner app and `keep_site`), sites the owner took offline (they acted on it on
  purpose), preview sites, admin and operator sites, taken-down sites. The owner's
  own visits could not be told apart from anyone else's then (visitor addresses are only kept
  hashed), so any person's visit counted; since 2026-11-02 the owner's visits from a marked device
  are filed as their own class (`owner`) and still count as activity for idle cleanup, because a
  site its owner keeps opening is in use. Off until `IDLE_CLEANUP=on`, with an admin dry run to check first,
  a per-run email cap, and nothing done while visit records are too short or stale to trust.
  Reason: abandoned free sites pile up; a removal the owner did not see coming would break trust.
  Owner approved 2026-09-27 (completeness plan). Tightened after review 2026-09-27: activity also
  counts saved-data and list writes and any restore; the emailed links open a confirmation page
  and act on its button (mail scanners follow links); no "Download it" link (an export holds
  private lists, so it needs a sign-in); the operator's accounts (`IDLE_CLEANUP_EXEMPT_HANDLES`),
  the plugin reviewer and event accounts are exempt; nothing runs if visit records are more than
  6 h stale. Reason: a site in real use must never be removed.
- **2026-09-27. www and the bare domain both work.** Connecting `brand.com` or `www.brand.com`
  also sets up the other as a redirect to the one chosen, on the same certificate, with one TXT
  proof on the chosen name, but only if the other points here and nothing else on the server
  answers it; otherwise it is reported as not set up, with why. Owner approved 2026-09-27
  (completeness plan).

- **2026-09-27. Saved-data redesign approved: kinds Page info, Submissions, Personal, Shared
  board; every number configurable.** Every piece of saved data gets a name and one kind, picked
  once by the owner's agent: **Page info** (`content`, the owner writes, anyone reads),
  **Submissions** (`entries`, visitors add; private to the owner unless made public; a visitor
  sees, changes and withdraws their own), **Personal** (`mine`, one private record per person)
  and **Shared board** (`board`, a list a group edits). All four will be built, in steps. The
  nine recommendations are accepted: a key writes only its own account's sites (already live);
  undo reaches back 30 days by time, always keeping one version per item per day; visitor
  whole-document replaces are logged for 7 days and then become owner-only; the four kinds, with
  a wrong choice failing safe; Submissions private to the owner by default; Enterprise encryption
  with a cluster secret first, a KMS later; live updates wait (polling covers today); `notify`
  daily by default on private Submissions, off on public ones; "Only these people" accepts whole
  domains. Every time, limit and size is an env knob whose default is the plan's value
  (`SAVED_DATA_*`). Step 1 (the safety floor) is built first and changes nothing a page may do:
  30-day history and undo for saved data and list items, recoverable deletes and clears, the
  author recorded on every write (shown only to the owner; this supersedes "the store records no
  actor" in 2026-09-05), idempotency keys, exact numbers, stable limit codes, a read rate limit and
  a per-site total, and the 7-day watch; the three tightenings (owner-only whole replace,
  object-only documents, bounded visitor `inc`) come in a later step after the watch. Every site
  existing before the kinds keeps today's behaviour (`legacy_data`). Reason: saved data could be
  wiped with no way back and without knowing who did it, and the open model does not scale to
  the forms people actually build. Owner approved 2026-09-27 (state-review page, plan).
- **2026-09-27. Saved data step 1, review fixes.** The per-site total counts live data only
  (page data and live list items; history keeps its own thinned cap, Recently deleted is not
  counted) and refuses only writes that grow it, so a flood can never lock an owner out of their
  own site and clearing a list makes room at once. The owner can delete for good what the undo
  holds (one Recently deleted item, a list's whole Recently deleted, a site's history), behind a
  typed confirmation, logged, for erase requests and floods. `Idempotency-Key` applies only to a
  writer with an identity (owner key, connector, signed-in visitor) and never stores a response
  body. The operator's moderation is shown to owners as "Simple Host (operator)". Reason: the
  review of step 1 found a flood could fill a site for 30 days with no way out, and replayed
  answers could fill the shared disk. Decided under the approved plan; the owner may overrule.

- **2026-09-27. Saved data step 2 (kinds), as built.** A name is declared with
  `PUT /v1/sites/{s}/data/{name}/kind` (connector `declare_data`); sites created from now on take
  no saves under an undeclared name (`declare_first`), sites that existed before keep today's
  behaviour for undeclared names (`legacy_data`) and page data (`/state`) is unchanged everywhere
  until the watch ends. Page info is one JSON object per name; Submissions keep using the
  private/public list underneath, so every list route, the owner app and the undo work on them.
  A visitor's own entries are theirs to list, change and withdraw (a 10-minute undo of their own
  withdrawal; the owner restores anything for 30 days); anything not theirs answers 404, never
  "not yours", so nothing about other people's entries is revealed. "Who may save" is one setting
  per site (not per name), covering every visitor write on the site; the owner always may, and a
  blocked person can still withdraw what they sent. The digest email goes to the site owner's
  sign-in address through the existing notice sender; its stop link is signed with a key derived
  from the admin key (it must outlive restarts) and acts only on POST from a confirmation page.
  Filter fields, per-person quotas and the deploy-time `data` map are left for a later step.
  Reason: the approved plan's step 2, smallest complete version. Decided under the approved
  plan; the owner may overrule. (Its "declare first" default is superseded by the next entry.)
- **2026-09-27. Undeclared saved data is Shared and public by default on simple-host.app;
  configurable with SAVED_DATA_DEFAULT_KIND.** Data a page saves without declaring a kind is the
  fourth kind, **Shared**: anyone can read it, and signed-in visitors can save to it (today's
  behaviour), so old skills, AI create, dashboard uploads and existing pages keep working on new
  sites too. `SAVED_DATA_DEFAULT_KIND=declare_first` makes an install strict (an undeclared name
  on a site made after the kinds refuses saves); sites from before the kinds are Shared either
  way. The per-site switch on create is gone: `legacy_data` only marks the sites from before.
  Page info, Submissions and (later) Personal stay opt-in upgrades the AI declares; the skills
  teach it that undeclared means Shared and public, that anything with personal details (RSVPs,
  orders, sign-ups) is private Submissions, owner-only content is Page info, and to prefer the
  stricter kind when unsure. The three tightenings for Shared after the 7-day watch remain
  deferred. With it (review of step 2): declared Submissions take entries only from a signed-in
  visitor; a block and one per person count an address with its `+tag` dropped (identities stay
  cheap: "per signed-in account"); an `@domain` allow trusts the address a sign-in verified,
  including a Google account made with a company address after its owner left (superseded
  2026-09-27: sites see the account's current sign-in email); a private name
  that holds entries becomes public only with `confirm_public` and never becomes Page info; the owner may always save and
  undo; Submissions names per site are capped (`SAVED_DATA_ENTRIES_NAMES_MAX`); submission emails
  are claimed before sending, so they go out once and a failed send is not retried. Reason: a
  strict default broke every site built by an older skill or by AI create on arrival. Owner
  decision 2026-09-27.
- **2026-09-27. Personal is as private as the site's pages (review of steps 3-4).** The site's
  own pages run in the visitor's browser on the site's origin, so a page the owner (or anyone who
  can publish there) writes can read the visitor's record and send it elsewhere; code cannot stop
  that while the owner controls the pages. So the promise is worded everywhere as: "Simple Host's
  owner tools never show a person's Personal record; the site's own pages run in the visitor's
  browser and can read that visitor's record, so only use Personal on sites you trust", and the
  skills tell the AI never to write a page that sends a record anywhere else. Also decided with
  the review: Personal names are stored `private = true` (an older binary fails closed; no
  rollback below v0.7.0 once one exists); kind changes to or from Personal are checked under the
  name's lock; at most 1,000 people per Personal name (`SAVED_DATA_PERSONAL_PEOPLE_MAX`); the
  owner sees a Personal name's count and size only from 3 people up; a person's delete after an
  owner clear sticks through the owner's Restore; board writes are also limited per signed-in
  person (`SAVED_DATA_BOARD_WRITES_PER_MIN`, 30); a board's Restore all names a window and every
  owner restore keeps the board's cap. Owner-approved review fixes, 2026-09-27.
- **2026-09-27. Saved data steps 3 and 4 (Personal, Shared board), as built.** **Personal**
  (`mine`) is one private record per signed-in visitor per name. Only that visitor writes it;
  Simple Host's owner tools (key, connector, owner app, CSV, history, Recently deleted, the
  site's download) and the operator never show one (the site's own pages can read it for their
  visitor; see the review decision above): the owner sees how many people have a record
  and their size, and can clear the name for everyone (restore brings back only what the clear
  took). This is stricter than the plan's "the owner can export it": the build brief said
  Personal content is never visible to the owner, and a record is its person's (it is in their
  own Download my data and goes with their account). A name must be empty to become Personal
  and a Personal name that holds records never becomes another kind. The visitor lists and
  restores their own record's 30-day history. **Shared board** (`board`): anyone reads it; any
  signed-in visitor allowed to save adds, changes and deletes any item, one at a time, with an
  optional version check (409 `version_conflict`); whoever deleted an item can undo it for a few
  minutes; only the owner clears it; no live feed (pages poll with `If-None-Match`). Both need
  the site's own address. Every number is a `SAVED_DATA_*` knob (64 KB per record, 16 KB per
  item, 2,000 items per board, 20 names of each per site). Reason: the approved plan's steps 3
  and 4, smallest complete version. Decided under the approved plan; the owner may overrule.

- **2026-09-27. People can change their handle, also after publishing.** The dashboard shows the
  address with a Change button; after sites exist the change keeps the old handle as an alias, so
  old links redirect, rate-limited through `handle_changed_at`. The new handle gets its own
  certificate; what pages kept in the browser starts empty. Replaces "the address is fixed once
  something is published". Reason: a handle taken from an email's local part is public and
  otherwise permanent. Owner approved 2026-09-27; built 2026-09-27 (branch cp/recover): once per
  30 days after publishing, changes before publishing stay free; the owner app's "Your address".
- **2026-09-27. Deleting a site is recoverable for 7 days.** A deleted site goes offline at once
  but keeps its files, versions, saved data, private lists, claimed names and its name for 7 days
  ("Recently deleted", with Restore on the owner app, the API and the connector), then it is
  removed for good. Deleting a whole account (admin) stays immediate. Reason: an owner (or their
  agent) deleting the wrong site lost every RSVP and order with one click. Owner approved
  2026-09-27 (completeness plan).
- **2026-09-27. A handle that ever published stays held after a change.** Even with no sites
  left (all purged), the old handle is kept as an alias of the account, so old links and
  hand-made vhosts keyed on the handle folder never follow a stranger who claims it; only a
  handle that never published anything is freed. Reason: security review L3. Decided under the
  owner's security-fix go, 2026-09-27.
- **2026-09-27. Every "get the intruder out" lever also ends sign-ins on sites.** Sign out
  everywhere, the admin's new key, email change and its undo, removing a Google/GitHub sign-in
  and suspension end the account's visitor sessions, its own sites included (where they carry
  owner powers over saved data). Reason: security review M1. Owner decision 2026-09-27.
- **2026-09-27. A deploy key is as powerful as the site it publishes.** No behaviour change:
  every place a deploy key is made says "a deploy key can publish code that runs when you open
  your own site; treat it like the site itself". Reason: security review M2. Owner decision
  2026-09-27.
- **2026-09-27. Sites see the account's current sign-in email.** Who may save, blocks, one per
  person and the `_submitted_by` stamp use the account's current address, not a Google address
  linked before it moved; existing stamps stay. This replaces the step-2 note that an `@domain`
  allow trusts a Google account made with a company address after its owner left. Reason:
  security review M3. Owner decision 2026-09-27.
- **2026-09-27. Reserved names for new claims.** Names that read as the service, its operator or
  a sensitive function (support, admin, billing, login, simple-host and the rest of the list in
  `docs/advanced/server-and-addresses.md`) are refused to new handles and new free addresses,
  and the platform-sounding subset to new site names. Existing holders keep theirs. Reason:
  impersonation. Owner decision 2026-09-27.
- **2026-09-27. The enterprise pages are light by default.** Replaced by the 2026-09-28 decision
  below: those pages follow the site-wide theme like every other page.
- **2026-09-28. One light/dark setting for the whole site; follows the visitor's system by
  default; a single override applies everywhere.** Every page the app serves looks the same way:
  with nothing picked it matches the visitor's system (light when there is no preference); the
  header's theme menu offers Match my system, Light and Dark, and that one choice is kept once
  and applies to every page before first paint. No page has a theme default or auto-dark of its
  own; the navy pages keep their identity with a navy dark palette. Reason: pages behaved
  differently (some followed the OS, some were light only). Owner decision 2026-09-28.
- **2026-09-27. /internal/ is closed to outside requests.** Every nginx vhost's
  `location ^~ /internal/` carries `internal;` (`deploy/prod/nginx-internal-lock.sh`, the
  content host included), so those pages are reached only through nginx's own rewrites and
  error pages. Reason: security review L2. Owner approved 2026-09-27.
- **2026-09-28. Enterprise on AWS: a quick path by Terraform.** /setup asks where Enterprise
  runs; AWS (plus "already have a cluster?") gives one line for AWS CloudShell that runs
  `deploy/terraform/aws` in the enterprise repo; "Something else" keeps the agnostic
  config.env path as it was. Azure is paused by the owner and Google Cloud untested, so
  neither is offered (a feature works fully or is not offered); each is one `CLOUDS` entry
  to switch on. Ingress is Traefik + cert-manager with
  the address delegated to a cloud DNS zone, so owner certificates stay automatic whatever DNS
  provider holds the parent. Reason: owner asked for an easier path by cloud, "keep it simple".
  Owner decision 2026-09-28.
- **2026-09-28. Skills check with the person before anything goes public.** Before a new site
  goes online the first time, the agent asks once (site name, address, public to anyone with
  the link) and waits for a yes. It always asks before deleting a site or data, making private
  data public, changing who can see or save, connecting a domain, rolling back or taking a site
  offline. Updates to a site the person asked for in the same conversation go ahead without
  asking again, since publishing is the point of the product. No skill tells an agent to act
  without confirming. Applies to every skill copy, `llms.txt` and the connector instructions
  (skills 0.27.0, OpenAI plugin 0.9.1). Reason: agents flagged auto-publish (an agent installing
  the skill with npx warned its user that the skill "tells assistants to publish on their own
  without checking with you"). Owner decision 2026-09-28.
- **2026-09-28. Terms refresh: commerce allowed, misinformation named.** Selling from free sites
  is fully allowed ("they can do whatever they want"): the terms say payment goes through a
  payment provider and the site owner is the seller, and add no rule restricting commercial use.
  The named regulated-goods list stays ("common sense"). A misinformation rule in the style of
  GitHub's and OpenAI's policies: false health or medical claims likely to endanger people,
  misleading voters about when, where or how to vote, and manipulated media meant to deceive
  about real events; satire, parody and opinion are fine. Timings: 48 hours for intimate-image
  removal, 30-day appeal window, 14 days' notice of adverse changes. The idle-sites line waits
  until idle cleanup is on. Reason: the 2026-09-28 gap review against OpenAI, GitHub, Netlify,
  Vercel and Cloudflare, and the TAKE IT DOWN Act. Owner decision 2026-09-28.
- **2026-09-28. Report a page on the platform.** `/report` is a small form that emails support;
  it stores nothing, takes only pages hosted here, and is linked from the footer, the home page,
  the terms and support. The take-down and offline pages stay bare (they load nothing).
  Reason: the intimate-image law wants the process on the platform, not only in the terms.
  Owner decision 2026-09-28.
- **2026-09-28. User sites move to simple-host.site; the app stays on simple-host.app.** Every
  person page, site and free name gets its address under `simple-host.site`
  (`<site>.<handle>.simple-host.site`, `<handle>.simple-host.site`, `<name>.simple-host.site`);
  the dashboard, sign-in, the API, `/mcp`, docs, emails, `sites.simple-host.app` and the CNAME
  target stay on `simple-host.app`. Every old `.app` address keeps working and redirects to the
  same page under `.site` (302 for a week, then 301); `/v1/` on old hosts is never redirected.
  Visitors are signed out once and browser-kept data starts fresh at the new address; saved data
  moves with the site. Self-hosted, hackathon and Enterprise installs keep one domain
  (`SITE_BASE_DOMAIN` defaults to `SITE_DOMAIN`, `SITE_BASE_MOVE` to off). Rolled out in steps
  that each undo with one setting; the new addresses are handed out no earlier than about
  2026-10-28, because company and school web filters block domains registered less than 30 days
  ago (simple-host.site was registered 2026-09-28). Reason: a page on a person's address should
  never share a registrable domain with the app, and a separate domain can go on the Public
  Suffix List. Owner decision 2026-09-28 ("Build it now and switch later");
  plan: `docs/history/site-base-domain-move.md`.
- **2026-09-29. Site passcode: one passcode on a whole site.** Reverses the non-goal "Private or
  password-locked pages" (and the 2026-07-11 removal of the old view-lock). An owner may put one
  passcode on a whole site; every address of it then shows a plain "This site is protected" page
  (noindex, nothing of the site in it) until the visitor enters it, and the site is hidden from
  the person page. The passcode is readable by the owner (sealed with a server key, not hashed),
  any 6 or more characters with no format rules (the owner's agent picks the format); an unlock
  lasts until the passcode changes or the owner signs everyone out, never expires on its own, and
  there are no end dates (owners use offline or delete). Whole site only, one code per site. The
  owner's key and connector keep working; previews bypass it; the admin can remove it or preview
  a version for moderation (logged) but never reads it. Wrong tries are limited per address and
  per site. It is not a login and says so. Reason: the view-lock was removed because every site
  shared one origin, so a lock on one could not keep the others out; since 2026-09-26 every site
  has its own origin, so that reason is gone, and the owner asked for it for travel-trip sites
  shared with a group ("go work on it", 2026-09-29). Built and deployed dark
  (`SITE_PASSCODES=off` on simple-host.app), switched on after the "address families" feature.
  Enterprise: different on purpose (its access levels are tied to real identity).
- **2026-09-29. Address families: one domain for every site of an account.** An account connects
  `*.<its domain>` once (a wildcard DNS record plus the TXT ownership record) and every site X of
  the account answers at `X.<its domain>`, with an optional site-name prefix (`*.voucher.x.com`
  serves the sites `voucher-X`). All of the account's matching sites answer, with no per-site
  opt-in (each is already public at its own address); another account's sites never do. Nothing
  is served before the proof; once verified the family is the account's alone, and one that
  stops passing its checks is disconnected after 72 hours. A family address is the site's main
  address by default (below a custom domain, above its own address; see the 2026-09-06
  amendment), with a per-family switch. Release 1 serves families with a wildcard certificate the
  operator sets up (the admin names it; the family waits until then); one certificate per site
  name, self-serve on the customer's own DNS, is a later release. Hosted only: Enterprise has no
  custom domains, so it is different on purpose. Reason: chhotabreak runs four hand-made wildcard
  families (`*.trips`, `*.quotes`, `*.voucher`, `*.guide` under chhotabreak.com) where sign-in,
  saves and analytics did not work and every change needed the operator; one domain per account
  covering every site is what she needs. Owner decision 2026-09-29; design:
  `docs/designs/address-families.md`.

- **2026-09-30. simple-hack.app is a hosted hackathon platform.** Reverses "2026-09-11.
  simple-hack.app is an organiser's page with one call to action": the page's call to action is
  now Create event, with self-hosting second. Anyone who signs in can create an event, with no
  approval; creation records who is running it (organiser name, organisation or community,
  contact email, what the event is for, expected dates and participants), which the platform
  admin sees. No caps on participants, teams or judges; abuse safety is per-account event
  limits (`EVENT_CREATE_PER_DAY`, `EVENT_MAX_ACTIVE_PER_ORGANISER`), the per-site size cap
  (`MAX_ARCHIVE_MB=25`, `KEEP_VERSIONS=2` there), an instance byte budget
  (`HACK_INSTANCE_BUDGET_GB`) and the disk alert, all env settings. Everything is free. Team
  pages live under simple-hack.app (`<team>.<event>.simple-hack.app`). After an event closes,
  team sites stay up 30 days (`EVENT_SITES_KEEP_DAYS`) and are then removed, with warning emails
  to the organiser; the event page and its results stay. Results: the public sees winners only,
  each team privately sees its own scores and the judges' comments, and the organiser can switch
  to a full public ranking. Reason: organisers asked to run events without standing up a
  server; the platform keeps what they build under one address and one set of rules. Owner
  decisions 2026-09-30; design `docs/designs/simple-hack-platform.md`.

- **2026-10-01. Enterprise installs into Kubernetes the company already runs.** The setup
  helper produces tunable Helm values or Kubernetes YAML rendered from that same chart.
  Connect existing Postgres or install one persisted Postgres in the cluster; connect the
  existing bucket, identity provider, ingress and certificate issuer. It does not create
  EKS, AKS, a control plane or cloud account infrastructure. Provider-specific storage
  examples remain optional. Reason: the owner expects an application install into their
  existing cluster, not another cluster to operate.

- **2026-10-31. One button moves the event forward, Change stage is for going back.** The
  organiser Overview's next-step card holds one button that performs the next forward
  move after a confirm, with the server computing which one (`next_step`) so the website and
  AI apps agree. Change stage stays in the header for moving back a stage, and the danger-zone
  End still exists for ending early. Reason: owner, 2026-10-31. The old card's several
  buttons confused more than they helped.

- **2026-10-31. Every role sees the same stage, in the same words.** Participants and judges
  get the same stage pill and the same stage track on their own home screen as organisers, not
  a cut-down version. Judges keep a second pill for their own scoring state beside it. This
  overrides the 2026-10-30 rule that a judge's pill read only Open or Locked. Reason: owner,
  2026-10-31: "for the organiser on the top it shows the current event status, but for the
  judge and the participant it doesn't. It should show the same thing."

- **2026-10-31. Teams: no "who can join" setting, admins, size 20, locking (teams redesign).**
  A team no longer chooses who may ask to join it: every unlocked team takes a join request,
  and its link or code still joins instantly either way. The team's creator is its admin, and
  an admin can make another member admin too. A new team's size defaults to 20, and a team can
  be locked so it takes nobody new by request, link, code, invite or Fill teams until unlocked.
  No real events exist yet (owner, 2026-10-31), so this changes existing teams outright rather
  than preserving anyone's earlier choice. Supersedes the SIM-225 decision's "any teammate can
  remove another" (removal is admins only now) and "New teams default to anyone can ask" (the
  open/code-only split it describes no longer exists).

- **2026-10-31. Teams redesign, the coordinator's calls (open to the owner's override).**
  Moving the event to Results locks judging in the same step, since Results already stops
  scoring and the lock removes the dead end where it refused to publish an unlocked event. The
  last admin leaving, being removed or being moved off a team is succeeded by its
  longest-standing remaining member, never left adminless. Locking a team clears its pending
  requests and invites rather than keeping them for an unlock. Fill teams asks for people per
  team (`size`, default 4) now that the size cap is 20, instead of filling every team to the
  cap. A team's track choice stays editable by every member, not admins only. Reason: small,
  reversible calls made to keep the redesign moving without waiting on the owner for each one.

- **2026-11-02. Teams can see the rubric; no organiser setting to hide it (audit item 1).**
  An approved participant can read the event's rubric (criterion names, descriptions, weights
  and max points, never a score) the same way a judge or organiser already does -- a "How
  you're judged" card on the participant Entry screen, linked from Home, `GET
  /v1/hack/events/{slug}/rubric` now also accepting the `participant` role, and the same MCP
  tool (`hack_get_rubric`) for parity. Reason: the audit found teams building blind to
  judging criteria that already existed and were harmless to read; the only blocker was one
  role check.

- **2026-11-02. Panel judging warns, but does not block, before dropping untracked teams
  (audit item 2).** In panel mode a team with no track matches no panel and gets no judges.
  The organiser Judging Progress card and the Overview next-step card (before "Start judging")
  now name every such team with a link to Teams, and the Start judging confirm repeats the
  count. Computed client-side from data the organiser app already fetches (`GET .../teams`'s
  per-team track, `GET .../judging/settings`'s assignment mode); no server or schema change.
  Reason: an organiser may genuinely want to judge the tracked teams now and fix the rest
  later, or decide not to judge an abandoned team at all -- silently dropping the team with no
  explanation (the actual bug) was the problem, not the ability to proceed anyway.

- **2026-11-02. Guardian consent is not collected.** Events are for school and college
  students, and the organisers handle consent themselves. Add it only if an organiser asks.
  Reason: owner, 2026-11-02 -- reverses the half-baked "Record guardian consent for under-18s"
  audit item; the existing Under-18 advisory note on the Apply form stays exactly as it is.
- **2026-11-02. Drafts are pending versions of the one site (SIM-152).** A site's unpublished
  drafts are versions stored with `publish=false` on that site, each with an author, listable as
  pending and discardable while never live, instead of a second `draft-<name>` site per page.
  Reason: owner, via the Auto-ship label on SIM-152; one site per quote for Simple Host for
  Travel, so the site cap and a site's history mean one thing.

- **2026-11-02. Entry summary card, rules and an explicit submit (audit items 4 and 5, slice 1
  of the entries package).** Every entry has a fixed summary card: problem, solution (the
  existing tagline), who it's for, the team's track, tools and AI as tags from a fixed
  suggestion list, and what works today. Organisers pick a preset (AI build, Coding, Ideas and
  design) and can set each line to Required, Optional or Off, and the show-your-work lines also
  to One of. Saving a draft never checks the rules. Submit does, on the server, the same way on
  the website and in the AI apps. A submitted entry stays editable until the deadline and can't
  lose a line the event asks for. Tighter rules never un-submit an entry. Existing events become
  Custom rules equal to their old required list, new events start on AI build. Reason: judges
  were comparing essays of different shapes, and "required" never blocked anything.

- **2026-11-02. At the deadline an incomplete draft is still judged, flagged Incomplete
  (coordinator decision, the owner can overrule).** A complete draft is submitted automatically
  at the team's deadline. An incomplete one is not dropped: it is judged, with an "Incomplete"
  flag that judges and organisers see, and the team is told before the deadline: "Not complete.
  It will still be judged, marked incomplete." Organisers can exclude a flagged entry from
  judging by hand on Entries, after a confirm, and include it again. A team that never started
  an entry is not judged. Reason: this replaces the build plan's "an incomplete draft is not
  submitted and is not judged". Dropping a team's whole weekend over one missing line punishes
  the team for the organiser's rule, and the organiser keeps the final say with Exclude.

- **2026-11-02. Publishing and showing (entries slice 3; coordinator's calls, the owner can
  overrule).** Connected on the Website page means the person's own Simple Hack connector has
  this team selected; teammates are shown by name only, never with their AI app. Published
  results show each team's summary card only on rows the existing results setting already
  shows (no new switch), and the website link is checked on every read so a take-down removes
  it at once. Teams whose entry is not submitted get one reminder email 24 hours and one 1 hour
  before their own deadline, naming what is missing; it is email only (Home already shows the
  countdown), follows the Account email switch and the key-only rule like every other notice,
  and goes out once more if the deadline moves. /get-started and the Website page read the
  same connect steps from one file. Reason: the owner called guided publishing very important,
  and results should show what each team built.

- **2026-11-02. Site events (notifications phase 2) on Simple Host first (SIM-356).** The
  notification engine now emits four events that are not storage writes, to the same
  subscriptions, receivers, and signatures as the record events:
  `site.deployed` when a version of the site goes live, through any deploy route or an
  active-version change (rollback, roll-forward, publishing a saved preview);
  `domain.status_changed` when a domain check records a status different from the previous
  one, or a long-failing domain is released;
  `viewer.access_requested` when a person signed in with an email that is not on a
  named-viewers list reaches the no-access page;
  `visitor.signed_up` on a person's first sign-in on a site.
  Rules: payloads carry the visitor ID only, never a visitor's email, IP address, or user agent,
  or visitor-written text (the domain event's reason may name the addresses the domain points
  at); an event about the site's owner is never emitted; access requests fire once per person
  per site per day; a subscription's storage filter narrows record and file events only, so a
  site event reaches every subscription naming it. Simple Hack keeps the three record events
  and Enterprise has not ported the site events; both follow in a later pass. Reason: the
  ticket's "Host first, then Hack and Enterprise parity".

- **2026-11-02. Your own visits are not counted as people.** A page view from a device the
  owner used while signed in to Simple Host (their browser on the dashboard or the owner app),
  or after signing in on the site as themselves, is filed as class `owner` for 30 days from the
  last sighting and left out of People everywhere People means people. The site list carries
  `views` (people in the last 7 and 30 days), the per-site analytics page shows a "You" figure,
  and the connector says the figures in text only, never as new structured fields. Two caveats
  go wherever the figure does: a device never used while signed in still counts as a person,
  and other people behind a marked address are not counted while the mark lasts. Reason: an
  owner checking their own page several times a day was inflating People, the one number the
  product calls the audience. Owner approved through the Auto-ship label (SIM-151).

- **2026-11-19. Key-value storage has one store.** Every key-value namespace is a SQLite file
  in its site's directory. The Postgres key-value path, the `KV_STORE` setting and the
  `kv-move` command are removed, with no upgrade path. The unused `site_storage_kv` table and
  `kv_store` column stay until a later schema step. Reason: the owner ruled "the new storage
  is the default, obviously; delete the old storage". Both installs moved on 2026-11-16 and
  nobody else has installed the product.

- **2026-11-19: the brain connector and its bundle are removed.**

- **2026-11-19. File storage takes rules (FR-S1).** Files accept the key-value rule shape over `files(path, visitor_id)`, with `visitor_id` the uploader, decided by the same rules decision as key-value and SQLite; `auth.checked` is refused on files. Existing upload areas move once, by SQL at deploy, to rules that allow what their preset allowed. Reason: the owner ruled "the rules is supposed to work for every type of backend feature: k/v, sqlite database, files."

## Open, deliberately parked

- Whether a site that disconnects its domain should be migrated back to a "normal" shared-host site in some
  guided way, rather than just having the redirect stop. Parked 2026-09-06; revisit when it happens.
- **2026-09-28. A new account chooses its address at sign-up; pages never use native dialogs.**
  Replaced 2026-11-12: filed here by mistake; this is a settled decision, not parked, and stands as written.
  When an emailed code, link or Google sign-in would create an account, the person (or their
  agent, via `choose_handle` then `handle` on `POST /v1/auth/verify`) chooses the handle before
  it is created, prefilled with the address it would have been given; a taken or reserved one
  is refused at once, naming the address. No page uses the browser's confirm/alert/prompt: AI
  browser agents cannot see them, so the page hangs. Reason: an owner's agent got `hello-2`
  and then could not change it. Owner decision 2026-09-28.

- **2026-10-06. Google Trust Services before ZeroSSL for certificate fallback.**
  Replaced 2026-11-12: filed here by mistake; this is a settled decision, not parked, and stands as written.
  LE stays primary; its rate limits enter an ordered `google,zerossl` chain.
  Google failure advances to ZeroSSL. Reuse one Google ACME account and pace
  project requests/orders across issuers. Raise hosted platform queue bounds
  so the former 40/week and 12/day caps do not stop 300 sign-ups per week.
  This supersedes the queue caps in the 2026-09-26 decision. Owner directed
  ten direct Google certificate tests and cleanup, with no burst simulation
  and no LE production requests for tests. Reason: each new person needs an
  address despite LE's shared registered-domain limit.

## Extensions (planned)

Ideas the owner likes but has parked. Not built, not promised; each needs the owner's go first.

- **Webhooks and reactions** (parked 2026-10-08). Replaced 2026-11-12: the webhooks item is stale: plain webhooks shipped with MCP Events on 2026-10-22 and Web Push joined on 2026-11-06 behind a flag. This marks only the webhooks item. Hosted and small box only, not Enterprise.
  - "Email me" for "Each person's records", reusing the Submissions digest.
  - Owner AI tools "what's new since last check" and "update status".
  - Webhooks out per storage resource: HMAC-signed, retried for an hour, capped per site, and security-reviewed before deploy.

- **2026-11-12. Every open site can be found by search engines; listed/unlisted only means List on my profile.** The owner says listed/unlisted was always meant as List on my profile, never a search-engine switch; users assume their open sites can be found; nobody but us unlisted anything on purpose. On (`public`) shows the site on the owner's profile page; off (`unlisted`) leaves it off. Default stays off; existing values stay; no migration, mass switch or email. Still kept out: passcode, named viewers, offline, taken down, deleted, and the site's own robots.txt/noindex. The sitemap now lists every open site on the hosted service that has not opted out itself, whatever its profile listing setting. Simple Hack team sites follow the same rule; event listing is unchanged.

- **2026-11-22. No secrets, and no calls made on a page's behalf.** Site keys ("Secrets") were built and removed the same day. A page can only keep a key hidden if our server holds it and makes the call, so every use would run through us. Owner: the point of Simple Host is that compute runs in the visitor's browser, and every feature must scale to millions of users; a relay does neither. Simple Host does not hold keys for sites and does not make outbound requests for pages. A site that needs a hidden key uses a service of its own.

- **2026-11-23. Simple Hack has one landing page; old-design leftovers are removed.** Owner asked for the clean-up while preparing Simple Hack for its first users. The short landing page serves every install; the long "story" page and its narration are deleted. On a self-hosted install the film and the "Watch how it works" button are hidden, because the film shows simple-hack.app and a self-hosted copy never points there. This replaces the part of the 2026-10-04 entries that said self-hosted installs keep the drawn film. Also removed: the old voting settings page (its address redirects to Results), 51 link names kept only for pre-redesign bookmarks, earlier toolkit download versions, and unused styles. The atlas no longer carries the old "Today (before)" pictures.
