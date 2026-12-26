import type { Site } from "@kit/admin/data";
export type { Growth, Overview, Person, Site } from "@kit/admin/data";
export const dashLink = (s: Site) => "/dashboard/sites/" + encodeURIComponent(s.owner) + "/" + encodeURIComponent(s.name);
