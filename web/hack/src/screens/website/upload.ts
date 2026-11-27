// Sending bytes (a zip, a screenshot): the session cookie and X-SH-CSRF go
// with them (lib/call.ts sendBytes). A refusal is the same ApiError a JSON
// call gives; a refused session goes to sign in.
import { sendBytes } from "@/lib/call";

export function putBytes<T>(method: "PUT" | "POST", path: string, body: Blob, type: string): Promise<T> {
  return sendBytes<T>(method, path, body, type);
}

/** publishZip puts a site's zip live through the platform's publish (PUT /v1/sites/{site}) and returns the new version. */
export async function publishZip(path: string, zip: Blob): Promise<number> {
  const r = await sendBytes<{ version?: number }>("PUT", path, zip, "application/zip");
  return Number(r.version || 0);
}

/** save hands the browser a file to keep. */
export function save(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
