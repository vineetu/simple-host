// Sign in in every state. Signed out (GET /v1/me refused), since a
// signed-in browser goes straight on. Google and the company sign-in show
// when the page's meta tags say the install has them.
import { refuse, type Entry, type Route } from "@kit/catalogue/harness";
import { api } from "@/catalogue/fixtures";

/** out is an entry's answers with nobody signed in. */
const out = (over: Record<string, unknown> = {}): Route => api({ "/v1/me": refuse(401, "sign_in", "Sign in first."), ...over });
const meta = (name: string, content: string) => () => {
  const m = document.createElement("meta");
  m.name = name;
  m.content = content;
  document.head.append(m);
};
const toCode = [{ fill: ["#signin-email", "siti@gmail.com"] as [string, string] }, { click: "text=Continue" }];
const HOP = "/signin?hop=h-lumbung";

export const entries: Entry[] = [
  { id: "signin.email", title: "Sign in: the emailed code", url: "/signin?next=%2Fevents", api: out() },
  {
    id: "signin.reviewer",
    title: "Sign in: app-directory reviewer",
    url: "/signin?next=%2Foauth%2Fauthorize",
    api: out(),
    before: meta("sh-review", "1"),
    steps: [{ click: "details summary" }],
  },
  {
    id: "signin.password", title: "Sign in: reviewer password", url: "/signin?next=%2Foauth%2Fauthorize",
    api: out({ "POST /v1/auth/code": { sent: false, method: "password" } }),
    steps: [{ fill: ["#signin-email", "reviewer@example.test"] }, { click: "text=Continue" }],
  },
  { id: "signin.google", title: "Sign in: Google or the emailed code", url: "/signin", api: out(), before: meta("sh-google", "1") },
  { id: "signin.company", title: "Sign in: the company sign-in or the emailed code", url: "/signin", api: out(), before: meta("sh-company", "Acme SSO") },
  { id: "signin.bad-email", title: "Sign in: the email does not look right", url: "/signin", api: out(), steps: [{ fill: ["#signin-email", "siti@"] }, { click: "text=Continue" }] },
  {
    id: "signin.send-failed",
    title: "Sign in: the code could not be sent",
    url: "/signin",
    api: out({ "POST /v1/auth/code": refuse(429, "limit_sign_in_codes", "Too many codes for this email. Wait a few minutes, then ask again.") }),
    steps: toCode,
  },
  { id: "signin.code", title: "Sign in: check your email", url: "/signin", api: out(), steps: toCode },
  {
    id: "signin.code-wrong",
    title: "Sign in: the code is wrong or has run out",
    url: "/signin",
    api: out({ "POST /v1/auth/verify": refuse(401, "bad_code", "This code is wrong or has run out. Ask for a new one.") }),
    steps: [...toCode, { fill: ["#signin-code", "123456"] }],
  },
  {
    id: "signin.visitor",
    title: "Sign in: a visitor from a team site, signed out",
    url: HOP,
    api: out({ "POST /v1/auth/verify": refuse(400, "no_code", "Send your email and the code we emailed you.") }),
  },
  {
    id: "signin.visitor-continue",
    title: "Sign in: a visitor already signed in, continue or use another email for this site",
    url: HOP,
    api: api({ "POST /v1/auth/verify": { id: "u-siti", email: "siti@example.com", confirm: "lumbung--jakarta-ai-night.simple-hack.app" } }),
  },
];
