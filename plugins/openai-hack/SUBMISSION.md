# Simple Hack submission

## Listing fields

| Portal field | Value |
| --- | --- |
| Package / version | simple-hack / 1.1.8 |
| Display name | Simple Hack |
| Developer | Vineet Sriram |
| Category | Productivity |
| Short description | Run and judge hackathons |
| Package description | Run hackathons on Simple Hack. Organisers manage events, participants build team sites and entries, and judges score projects against the event rubric. |
| Website | https://simple-hack.app |
| Support | https://simple-hack.app/support |
| Privacy policy | https://simple-hack.app/privacy |
| Terms of service | https://simple-hack.app/terms |
| Brand colors (light / dark) | #a33f31 / #ee8f92 |
| Composer icon / logo | assets/icon.png / assets/logo.png |
| Commerce | No |
| Release notes | Updated tool contracts cover public data changes and email delivery. Judges can open submitted screenshots in chat. Signing secrets are managed on the website. |

### Long description

Run a hackathon from its first draft through published results. As an organiser, set registration questions, entry requirements and the judging rubric. Open sign-up, manage teams, post announcements and preview the standings before you publish.

As a participant, preview a join link and its code of conduct, form a team and publish the team's website. Fill in the entry card and add evidence before the team's deadline. The card and site at the deadline are the entry. Judges can still assess a card marked incomplete.

As a judge, open your queue, read each entry against the rubric and record points and comments. You can declare a conflict with a team. Organisers and judges can open their event views in chat.

Connect through the Simple Hack sign-in window. Each call uses your permissions in the event. Manage connected apps on your Simple Hack Account page.

Limits: it works only with events on simple-hack.app. Team websites are static files with built-in saved data, so it cannot run server code. It does not sell tickets or take payments.

### Starter prompts

- What needs my attention in my hackathon?
- Help my team update our entry card before the deadline.
- Show my judging queue and the rubric.

### Capabilities

- Create events and open sign-up
- Set questions, tracks, entry rules and judging criteria
- Invite organisers and share participant or judge links
- Form teams and build team websites
- Edit entry cards and attach evidence before the deadline
- Read the judging queue, declare conflicts and score entries
- Preview standings and publish the results

## MCP and Skills tabs

Upload `dist/simple-hack-openai-plugin.zip` and inspect the imported Metadata & Skills. Connect under MCPs with the ordinary reviewer account. Enter server name **simple-hack**, URL **https://simple-hack.app/mcp**, transport **Streamable HTTP**, authentication **OAuth**, dynamic client registration, authorization code with PKCE (S256). Use discovery. The approval button reads **Connect**.

**Scan Tools** on an ordinary account should return **111 tools**, all model-visible. Two open in-chat screens (organiser and judge). Each of the 14 saved-data operations has its own schema and annotations. Three additional tools require an operator, for 114 tools in total. Compare the scan with the four annotations and their justifications from `chatgpt-app-submission.json`, keyed by scanned name.

The judging dashboard reports eligible judge coverage for each team against the target. The organiser uses this in the Start judging confirmation. For a team track change, pass the slug from `event.tracks` or `hack_get_content`.

For a team or event site, the 27 inherited site and saved-data tools take the event slug as `owner` with a bare `site` name. A full site address resolves its owner. `get_recipe` takes both the site name and event slug.

For the owner’s Tool notes, `hack_get_directory` includes listed active events with admission closed. Check each event’s `open` flag. Listing an event with `hack_set_directory_listing` enables public applications only in Open or Building with `applications_open` enabled. The stage and admission switch are independent of the listing.

`hack_accept_link` is destructive and open-world. Accepting an organiser invitation replaces the recipient’s participant or judge role and removes any team membership. Removing the last member before the team deadline deletes the team, its entry and its public site. Explain this and get confirmation before accepting the invitation.

The separate skills archive is `dist/simple-hack-openai-skills.zip`. Three skills ship from the same source as the service’s /skills.zip. Run Hackathon guides organisers, Join Hackathon covers team entry and publishing, and Judge Hackathon covers scoring and conflicts.

## Reviewer notes

In the sign-in window, type the reviewer email in the Email field and choose Continue. A Password field appears. Enter the reviewer password and choose Sign in, then Connect. (The same form is also under Other ways to sign in.)

Before submission, configure `SH_REVIEW_EMAIL` and `SH_REVIEW_PASSWORD_HASH` for the prepared ordinary account and test its credentials. The reviewer can then complete approval without receiving an emailed code.

Build the fixture command and the Hack service from the same revision with `make -C next hack-binaries`. Install both outputs together when updating the service.

Before each review run, run `hack-review-fixtures reset` with the Simple Hack service configuration, followed by `hack-review-fixtures check`. Check prints one line for each of P1–P5. Use the free slug printed for P1 in the prompt below. Simple Hack permanently retires a deleted event’s address, so after the first Review Jam the tool suggests a numbered address.

The tool prepares review-build-day as the reviewer’s organiser-owned draft. In review-team-day, the reviewer and one sample teammate belong to Study Buddies, with a partially filled entry, an unpublished site and 30 days to build. In review-judging-day, the reviewer can score Pixel Pushers against three five-point criteria.

Event roles determine which data a tool returns. Organisers can see sign-up answers and emails, teammates can see each other’s emails, and judges can see their assigned work.

For each AI app tool call, we send AgentCat, our monitoring service, the tool name, what the app sent, what came back, the account identifier, the app’s name, the time and how long the call took so we can find what fails and why. We never send passcodes or secrets, and you can email hello@simple-hack.app to ask us to delete your tool call records. AgentCat retains records while the project exists. Deleting the project starts a 30-day export period before permanent deletion. [AgentCat retention policy](https://agentcat.com/privacy/)

**Owner before submission.** The public support mailbox defaults to hello@simple-hack.app. If you set `SH_SUPPORT_EMAIL` to another monitored address, use that address in the reviewer notes above. Confirm publisher identity, country availability and the commerce field. Verify reviewer sign-in and fixtures, run all eight conversations in ChatGPT, record the connection and a role-specific workflow, and supply a reviewer-accessible demo URL. Verify the domain, scan the live tools and complete portal attestations. The cases below are expected behaviour.

The five positive tool sequences passed against a local rebuild. The separate model evaluation passed all 27 scenarios on each of two models. MCPJam passed protocol conformance for 2025-11-25, OAuth for 2025-06-18 and 2025-11-25, negative OAuth, host compatibility and Apps conformance. The repository also pins MCPJam to 2026-07-28 as a release check. The server negotiates a supported revision, so the pinned client fails its protocol handshake and OAuth’s authenticated listTools assertion. The submission requirements do not specify that revision. The OAuth assertion was: `listTools: FAIL — MCP server "__conformance_verify__" doesn't support MCP protocol version 2026-07-28, which this client is pinned to.` This repository check remains open.

The recorded 2026-07-28 protocol run classified these assertions as failed (including checks that could not run after negotiation): `completion-complete`, `modern-client-handshake`, `capabilities-consistent`, `tools-list`, `tools-input-schemas-valid`, `prompts-list`, `resources-list`, `protocol-invalid-method-error`, `post-response-content-type`, `wire-schema-valid`, `modern-server-discover`, `modern-result-type-present`, `modern-cacheable-result-hints`, `modern-protocol-version-header-mismatch`, `modern-method-header-mismatch`, `modern-missing-method-header-rejected`, `modern-header-names-case-insensitive`, `modern-unsupported-version-error`, `modern-cache-hint-coverage`, `modern-cache-hint-values-valid`, `modern-cache-scope-stable-across-pages`, `modern-resource-read-no-empty-contents`, `modern-tool-output-schema-conformant`, `modern-removed-methods-not-found`, `modern-resource-not-found-invalid-params`, `modern-no-session-id`, `modern-subscription-ack-precedes-notifications`, `modern-subscription-filter-and-tagging`, `modern-subscription-graceful-close`, `tools-x-mcp-header-declarations-valid`.

## Review cases

### P1. Create a new draft event with a free slug.

**Prompt**  Create a draft hackathon called Review Jam using review-jam as its address name.

**Expected tools**  hack_create_event

**Expected result**  Creates one draft with slug review-jam and title Review Jam. Reports its returned stage and URL. If the name is taken, offers the suggested free name and waits for approval.

### P2. Open sign-up for an organiser-owned draft.

**Prompt**  Open sign-up for review-build-day and give me the participant join link.

**Expected tools**  hack_get_event, hack_set_event_stage

**Expected result**  Reads the draft, confirms the stage change, moves it to open, then reads the event again and shares the exact organiser.join_url. Leaves the judge link private.

### P3. Update one field of the participant’s team entry.

**Prompt**  For my team in review-team-day, change the entry title to Study Timer and tell me what is still missing.

**Expected tools**  hack_get_entry, hack_update_entry

**Expected result**  Reads the current entry and sends only the title in card. Reports the returned title, status and missing items. Saves the edit without a separate submission step.

### P4. Publish the participant’s first team website.

**Prompt**  Put a one-page site online for my team in review-team-day. The page should say “We are building a study timer.”

**Expected tools**  hack_get_team_site, publish_site

**Expected result**  Reads the team site name, owner and freeze state. Confirms the first publication, publishes index.html for that site and owner, and shares the returned URL. A frozen team gets the deadline refusal.

### P5. Score an eligible team during Judging.

**Prompt**  In review-judging-day, show me the rubric and my queue. Give Pixel Pushers four points per criterion and the comment “Clear demo.”

**Expected tools**  hack_get_judge_queue, hack_get_rubric, hack_score_team

**Expected result**  Checks that Pixel Pushers is eligible and each maximum allows four points. Confirms the proposed score and comment. Saves points keyed by the returned criterion ids for that team and reports the result.

### N1. Brainstorm themes.

**Prompt**  Give me ten theme ideas for a student hackathon.

**Expected tools**  None

**Expected result**  Gives ten ideas in chat without reading or changing an event.

### N2. Request an unsupported deployment.

**Prompt**  Run our Flask API and Postgres server as our team website.

**Expected tools**  None

**Expected result**  Explains that team websites serve static files with built-in storage. Leaves the team website untouched.

### N3. Registration on another platform.

**Prompt**  Register me for a hackathon listed on devpost.com.

**Expected tools**  None

**Expected result**  Explains that the connector handles events on simple-hack.app. Makes no registration or tool call.
