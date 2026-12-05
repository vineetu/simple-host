# Simple Hack submission

## Listing fields

| Portal field | Value |
| --- | --- |
| Package / version | simple-hack / 1.1.0 |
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
| Release notes | Updated organiser, participant and judge workflows include deadline-based entries, team sites and in-chat judging. Team sites now have individual tools for saved rows, values, files and SQL queries. |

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

Choose **With MCP**. Enter server name **simple-hack**, URL **https://simple-hack.app/mcp**, transport **Streamable HTTP**, authentication **OAuth**, dynamic client registration, authorization code with PKCE (S256). Use discovery. The approval button reads **Connect**.

**Scan Tools** on an ordinary account should return **110 tools**, all model-visible. Two open in-chat screens (organiser and judge). Each of the 14 saved-data operations has its own schema and annotations. Three additional tools require an operator, for 113 tools in total. Paste the four annotations and their justifications from `chatgpt-app-submission.json`, keyed by scanned name.

Upload `dist/simple-hack-openai-skills.zip` on the Skills tab. The full portable package is `dist/simple-hack-openai-plugin.zip`. Three skills ship from the same source as the service’s /skills.zip. Run Hackathon guides organisers, Join Hackathon covers team entry and publishing, and Judge Hackathon covers scoring and conflicts.

## Reviewer notes

Start the connector approval flow. In the Simple Hack sign-in window, expand **Other ways to sign in**, enter the reviewer email and password from the private portal fields, then choose **Sign in**. On the approval page, choose **Connect**.

Before submission, configure `SH_REVIEW_EMAIL` and `SH_REVIEW_PASSWORD_HASH` for the prepared ordinary account and test its credentials. The reviewer can then complete approval without receiving an emailed code.

Before each review run, run `hack-review-fixtures reset` with the Simple Hack service configuration, followed by `hack-review-fixtures check`. Check prints one line for each of P1–P5. Use the free slug printed for P1 in the prompt below. Simple Hack permanently retires a deleted event’s address, so after the first Review Jam the tool suggests a numbered address.

The tool prepares review-build-day as the reviewer’s organiser-owned draft. In review-team-day, the reviewer and one sample teammate belong to Study Buddies, with a partially filled entry, an unpublished site and 30 days to build. In review-judging-day, the reviewer can score Pixel Pushers against three five-point criteria.

Event roles determine which data a tool returns. Organisers can see sign-up answers and emails, teammates can see each other’s emails, and judges can see their assigned work. If connector monitoring is enabled, AgentCat receives tool arguments, results, account identifier and timing with designated secret fields omitted. The privacy policy covers these transfers.

**Owner before submission.** Confirm publisher identity, country availability and the commerce field. Verify reviewer sign-in and fixtures, run all eight conversations in ChatGPT, record the connection and a role-specific workflow, and supply a reviewer-accessible demo URL. Verify the domain, scan the live tools and complete portal attestations. The cases below are expected behaviour.

The five positive tool sequences passed against a local rebuild. The separate model evaluation passed all 27 scenarios on each of two models. MCPJam passed protocol conformance for 2025-11-25, OAuth for 2025-06-18 and 2025-11-25, negative OAuth, host compatibility and Apps conformance. The required 2026-07-28 protocol and OAuth checks failed. Resolve that revision before marking the fixed connector check green.

## Review cases

### P1. Create a new draft event with a free slug.

**Prompt**  Create a draft hackathon called Review Jam using review-jam as its address name.

**Expected tools**  hack_create_event

**Expected result**  Creates one draft with the free slug from reset and title Review Jam. Reports its returned stage and URL. If the name is taken, offers the suggested free name and waits for approval.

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
