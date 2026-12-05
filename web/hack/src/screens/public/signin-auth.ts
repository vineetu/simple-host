// How the sign-in screen talks to /v1/auth: plain requests with X-SH-CSRF
// and the session cookie, but no signed-out handling (a 401 here is a wrong
// code, not a signed-out session). The catalogue's fixtures stand in through its Call.
import { useMemo } from "react";
import { ApiError, useApi, type Call } from "@kit/api/call";
import * as auth from "@/lib/client/auth";
import * as me from "@/lib/client/me";
import { headers, refusal } from "@/lib/call";

type Arrival = { url: (u: string) => string };
/** arrival carries the visit's attribution onto a URL (the server's /arrival.js), when it is loaded. */
export const arrival = (u: string) => ((window as unknown as { SHArrival?: Arrival }).SHArrival?.url(u) ?? u);

/** plain is a Call with no signed-out handling; a refusal keeps its whole body. */
export const plain: Call = async <T,>(method: string, path: string, body?: unknown): Promise<T> => {
  let res: Response;
  try {
    res = await fetch(path, { method, credentials: "same-origin", headers: headers(body === undefined ? "" : "application/json"), body: body === undefined ? undefined : JSON.stringify(body) });
  } catch {
    throw new ApiError(0, "network", "Failed to fetch");
  }
  const data = (await res.json().catch(() => ({}))) as Record<string, unknown>;
  if (!res.ok) throw refusal(res.status, data);
  return data as T;
};

const inCatalogue = () => /\/catalogue\.html$/.test(location.pathname);

/** useAuth is the sign-in calls, on plain requests (or the catalogue's fixtures). */
export function useAuth() {
  const fixtures = useApi();
  return useMemo(() => {
    const call = inCatalogue() ? fixtures : plain;
    return {
      review: (email: string, password: string) => auth.review(call, email, password),
      requestCode: (email: string) => auth.requestCode(call, email),
      verify: (body: Parameters<typeof auth.verify>[1]) => auth.verify(call, body),
      /** who is the person this browser is signed in as, or null. */
      who: () => me.get(call).catch(() => null),
    };
  }, [fixtures]);
}
