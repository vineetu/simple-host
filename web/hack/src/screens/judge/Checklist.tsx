// The judge's checklist card (the old checklist.js renderChecklist, judge
// side: no Not needed there).
import type { ReactNode } from "react";
import { Button } from "@kit/components/ui/button";
import { Section } from "@kit/components/ui/page-shell";
import { cn } from "@kit/lib/utils";
import { navigation } from "@/navigation.gen";
import { AppLink } from "@/app/nav";
import { actionLabel, stepDetail, type Checklist, type ChecklistItem } from "./data";

const targets = navigation.targets as readonly { id: string; action_label?: string | null }[];

function Steps({ items, list, start, filled }: { items: ChecklistItem[]; list: Checklist; start: number; filled: boolean }) {
  return (
    <ol className="m-0 list-none p-0">
      {items.map((item, k) => {
        const done = item.state === "done";
        const now = !done && list.next?.item_id === item.id;
        const detail = stepDetail(item);
        return (
          <li key={item.id} data-checklist-id={item.id} className={cn("flex min-h-14 items-center gap-3 border-b border-rule py-2 last:border-b-0")}>
            <span
              aria-hidden="true"
              className={cn(
                "grid size-7 flex-none place-items-center rounded-tag border-[1.5px] text-sm",
                done ? "border-good bg-good text-on-accent" : now ? "border-accent text-accent" : "border-rule text-ink-soft",
              )}
            >
              {done ? "✓" : start + k + 1}
            </span>
            <span className="min-w-0 flex-1">
              <span className={cn("block", now && "font-semibold")}>
                {item.label}
                {done && <span className="sr-only"> (done)</span>}
              </span>
              {detail && <span className="block text-sm text-ink-soft">{detail}</span>}
            </span>
            {!done && item.actionable && item.link?.href && (
              <Button variant={now && filled ? "primary" : "secondary"} asChild className="flex-none">
                <AppLink to={item.link.href}>{actionLabel(item, targets)}</AppLink>
              </Button>
            )}
          </li>
        );
      })}
    </ol>
  );
}

const GROUPS: [string, string][] = [
  ["earlier_required", "Earlier required"],
  ["current", ""],
  ["earlier_optional", "Earlier items"],
  ["history", "History"],
];

/** JudgeChecklist is "Your checklist": the server's items, the current ones open, earlier ones folded. */
export function JudgeChecklist({ list, primary }: { list: Checklist; primary: boolean }) {
  const items = list.items || [];
  let n = 0;
  const parts: ReactNode[] = [];
  for (const [group, label] of GROUPS) {
    const rows = items.filter((i) => (i.group || "current") === group);
    if (!rows.length) continue;
    // Only one filled button on a screen: the next step's is filled only when no hero above has one.
    const steps = <Steps key={group} items={rows} list={list} start={n} filled={primary} />;
    n += rows.length;
    parts.push(
      label ? (
        <details key={group} open={group === "earlier_required" && rows.some((i) => i.actionable && i.state !== "done")} className="mt-2">
          <summary className="flex min-h-11 cursor-pointer items-center text-ink-soft">{label}</summary>
          {steps}
        </details>
      ) : (
        steps
      ),
    );
  }
  return (
    <Section title="Your checklist" className="rounded-wobble border border-rule bg-card px-4 py-3">
      {parts}
    </Section>
  );
}
