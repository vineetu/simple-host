import { EmptyState } from "@kit/components/ui/empty-state";
import { Section } from "@kit/components/ui/page-shell";
import { Stat, Stats } from "@kit/components/ui/stat";
import { bytes, dateOf } from "@kit/lib/format";
import type { AdminData } from "./data";

const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
const monthName = (ym: string) => MONTHS[Number(ym.slice(5, 7)) - 1] + " " + ym.slice(0, 4);

export function Network({ d, hideEmpty }: { d: AdminData; hideEmpty?: boolean }) {
  const net = d.overview.network || [];
  const month = d.overview.network_month;
  if (net.length || (month && (month.bytes_in || month.bytes_out))) {
    const today = net[net.length - 1];
    const out30 = net.reduce((a, x) => a + (x.bytes_out || 0), 0);
    const in30 = net.reduce((a, x) => a + (x.bytes_in || 0), 0);
    const since = month?.since || net[0]?.day;
    return (
      <Section
        title="Network"
        count={month ? monthName(month.month) + ", UTC" : "UTC"}
        note={"Everything the service sent and received, counted as requests pass" + (since ? ", since " + dateOf(since + "T12:00:00Z") : "") + "."}
      >
        <Stats>
          {month && <Stat value={bytes(month.bytes_out)} label="Out this month" />}
          {month && <Stat value={bytes(month.bytes_in)} label="In this month" />}
          <Stat value={bytes(out30)} label="Out, last 30 days" />
          <Stat value={bytes(in30)} label="In, last 30 days" />
          {today && <Stat value={bytes(today.bytes_out)} label={"Out on " + dateOf(today.day + "T12:00:00Z")} />}
        </Stats>
      </Section>
    );
  }

  return hideEmpty ? null : <EmptyState title="No network data yet" />;
}
