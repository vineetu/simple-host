// Entry in every state: loading, no team, did not load, missing lines,
// ready, a refused save, the rules asking for more, each dialog, and the
// read-only states after the deadline.
import { refuse, type Entry } from "@kit/catalogue/harness";
import { api } from "@/catalogue/fixtures";
import { LUMBUNG, on } from "../team/catalogue";
import type { EntryData } from "./data";

const SLUG = "jakarta-ai-night";
const url = `/e/${SLUG}/team?s=entry`;
const E = "/v1/hack/events/" + SLUG;
const ENTRY = E + "/entry";
const RUBRIC = E + "/rubric";

const rubric = {
  criteria: [
    { name: "Problem", description: "Is it a real problem, for real people?", max_points: 10 },
    { name: "Execution", description: "Does it work today?", max_points: 10 },
    { name: "Design", max_points: 5 },
  ],
};
const rules = { fields: { problem: "required", tagline: "required", audience: "optional", track: "required", tools: "required", maturity: "required", video_url: "one_of", site: "one_of", code_url: "optional", screenshot: "optional", description: "optional" }, summary: "a video or a published website" } as const;

const draft: EntryData = {
  editable: true,
  status: "missing",
  complete: false,
  missing: ["tools", "one_of"],
  progress: { steps: [{ id: "summary", filled: 5, of: 6 }] },
  rules,
  site: { exists: false },
  entry: {
    title: "Rice Ledger",
    problem: "Village co-ops lose track of who lent what.",
    tagline: "A shared ledger farmers keep by voice message.",
    audience: "Rice co-ops in West Java",
    track: { slug: "food", name: "Food" },
    tools: [],
    maturity: "partial",
    video_url: "",
    code_url: "",
    description: "",
    has_screenshot: false,
    updated_at: "2026-11-20T09:00:00Z",
  },
};
const ready: EntryData = {
  ...draft,
  status: "ready",
  complete: true,
  missing: [],
  progress: { steps: [{ id: "summary", filled: 6, of: 6 }] },
  site: { exists: true, live_version: 3 },
  entry: { ...draft.entry, tools: ["Claude", "Google Sheets", "Whisper"], maturity: "working", video_url: "https://youtu.be/abc", has_screenshot: true },
};

const submitted: EntryData = { ...ready, entry: { ...ready.entry, submitted_at: "2026-11-20T09:10:00Z" } };

const page = (entry: unknown, o: Record<string, unknown> = {}) => api({ ["GET " + E]: on(LUMBUNG), [ENTRY]: entry, [RUBRIC]: rubric, ...o });
const closed = (data: EntryData, published = false) => page({ ...data, editable: false }, { ["GET " + E]: on({ ...LUMBUNG, frozen: true }, published ? "results" : "judging", {}, { results_published: published }) });

export const entries: Entry[] = [
  { id: "participant-entry.ask", title: "Ask about your entry", url, api: page(draft, { [E + "/assistant"]: { enabled: true, remaining_today: 10 } }), steps: [{ click: "[data-tour='assistant']" }] },
  { id: "participant-entry.submitted", title: "Entry: submitted", url, api: page(submitted) },
  { id: "participant-entry.loading", title: "Entry: loading", url, api: page("pending") },
  { id: "participant-entry.no-team", title: "Entry: no team yet", url, api: page(refuse(409, "no_team", "Join or start a team first."), { ["GET " + E]: on(null) }) },
  { id: "participant-entry.error", title: "Entry: did not load", url, api: page(refuse(500, "error", "Something went wrong. Try again.")) },
  {
    id: "participant-entry.long-summary",
    title: "Entry: reviewing long summary lines",
    url,
    api: page(draft),
    steps: [
      { fill: ["#en-problem", "Village co-ops lose track of who lent what when several farmers share the same tools."] },
      { fill: ["#en-tagline", "Farmers record tools on loan by leaving a voice message in a shared ledger."] },
    ],
  },
  { id: "participant-entry.draft-missing", title: "Entry: lines missing", url, api: page(draft) },
  { id: "participant-entry.draft-ready", title: "Entry: ready (no rubric)", url, api: page(ready, { [RUBRIC]: { criteria: [] } }) },
  {
    id: "participant-entry.save-refused",
    title: "Entry: a save refused on one line",
    url,
    api: page(draft, { [`PUT ${ENTRY}`]: refuse(400, "invalid_url", "invalid url") }),
    steps: [{ fill: ["#en-video_url", "youtube dot com"] }, { click: "text=Save changes" }],
  },
  { id: "participant-entry.tools", title: "Entry: tools typed and suggested", url, api: page(draft), steps: [{ click: "text=+ Claude" }, { click: "text=+ Figma" }, { fill: ["#en-tools-input", "Whisp"] }] },
  { id: "participant-entry.tightened", title: "Entry: the rules ask for more now", url, api: page({ ...ready, status: "missing", complete: false, missing: ["code_url"] }) },
  { id: "participant-entry.remove-screenshot", title: "Entry: remove the screenshot", url, api: page(ready), steps: [{ click: "text=Remove screenshot" }] },
  { id: "participant-entry.closed-submitted", title: "Entry: past the deadline, ready", url, api: closed({ ...submitted, refusal: "submissions_closed" }) },
  { id: "participant-entry.results-published", title: "Entry: results are out", url, api: closed(submitted, true) },
  { id: "participant-entry.closed-incomplete", title: "Entry: past the deadline, incomplete", url, api: closed({ ...draft, status: "incomplete", refusal: "submissions_closed" }) },
  { id: "participant-entry.closed-nothing", title: "Entry: nothing entered by the deadline", url, api: closed({ status: "incomplete", refusal: "submissions_closed", rules, entry: {} }) },
];
