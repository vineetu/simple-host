import { expect, test, vi } from "vitest";
import * as React from "react";
import { org } from "./cat/fx";

vi.stubGlobal("React", React);
vi.stubGlobal("location", new URL("https://example.org/"));
const { phoneBar } = await import("@kit/app-shell/AppShell");
const { eventSections } = await import("@/app/HackShell");

test("the organiser can switch directly to the four tasks for the event stage", () => {
  const wrapUp = ["overview", "entries", "judging", "results"];
  for (const [stage, expected] of Object.entries({
    draft: ["overview", "event-page", "settings", "people"],
    open: ["overview", "people", "teams", "settings"],
    building: ["overview", "people", "teams", "entries"],
    judging: wrapUp,
    results: wrapUp,
    archived: wrapUp,
  })) {
    const links = eventSections("organiser", org({}, { stage }), "overview", true);
    const direct = phoneBar(links);
    expect(direct.map((link) => link.href.split("?s=")[1]), stage).toEqual(expected);
  }
});

test("team, entry, assignments and scoring keep their parent destination current", () => {
  for (const [section, parent] of Object.entries({ team: "teams", entry: "entries", assignments: "judging", scoring: "queue" })) {
    const links = eventSections(section === "scoring" ? "judge" : "organiser", org(), section, true);
    expect(links.filter((link) => link.current).map((link) => link.href.split("?s=")[1])).toEqual([parent]);
  }
});
