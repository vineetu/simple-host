import { afterEach, expect, test, vi } from "vitest";
import { fetchCall } from "./api";

afterEach(() => vi.unstubAllGlobals());

test("a file is sent as it is with its own type; anything else is JSON", async () => {
  const fetch = vi.fn<(path: string, init: RequestInit) => Promise<Response>>(async () => new Response("{}"));
  vi.stubGlobal("fetch", fetch);
  const sent = (n: number) => fetch.mock.calls[n][1];
  const file = new File([new Uint8Array([0, 12, 255, 31])], "a.pdf", { type: "application/pdf" });
  await fetchCall("PUT", "/x", file);
  expect(sent(0)).toMatchObject({ body: file, headers: { "Content-Type": "application/pdf" } });
  await fetchCall("PUT", "/x", { a: 1 });
  expect(sent(1)).toMatchObject({ body: '{"a":1}', headers: { "Content-Type": "application/json" } });
});
