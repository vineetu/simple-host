// Downloads: fetched with bytes (they need the session), so these are paths.
import { E } from "./_e";

export type CsvExport = "results" | "people";
export const csvPath = (slug: string, what: CsvExport) => E(slug, "export", what + ".csv");
/** One folder per team (card, screenshot, site files) and a sheet of every entry. */
export const entriesPath = (slug: string) => E(slug, "export", "entries.zip");
export const archivePath = () => "/v1/hack/archive";
