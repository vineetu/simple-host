export type RecordRow = Record<string, unknown>;
export const automatic = new Map([
  ["id", "ID"], ["visitor_id", "Visitor ID"], ["created_at", "Created"], ["updated_at", "Updated"],
]);
export const rowFields = (row: RecordRow) => Object.keys(row).filter((k) => !automatic.has(k));
export const valueText = (v: unknown, pretty = false) => typeof v === "string" ? v : JSON.stringify(v, null, pretty ? 2 : undefined);
export const parseValue = (text: string, json: boolean): unknown => json ? JSON.parse(text) : text;
export const fieldText = (v: unknown) => v == null ? "" : valueText(v);

export function changes(row: RecordRow, draft: RecordRow) {
  const keys = rowFields(draft).filter((k) => fieldText(row[k]) !== fieldText(draft[k]));
  const pick = (source: RecordRow) => Object.fromEntries(keys.map((k) => [k, source[k]]));
  return { patch: pick(draft), before: pick(row) };
}

export function summary(row: RecordRow) {
  const keys = rowFields(row);
  const title = keys.find((k) => fieldText(row[k]).trim());
  const rest = keys.filter((k) => k !== title);
  const status = rest.find((k) => k.toLowerCase() === "status");
  if (status && rest.indexOf(status) > 1) rest[1] = status;
  return [title, ...rest.slice(0, 2)];
}

export function filePath(name: string) {
  const parts = name.split("/");
  if (!name.trim() || name.includes("\\") || parts.some((s) => !s || s === "." || s === "..")) return null;
  return parts.map(encodeURIComponent).join("/");
}
