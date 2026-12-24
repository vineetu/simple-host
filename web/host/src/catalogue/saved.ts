import { ApiError } from "@/lib/api";
import type { Site } from "@/screens/dashboard/data";
import type { Entry, Route, Step } from "./entries";

const columns = ["id", "name", "date", "phone", "status", "note", "visitor_id", "created_at", "updated_at"];
const first = [42, "Meera Shah", "2026-12-26", "09876543210", "Pending", "<img src=x onerror=alert(1)>", "v73", "2026-12-24T10:15:00Z", null];
const second = [41, "Arun Rao", "2026-12-27", null, "New", "A table near the window", "v72", null, null];
const error = new ApiError(403, "refused", "You can’t change this store.");

function savedApi(base: Route, site: Site, state: string): Route {
  const empty = state.endsWith("-empty");
  const rows = empty ? [] : [[...first], [...second]];
  const values = new Map<string, unknown>(empty ? [] : [["hours", { opens: "09:00" }], ["shop_name", "Meera Flowers"], ["zine", 123]]);
  const files = empty ? [] : [
    { path: "photos/kitchen.jpg", bytes: 182000, content_type: "image/jpeg" },
    { path: "receipts/a #1.pdf", bytes: 84000, content_type: "application/pdf" },
  ];
  const shop = { ...site.namespaces[0], name: "shop" };
  const held = state === "held";
  return (method, path, body) => {
    const { pathname, searchParams: q } = new URL(path, "https://example.org");
    if (pathname === "/v1/sites/recipes") return { ...site, taken_down: held, namespaces: held ? [shop] : [shop, site.namespaces[1]] };
    if (!pathname.includes("/storage/")) return base(method, path, body);
    if (state === "page-error" && q.has("after")) return error;
    if (state === "loading") return "pending";
    if (state === "error" || state === "write-error" && method === "PATCH") return error;
    if (pathname.endsWith("/query")) return { rows: columns.map((k) => [k, k === "id" ? "INTEGER" : "TEXT", Number(k === "id")]) };
    const key = decodeURIComponent(pathname.split("/").at(-1)!);
    const after = q.get("after");
    const prefix = q.get("prefix") || "";
    if (pathname.includes("/tables/")) {
      if (state === "no-id") return { columns: columns.slice(1), rows: rows.map((r) => r.slice(1)), next_after: "" };
      const draft = body as Record<string, string>;
      if (method === "POST") {
        rows.unshift(columns.map((k) => k === "id" ? 43 : draft[k] ?? null));
        return { last_insert_id: 43 };
      }
      const i = rows.findIndex((r) => r[0] === Number(key));
      if (method === "DELETE") rows.splice(i, 1);
      if (method === "PATCH") for (const k of Object.keys(draft)) rows[i][columns.indexOf(k)] = draft[k];
      if (state === "rows-page") return { columns, rows: after === "older" ? [[1, "Kiran", "2026-11-12"]] : rows, next_after: after ? "" : "older" };
      return { columns, rows, next_after: "" };
    }
    if (pathname.includes("/kv/")) {
      if (method === "PUT") values.set(key, (body as { value: unknown }).value);
      if (method === "DELETE") values.delete(key);
      const items = [...values].filter(([k]) => k.startsWith(prefix) && (prefix || (after ? k > after : k < "zine"))).map(([key, value]) => ({ key, value }));
      return { items, next_after: !after && !prefix && values.has("zine") ? "shop_name" : "" };
    }
    if (method === "DELETE") files.splice(files.findIndex((f) => decodeURIComponent(pathname).endsWith(f.path)), 1);
    if (state === "files-page" && !after) return { items: files.slice(0, 1), next_after: "photos/kitchen.jpg" };
    return { items: files.filter((f) => f.path.startsWith(prefix) && f.path > (after || "")), next_after: "" };
  };
}

export function savedEntries(base: Route, site: Site): Entry[] {
  const entry = (id: string, title: string, ...steps: Step[]): Entry => ({
    id: id ? "site-data-" + id : "site-data", title, url: "/dashboard/sites/ana/recipes#data", api: savedApi(base, site, id), steps,
  });
  const click = (label: string) => ({ click: "text=" + label });
  const rows = click("Show rows");
  const view = click("View");
  const values = { click: 'button[aria-label="Values"]' };
  const files = { click: 'button[aria-label="Stored files"]' };
  const actions = { click: 'button[aria-label$=" in shop"]' };
  const upload = click("Upload file");
  const choose: Step = { files: ["input[type=file]", [{ name: "kitchen.jpg", size: 82000, type: "image/jpeg" }]] };
  return [
    entry("", "Saved data"),
    entry("loading", "Loading rows", rows),
    entry("error", "Rows refused", rows),
    entry("held", "Stored files while taken down", files),
    entry("rows", "Bookings", rows),
    entry("rows-empty", "Empty bookings", rows),
    entry("no-id", "View only rows", rows, view),
    entry("rows-page", "Older bookings", rows, click("Next")),
    entry("view", "Booking details", rows, view),
    entry("edit", "Edit booking", rows, view, click("Edit row")),
    entry("write-error", "Booking change refused", rows, view, click("Edit row"), { fill: ["#column-3", "Confirmed"] }, click("Save")),
    entry("undo", "Booking saved", rows, view, click("Edit row"), { fill: ["#column-3", "Confirmed"] }, click("Save")),
    entry("add", "Add booking", rows, click("Add row")),
    entry("row-menu", "Booking actions", rows, view, actions),
    entry("row-delete", "Delete booking", rows, view, actions, click("Delete row")),
    entry("values", "Values", values),
    entry("page-error", "Later page refused", values, click("Next")),
    entry("values-page", "Later values", values, click("Next")),
    entry("values-empty", "Empty values", values),
    entry("value-add", "Add value", values, click("Add value")),
    entry("value-missing", "Missing name", values, click("Add value"), { click: "[role=dialog] button[type=submit]" }),
    entry("value-duplicate", "Name taken", values, click("Add value"), { fill: ["#value-name", "zine"] }, { click: "[role=dialog] button[type=submit]" }),
    entry("value-json", "Edit JSON", values, click("Edit")),
    entry("value-text", "Edit plain text", values, { click: "text=Edit@1" }),
    entry("value-invalid", "Invalid JSON", values, { click: "text=Edit@1" }, { select: ["#value-format", "json"] }, click("Save")),
    entry("value-menu", "Value actions", values, actions),
    entry("value-delete", "Delete value", values, actions, click("Delete value")),
    entry("files", "Stored files", files),
    entry("files-page", "Later files", files, click("Next")),
    entry("files-empty", "Empty files", files),
    entry("upload", "Upload a file", files, upload),
    entry("upload-chosen", "File chosen", files, upload, choose),
    entry("upload-error", "No file chosen", files, upload, click("Upload")),
    entry("upload-path", "Invalid file path", files, upload, choose, { fill: ["#file-path", "../file"] }, click("Upload")),
    entry("replace", "Replace a file", files, upload, choose, { fill: ["#file-path", "photos/kitchen.jpg"] }, click("Upload")),
    entry("file-menu", "File actions", files, actions),
    entry("file-delete", "Delete stored file", files, actions, click("Delete file")),
  ];
}
