# Architecture

How the code is shaped, and the one way to add each kind of change. `PRINCIPLES.md` holds the
owner's rules; this file applies them to the code in `next/` (Go module `simplehost`) and `web/`.
`make arch-check` enforces what can be checked: each failure names the rule, the file and line,
and the recipe below. The old root module (`host/`, `products/`, `cmd/` at the root) still runs
the live services until the switch; its guide is `docs/architecture/root-module.md`.

## The map

**Platform** (`next/`). Imports go one way, top to bottom of this table. A feature never imports
a sibling feature; what two features need goes in their module's `core`.

| Layer | Package | Owns |
|---|---|---|
| helpers | `core/web` | routes, the caller, refusals (`web.Refuse`), JSON |
| | `core/db` | `db.Q`, `db.Event`, applying every schema and its numbered `upgrades`; the ops tables (`core/db/schema.sql`) |
| | `core/limits` | the one limits table (`limits.Limit` rows) |
| | `core/mail`, `core/guard`, `core/geo` | sending mail, outside calls, country lookup |
| module cores | `access/core` | people, names, sessions, keys, teams, OAuth, visitor sessions |
| | `sites/core` | sites, versions, viewers, hostnames, addresses, the visit decision, the publish lock, the three address hooks |
| | `data/core` (+ `data/core/rules`) | namespaces (SQLite), rules, the spam check, data-change events |
| service | `app` | `app.App`, `app.Config` + `FromEnv` (the only place the environment is read), `app.Brand`, `HostBrand` |
| features | `access/{connector,keys,signin,teams,visitors}` | OAuth server, keys, sign-in, teams (+ `teams.Invite/Accept/Pending` for a product's own invitations), visitor sign-in |
| | `sites/{domains,locks,manage,publicpage,publish,serve,shortnames,stats,uploads}` | each one feature |
| | `data/{files,recipes,rows,rules,sql,values}` | each one kind of saved data |
| workflows | `ops/{admin,erase,export,holds,idle,notify}` | jobs that span modules; operator reports; notifications |
| surfaces | `api`, `mcp`, `web`, `compat` | `/v1/me` and `/v1/sites/{site}`; the AI connection (`mcp.Table`, `mcp.Tool`, `mcp.Pick`, `HostTable`); Simple Host's pages; old shapes (temporary) |
| programs | `cmd/simple-host-next`, `cmd/simple-hack`, `cmd/sh-copy` (on `cmd/shared-copy`) | composition: what is mounted and started |
| proof | `journeys/`, `core/testkit`, `replay/` | whole-program tests, the test starter, the recorded-answers diff |

**Products** are composed at build time; there is no registry and no runtime switch.

| Product | Program | Made of |
|---|---|---|
| Simple Host | `cmd/simple-host-next` | the platform alone: `mount` and `work` in `main.go` |
| Simple Hack | `cmd/simple-hack` | the platform + `products/hack`. `program.go` (Brand, Config, `Compose`, `Jobs`) is the one list the program and its tests start. `hack.go` holds `Schema`, `Mount`, `Work`, one line per slice |

**Simple Hack's packages** (`next/products/hack/<slice>/`, HK3 SPEC b1). There is no layer order: every slice imports
only `core` (and `core/*`), the platform and the standard library, never another slice, and is mounted from the
program's one list (`hack.go`). Whatever a slice needs from another is a **plug** declared by name in `core/plugs.go`:

| Plug | What | Owner does (its `plugs.go`, in `init`) | Others do |
|---|---|---|---|
| Fact | a typed read of something the owner keeps (`core.Tracks`, `core.EntryOf`, `core.JudgeTeams`) | `core.X.Provide("<slice>", fn)` | `core.X.Get(ctx, a, q, key)` |
| Setting | one field of the event aggregate: PATCH E checks and stores it in events' transaction, GET E shows it (`core.AccentColor`, `core.ApplicationsOpen`) | `core.X.Own("<slice>", check, apply, read)` | events walks them (`core.StageSettings`, `core.SettingValues`) |
| Hook | a moment, emitted in the acting transaction by the one function that performs it (`core.StageChanged` from `core.MoveStage`, `core.TeamDeleted` from `core.DeleteTeam`) | `core.X.On("<slice>", fn)` | the emitter: `core.X.Emit(ctx, a, tx, payload)` |

Subscribers run in the order of their owners' names; a failing one fails the action. A plug whose owner is not built
answers a named placeholder from `core/pending.go` (`core.Pending()` lists them; the program must ship with none).
Each slice has `schema.sql`, `Mount(a, r)`, optionally `Work`, and `plugs.go`. `core/config.go` holds Hack's own
settings (`core.Conf()`), read from the environment once by `program.go` (`hack.Settings`) and passed in by `cmd/simple-hack`.

**Why the product root composes.** `program.go` and `hack.go` hold the list of mounts, not `cmd/simple-hack`, because
the tests (`core/hacktest`) start that same list; `cmd/simple-hack` only reads the config, calls `core.Configure`,
`hack.Compose` and `hack.Jobs`. This is the stated pattern for every product.

**The seam** a product plugs into, and nothing else: `app.Brand` (name and support page, e.g. Hack's
`https://simple-hack.app/get-started`); product schema steps (`app.New(ctx, cfg, Schema...)`,
`product_schema`); `Sites.Places`, `Sites.Resolve` (a product refuses every site it does not own, a person's
own included), `Sites.Address`; the publishing lock (`a.Sites.ClosePublishing`, `sites.PublishOpen`);
`access.AddMember/RemoveMember/RemoveMemberAllowEmpty/Members/MembersJoined/TeamsOf`; `teams.Invite/Accept/Pending`;
`mail.Message` and `a.Mail.Deliver`; `notify.Watch` with `db.EventsAfter`; `manage.Bin`; `a.Sites.Seal/Open`;
`a.Streaming`; `erase.Person`; `export.WriteSite`; `mcp.Table`, `mcp.Pick`, `mcp.File`, `c.DoFile`; and the split
mounts `web.MountSiteHelper`, `web.MountUploadPage`, `notify.MountStream`, `connector.MountRevoke`,
`connector.MountDisconnect`. Every other surface is mounted whole (`signin.Mount`, `api.Mount`, `publish.Mount`, ...).

**Front-ends** (`web/`, one npm workspace; the Go programs embed the committed builds).

| Folder | What |
|---|---|
| `web/kit` | shared by both apps: `components/ui` primitives, `app-shell`, `api/` (the HTTP call), `catalogue` harness, `styles/roles.css` |
| `web/host` | Simple Host's owner app: `src/screens/<area>/`, `src/lib/api.ts`, `src/styles/tokens.css` |
| `web/hack` | Simple Hack's app: `src/screens/<area>/` (with `routes.ts`, `catalogue.ts`), `src/lib/client/`, `src/shared/`, `src/styles/tokens.css` |

## The rules

| Rule | Why | Checked by |
|---|---|---|
| The platform never imports a product; a product never imports another | Two products from one code base, each composable alone | `layers` |
| Imports go down the layer tables above; no feature imports a sibling | One-way structure (PRINCIPLES 5); a change retests only its part (10) | `layers` |
| Only `cmd/*`, a product's root package and the test starters call another package's `Mount`/`Work` | What is not mounted does not exist; one list per program | `compose` |
| A Hack slice imports no other slice (only `core`, the platform, the standard library); it reaches another only through core's plugs, and fills only plugs named for itself (`Provide/Own/On("<its folder>")`) | One owner per entity (1); a new feature cannot be a band-aid across slices; no slice knows an order | `layers`, `plugs` |
| Every table is created in exactly one `schema.sql`; SQL naming it appears only in its owner (platform: its module; Hack: its slice) | One owner per entity (1), one copy of each fact (2) | `tables` |
| No product words (hack, judge, organiser, participant, rubric...) in platform code | The platform stays lean; a third product must not inherit Hack | `product-words` |
| "Simple Host" and simple-host.app are written only in the brand defaults (`app/app.go`); never in a product | In Hack the platform never shows as Simple Host (DECISIONS 4) | `brand` (source); the brand audit tests (runtime) |
| A route is mounted only through its registry: platform `Mount(a)`; Hack `r.Handle/Page` under the package's own name; one package answers each pattern (Hack's router also refuses a pattern registered twice) | One way to find any route; no hidden second handler | `routes` |
| A Hack tool exists only as one `handle(...)` row in `tools/rows_<package>.go`, one row per name, with its four hints and a declared output schema | One tool per job; the AI app reads what each answers | `tools` (source); the tools package's table test (hints, output schemas) |
| A product does platform things the platform's way: no own SQL to platform tables, mail only via `a.Mail`, tickers and goroutines only in `Work`/`jobs.go`, the environment only in `program.go`, files only via platform storage, outside calls only via `a.HTTP`, no second database | One way for each thing (PRINCIPLES 3, 6, 15) | `mail`, `jobs`, `env`, `files`, `http`, `db` |
| The environment is read only by `app.FromEnv`, programs and test starters | One home per setting | `env` |
| No file over 600 lines, no function over 120, no package-level boolean or environment switch | Band-aids show up first as length and switches (PRINCIPLES 9) | `size-file`, `size-func`, `flag` |
| Screens live in `web/<app>/src/screens/<area>/` with a catalogue file; no area imports another area; `fetch` only in the client folder; colours and font sizes only from `tokens.css` | One pattern per screen; the catalogue proves every state | `scripts/arch-web/check.py` |

Exceptions that exist today are listed with a count and a reason in `next/arch/allow.txt` and
`scripts/arch-web/allow.txt`. A count may only go down; a fixed one fails until its line is lowered.

## Recipes

**Add a platform capability**
1. Find its module: people and credentials → `access`; sites and addresses → `sites`; saved data → `data`; spans modules → `ops`; a plain helper → `core/*`.
2. Write the function in the feature package `next/<module>/<feature>/`, or in `next/<module>/core/` if two features need it. Generic words only; any text a person sees takes the brand (`a.Config.Brand.Name`, `a.Config.AppDomain`).
   Shared page shells, scripts and recipes take named template inputs from that configuration. The owner app reads its brand from the shell and uses relative build assets, so a second mount can serve identical files under its own prefix (owner decision, 2026-12-04).
3. Its routes go in the feature's `func Mount(a *app.App)` (`a.Routes.Platform|Site|Page.Handle("METHOD /path", web.Func(h))`). A product that needs only part of a surface gets a second mount function (`MountStream`), with no logic change.
4. Mount it with one line in `next/cmd/simple-host-next/main.go` (`mount` or `work`), and in a product's `Compose` only if that product exposes it.
5. One test per feature in the package (`package <x>_test`, `core/testkit`).
6. Prove Simple Host did not change: add the route to `next/replay/k1.py`, build `cmd/simple-host-next` at the base commit and at yours, `python3 next/replay/replay.py record <bin> before.jsonl` (and `after.jsonl`), then `replay.py diff before.jsonl after.jsonl` prints nothing. Plus `make -C next web-check` if a page changed.

**Add a product feature to Simple Hack**
1. Name it as a person would. Find the slice that owns its data in the table above (SPEC 2.1, 2.2). No owner fits → "When a change does not fit".
2. New data → a table (recipe below). New pure rule → beside its kin in `products/hack/core/rules/` (copied rules are called, never rewritten).
3. Something another slice keeps → a plug (recipe "One Hack slice needs something from another"). Never an import.
4. Routes, tools, screens, mail, jobs: the recipes below. The handler reads the request, calls one function, answers.
5. One test that names the feature, in the slice (`core/hacktest`: `k := hacktest.Start(t)`; `k.Event(t, slug, stage)`).
6. `make arch-check`; `cd next && go test ./products/hack/<slice>/...`; front-end changes: `make hack-web-check`.

**Add a route**
1. Hack: in the package's `Mount`: `r.Handle("<package>", "METHOD /path", func(w, req) error {...})`, with the path SPEC b1 gives; a page on an event's address: `r.Page`. Never `a.Routes` or `http.Handle` from a package. The router refuses a pattern registered twice.
2. The handler: the caller from core, one call to the package's function, `web.JSON` or `return web.Refuse(status, code, "One plain sentence saying how to fix it.")`.
3. The web app's call: a function in `web/hack/src/lib/client/<area>.ts` (add, never rename).
4. Platform: step 3 of the platform recipe; refusals are `web.Refuse`; then the replay (step 6).

**Add a table**
1. Owner: the one package that writes it. Hack: a slice; platform: a module.
2. Hack: `CREATE TABLE hack_<name>` in `next/products/hack/<slice>/schema.sql`, keys to `hack_events(id)` / `hack_teams(id)` `ON DELETE CASCADE`. After the switch: a new step appended to `hack.Schema` in `hack.go`, applied once (`product_schema`).
3. Platform: `CREATE TABLE` in `next/<module>/core/schema.sql` (ops: `next/core/db/schema.sql`), and for live databases bump `Version` with an `upgrades` step in `next/core/db/db.go`.
4. SQL that names it lives only in the owner. Others ask the owner: Hack through a fact in `core/plugs.go`; platform `a.People`, `a.Sites`, `a.Data`, `access.Members`, `access.TeamsOf`.
5. Who may read each column is written on the read function. A column a person typed is private by default (PRINCIPLES 13).

**Add a tool for AI apps**
1. Hack: one row, `func init() { handle("<name>", ...) }` in `next/products/hack/tools/rows_<package>.go`: the name (`hack_<verb>_<thing>`, from SPEC b1), its label (read, change, destructive, email: the four hints follow from it), a one-line description, an input schema, a declared output schema (always), and the route it replays (method, path, body). A tool never does what its route does not; if it needs more, the route gets an optional field.
2. One tool per job: no read tool whose data another tool already returns.
3. Platform: a row in `HostTools` in `next/mcp/tools.go` (`mcp.Tool{..., Route: ...}`); keep the ChatGPT kit in step (`mcp/submission_tools_test.go`).
4. Test: the tools smoke (H9) calls every row; `make arch-check` checks the row.

**Add an in-chat screen**
1. Hack: an `mcp.Screen{Name, Title, Page}` in `Screens` in `next/products/hack/tools/tools.go`, its page from the committed bundle; its app-only tools are rows with `app_only` and `_meta.ui.resourceUri` = `ui://simple-hack/<name>`, each with a handler as above.
2. Platform: `next/mcp/screens/<name>.html` + `.js` (with `shared.css`, `bridge.js`) and a row in `HostScreens` in `next/mcp/mcp.go`.
3. Test: `resources/list` and `resources/read` give it; each app-only tool answers (H10).

**Add a front-end screen**
1. `web/<app>/src/screens/<area>/<Screen>.tsx`, built only from `@kit/components/ui`, `app/states`, `src/shared/*` and token classes. No hex colours, no px font sizes, no bold below 700 px.
2. Call the service only through the client: Hack `useHack()` (`src/lib/client/<area>.ts`), Host `src/lib/api.ts`.
3. Register it: Hack `src/screens/<area>/routes.ts`; Host `src/main.tsx`. Something two areas need moves to `src/shared/` (or `web/kit`), never imported across areas.
4. Every state in `src/screens/<area>/catalogue.ts`: loading, empty, error, loaded, each dialog and step.
5. `make hack-web-accept`, look at the pictures, `make hack-web-check` (Host: `make -C next web-check`), `make arch-check`; commit source, baselines and the built dist together. `web/hack/README.md` has the details.

**Add a scheduled job**
1. Platform: `func Work(ctx, a)` in the feature, started by one `go <pkg>.Work(ctx, a)` line in `work` in `cmd/simple-host-next/main.go` (and in a product's `Jobs` if it wants it).
2. Hack: the loop goes in `next/products/hack/<slice>/jobs.go`, started from the slice's `Work`; a slice that had none gets one line in `Work` in `hack.go`.
3. Once a minute, short transactions; a rare failure logs and runs again next tick (PRINCIPLES 8). No other goroutine or ticker.
4. Test: call the job's sweep function once.

**Add an email**
1. The words go in the owning slice (copy the old text when one exists). Never "Simple Host".
2. Build `mail.Message{To, Subject, Text, HTML, Unsubscribe}`; `From` defaults to the brand sender. Send with `a.Mail.Deliver(ctx, msg)` (short form `a.Mail.Send`).
3. Mail that waits (digests, reminders) is a row in the slice's own table, sent by its job.
4. Test: `k.Mail.To(email)` reads the fake mailbox.

**Add a setting**
1. A limit is a row in `next/core/limits/limits.go`, never a setting.
2. Platform: a field in `app.Config` with its `SH_*` name and default read in `app.FromEnv` (`next/app/app.go`).
3. Product: its `SH_<PRODUCT>_*` name read once in `next/products/<p>/program.go` into the product's config struct (Hack: a field of `core.Config`, filled by `hack.Settings`, read as `core.Conf().<Field>`).
4. Never `os.Getenv` elsewhere, never a package-level `var on bool`.

**Add a NEW product** (the model: `next/app/composition_test.go`, "Bakery Box")
1. `next/cmd/simple-<p>/main.go`, a copy of `cmd/simple-hack/main.go`.
2. `next/products/<p>/program.go`: `Brand`, `Config`, `Compose` (one line per platform surface it exposes, then its own `Mount`, then `mcp.Mount(a, table)`), `Jobs`.
3. `next/products/<p>/<p>.go`: `Schema` (tables prefixed `<p>_`), `Mount`, `Work`, and the address hooks only if it has its own address shapes.
4. Its slices follow Hack's shape (`core` with its plugs, slices with `schema.sql`, `Mount`, `plugs.go`); slices import only its core.
5. A test like `composition_test.go`: its answers and mail never say Simple Host; a hidden Simple Host route answers 404.
6. No platform file changes. If one is needed, that is a platform capability first, with the replay.

**One Hack slice needs something from another**
1. Name the need as the owner would say it: a fact ("the event's tracks"), a field of the event (PATCH/GET E), or a moment ("a team was deleted").
2. Add one line to `next/products/hack/core/plugs.go`: `X = newFact[Key, Value]("name", "<owner>")`, `newSetting[T]("json_field", "<owner>")`, or a payload type and `newHook[P]("name")` with a comment naming the emitter and the subscribers. Its types live there too.
3. The owner fills it in its `plugs.go` `init`: `core.X.Provide("<owner>", fn)`, `core.X.Own("<owner>", check, apply, read)`, `core.X.On("<owner>", fn)`. A hook is emitted by the one function that performs the moment (core's own write function when the moment is a core write).
4. Owner not built yet: a clearly named placeholder in `core/pending.go`, which the owner's line replaces.
5. The reader calls `core.X.Get(ctx, a, q, key)`. Nothing else changes: no import, no stand-in file, no 501.

**Fix a bug**
1. Find the package that owns the rule: the table's owner, the package that mounts the route, the tool's row and the route it replays.
2. Write the one test that names the feature and fails ("leaving a team keeps its site").
3. Fix it in the owner. Never at the edge, never `if <this caller> { ... }`.
4. `make arch-check` and the package's tests. If the fix needs a second owner or an allowlist line, stop: next section.

## When a change does not fit

Stop before writing code. Write the design question in three lines: the feature, the rule that blocks
it, and the two ways out. Send it to the owner (or the orchestrator). If the answer changes a rule,
change `PRINCIPLES.md` (with his words and the date), this file and the guard in the same commit.
An allowlist line is never a way out on its own: it needs that rule, named in its reason.

## Temporary, and when it goes

| What | Goes when |
|---|---|
| `next/compat` (old tool names and shapes, `SH_COMPAT_UNTIL`) and `mcp.Table.Old/OldArgs` | 2026-12-25: delete the package, the fields and their allowlist lines |
| `cmd/sh-copy` and `cmd/hack-copy` once it lands (one-time data moves; exempt from the table rule) | after each switch is checked |
| The old root module (`host/`, `products/`, root `cmd/`, root `go.mod`) and its guide | at the Simple Hack switch (phase X) |
| The `next/` folder name | phase X: `git mv next/* .`; `next/web` → `pages/`, `cmd/simple-host-next` → `cmd/simple-host`; the module name `simplehost` stays, so no import changes |

## The guards

`make arch-check` (seconds, no database, no browser) runs `cd next && go test ./arch` (Go rules,
fixtures in `next/arch/testdata/` prove each fires) and `python3 scripts/arch-web/check.py`
(front-end rules; `--self-test` runs its fixtures). `make ready`, `make check`, `make hack-web-check`
and CI's `arch` job run it.
