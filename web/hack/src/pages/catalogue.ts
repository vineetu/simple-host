// The pages the Go server writes itself (no React): the public event page in
// every stage and every Look, the marketing pages and the status pages. `make
// hack-web-pages` renders them from the product’s content and web packages,
// with historical status examples from the root module. The build puts them
// under /catalogue-pages/ (vite.config.ts), and the visual checks open them as
// they are, at the catalogue's clock.
export type PageEntry = {
  id: string;
  title: string;
  page: string;
  /** Console errors the page makes on purpose (a lookup that answers 404 on an install without it). */
  allow?: RegExp;
};

const page = (id: string, title: string, extra: Partial<PageEntry> = {}): PageEntry => ({ id, title, page: `/catalogue-pages/${id}.html`, ...extra });

const looks = ["classic", "poster", "confetti", "boardroom", "garden", "terminal"];
const lookName = (l: string) => l[0].toUpperCase() + l.slice(1);

export const pageEntries: PageEntry[] = [
  ...looks.flatMap((l) => [
    page(`event-${l}-open`, `Event page, ${lookName(l)} Look: sign-up open`),
    page(`event-${l}-results`, `Event page, ${lookName(l)} Look: results`),
  ]),
  page("event-classic-draft", "Event page: draft (organisers' preview)"),
  page("event-classic-building", "Event page: building, with the countdown"),
  page("event-classic-judging", "Event page: judging, with submissions"),
  page("event-classic-winners", "Event page: winners only"),
  page("event-classic-bare", "Event page: nothing filled in yet"),
  page("event-classic-invitation", "Event page: invitation only"),
  page("event-classic-building-apply", "Event page: applications during building"),
  page("event-takendown", "Event page: taken down"),
  page("event-unopened", "Event page: draft opened by a visitor"),
  page("event-notfound", "Event page: no such event"),
  page("home", "Home"),
  page("home-signed-in", "Home: signed in"),
  page("hackathons", "Hackathons"),
  page("get-started", "Get started"),
  page("companies", "For companies"),
  page("watch", "Watch how it works", { allow: /Failed to load resource: the server responded with a status of 404/ }),
  page("directory", "Find a hackathon"),
  page("directory-empty", "Find a hackathon: no listings"),
  page("support", "Support"),
  page("report", "Report a page"),
  page("terms", "Terms of Service"),
  page("privacy", "Privacy"),
  page("features", "Features"),
  page("setup", "Self-host setup address (404)"),
  page("notfound", "Not found (404)"),
  page("status-takendown", "Status: taken down"),
  page("status-offline", "Status: offline"),
  page("status-message", "Status: one message (a used link)"),
  page("status-error", "Status: service error"),
];
