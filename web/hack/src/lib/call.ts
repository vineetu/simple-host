// Simple Hack's fetch adapter for the kit's Call: the platform's session
// cookie goes with every request and X-SH-CSRF with every one (writes need
// it); refusals are the platform's {code, fix}; a 401 sends the person to
// sign in. Bytes (screenshots, downloads) go through fetchBytes, signed the same way.
import { ApiError, type Call } from "@kit/api/call";
import { signedOut } from "./session";

const OFFLINE = "Cannot reach the server.";

/** refusal is the platform's {code, fix} as an ApiError (a 5xx says only to try again). */
export function refusal(status: number, data: Record<string, unknown>): ApiError {
  const code = typeof data.code === "string" && data.code ? data.code : "error";
  const msg = status >= 500 ? "Something went wrong. Try again." : typeof data.fix === "string" && data.fix ? data.fix : "Something went wrong.";
  return new ApiError(status, code, msg, data);
}

// Calls that add an event to the person's list or take one off it; the app
// re-reads the list after any of them (api.js MEMBERSHIP_MUTATIONS).
const MEMBERSHIP: [string, RegExp][] = [
  ["POST", /^\/v1\/hack\/events$/],
  ["POST", /^\/v1\/hack\/(organiser|join|judge)\/[^/]+$/],
  ["DELETE", /^\/v1\/hack\/events\/[^/]+$/],
  ["POST", /^\/v1\/hack\/events\/[^/]+\/(stage|leave)$/],
  ["DELETE", /^\/v1\/hack\/events\/[^/]+\/(people|organisers)\/[^/]+$/],
];
export const changesMembership = (method: string, path: string) => MEMBERSHIP.some(([m, re]) => m === method && re.test(path.split("?")[0]));

/** headers are what every request from this app carries: the forged-request header, and the body's type. */
export function headers(type = ""): Record<string, string> {
  const h: Record<string, string> = { "X-SH-CSRF": "1" };
  if (type) h["Content-Type"] = type;
  return h;
}

/** hackCall makes a Call; onMembership runs after a call that changed which events the person is in. */
export function hackCall(onMembership: () => void = () => {}): Call {
  return async <T,>(method: string, path: string, body?: unknown): Promise<T> => {
    let res: Response;
    try {
      res = await fetch(path, { method, credentials: "same-origin", headers: headers(body === undefined ? "" : "application/json"), body: body === undefined ? undefined : JSON.stringify(body) });
    } catch {
      throw new ApiError(0, "offline", OFFLINE);
    }
    const data = (await res.json().catch(() => ({}))) as Record<string, unknown>;
    // Admin is a server-gated document. Losing access goes back through that same gate.
    if ((res.status === 401 || (res.status === 403 && data.code === "operator_only")) && location.pathname === "/admin") {
      location.reload();
      throw refusal(res.status, data);
    }
    if (res.status === 401) {
      signedOut();
      throw new ApiError(401, "signed_out", "You are signed out.", data);
    }
    if (!res.ok) throw refusal(res.status, data);
    if (changesMembership(method, path)) onMembership();
    return data as T;
  };
}

/** sendBytes sends a file's bytes (a zip, a screenshot, an icon) and reads the JSON answer, as a call does. */
export async function sendBytes<T>(method: string, path: string, body: Blob | ArrayBuffer, type = ""): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, { method, credentials: "same-origin", headers: headers(type), body });
  } catch {
    throw new ApiError(0, "offline", OFFLINE);
  }
  const data = (await res.json().catch(() => ({}))) as Record<string, unknown>;
  if (res.status === 401) {
    signedOut();
    throw new ApiError(401, "signed_out", "You are signed out.", data);
  }
  if (!res.ok) throw refusal(res.status, data);
  return data as T;
}

/** Bytes fetches a file the person may read (a screenshot, an export) as a Blob. */
export type Bytes = (path: string) => Promise<Blob>;

export const fetchBytes: Bytes = async (path) => {
  let res: Response;
  try {
    res = await fetch(path, { credentials: "same-origin", headers: headers() });
  } catch {
    throw new ApiError(0, "offline", OFFLINE);
  }
  if (res.status === 401) {
    signedOut();
    throw new ApiError(401, "signed_out", "You are signed out.");
  }
  if (!res.ok) throw refusal(res.status, (await res.json().catch(() => ({}))) as Record<string, unknown>);
  return res.blob();
};

/** assistantStream.send posts a question list (POST E/assistant, on the session cookie). The catalogue replaces send with a fake stream. */
export const assistantStream = {
  send(path: string, body: unknown, signal: AbortSignal): Promise<Response> {
    return fetch(path, { method: "POST", credentials: "same-origin", headers: headers("application/json"), body: JSON.stringify(body), signal });
  },
};
