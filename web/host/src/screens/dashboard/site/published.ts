export type PublishedFile = { path: string; bytes: number };

export const filePath = (path: string) => "/files/" + path.split("/").map(encodeURIComponent).join("/");

export function filePage(files: PublishedFile[], search: string, page: number) {
  const query = search.toLowerCase();
  const matches = files.filter((f) => f.path.toLowerCase().includes(query));
  const pages = Math.ceil(matches.length / 50);
  const index = Math.max(0, Math.min(page, pages - 1));
  const start = index * 50;
  return { rows: matches.slice(start, start + 50), index, pages, start, total: matches.length };
}

export function uploadPath(f: File) {
  return f.webkitRelativePath ? f.webkitRelativePath.split("/").slice(1).join("/") : f.name;
}

export function uploadError(files: File[], keepingHome: boolean) {
  if (!files.length) return "Choose files or a folder.";
  if (!keepingHome && !files.some((f) => uploadPath(f) === "index.html")) return "Include index.html for the home page.";
  return "";
}
