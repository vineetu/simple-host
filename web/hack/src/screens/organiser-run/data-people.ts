// People: the organiser's applications and everyone in the event
// (GET E/applications, GET E/people), as the old organiser-people.js reads them.

export type Application = {
  user_id: string;
  display_name: string;
  email?: string;
  status: "pending" | "approved" | "rejected" | string;
  joined_via?: "link" | "applied" | string;
  joined_at?: string;
  answers?: { prompt: string; answer?: string }[];
};

export type Person = {
  user_id: string;
  display_name?: string;
  role: "organiser" | "participant" | "judge";
  approval_status?: string;
  team?: { slug?: string; name?: string } | null;
  joined_at?: string;
};

/** One person as GET E/applications and GET E/people send them. */
type Member = { user_id: string; name?: string; email?: string; role?: string; status?: string; joined_at?: string; answers?: { prompt: string; answer?: string }[] };
const STATUS: Record<string, string> = { waiting: "pending", in: "approved", turned_down: "rejected" };

/** applicationsOf reads GET E/applications: the people who wait. */
export const applicationsOf = (r: { applications?: Member[] }): Application[] =>
  (r.applications || []).map((m) => ({ user_id: m.user_id, display_name: m.name || m.email || "Someone", email: m.email, status: STATUS[m.status || ""] || m.status || "", joined_at: m.joined_at, answers: m.answers }));

/** peopleOf reads GET E/people: the organisers, then the participants and judges. */
export const peopleOf = (r: { organisers?: Member[]; people?: Member[] }): Person[] => [
  ...(r.organisers || []).map((m) => ({ user_id: m.user_id, display_name: m.name || m.email, role: "organiser" as const })),
  ...(r.people || []).map((m) => ({ user_id: m.user_id, display_name: m.name || m.email, role: (m.role === "judge" ? "judge" : "participant") as Person["role"], approval_status: STATUS[m.status || ""], joined_at: m.joined_at })),
];

export function personCategory(p: Person): string {
  if (p.role === "organiser") return "Organiser";
  if (p.role === "judge") return "Judge";
  return "Participant";
}

export const ROLE_FILTERS = ["Everyone", "Organisers", "Participants", "Judges"] as const;
export type RoleFilter = (typeof ROLE_FILTERS)[number];

export function matchesRole(p: Person, f: RoleFilter): boolean {
  switch (f) {
    case "Everyone":
      return true;
    case "Organisers":
      return p.role === "organiser";
    case "Participants":
      return p.role === "participant";
    case "Judges":
      return p.role === "judge";
  }
}

export type AppFilters = { from: "all" | "applied" | "link"; sort: "oldest" | "newest" };
export const NO_FILTERS: AppFilters = { from: "all", sort: "oldest" };

export const filtersActive = (f: AppFilters) => f.from !== "all" || f.sort !== "oldest";

/** visibleApplications is the waiting list through the filters (the API gives them oldest first; newest is that reversed). */
export function visibleApplications(pending: Application[], f: AppFilters): Application[] {
  let out = pending.slice();
  if (f.from === "applied") out = out.filter((a) => a.joined_via !== "link");
  else if (f.from === "link") out = out.filter((a) => a.joined_via === "link");
  if (f.sort === "newest") out.reverse();
  return out;
}

/** personLine is the line under a person's name: what they are, their team, and when they joined (or applied, if not let in). */
export function personBits(p: Person, when: string): string {
  const bits = [personCategory(p)];
  const notApproved = p.approval_status === "pending" || p.approval_status === "rejected";
  if (p.approval_status === "rejected") bits.push("Not approved");
  if (p.team && (p.team.name || p.team.slug)) bits.push((p.team.name || p.team.slug)!);
  if (when) bits.push((notApproved ? "Applied " : "Joined ") + when);
  return bits.join(" · ");
}

export function removeBody(name: string, role: string): string {
  return role === "judge"
    ? name + " is removed from the event. They can rejoin with the current join link unless you regenerate it."
    : name +
        " and their team membership are removed. They can rejoin with the current join link unless you regenerate it, or apply again while applications are on — you’d decide on that application.";
}

export const rejectBody = (name: string) =>
  `${name} can't join a team or take part in this event, and you can't change this decision later. They can still leave and apply again while your event takes applications, and you'd decide again.`;
