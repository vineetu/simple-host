import { readFileSync } from "node:fs";
import type { Page } from "@playwright/test";

declare global {
  interface Window { callScreenTool(name: string, args: Payload): Promise<Payload> }
}

export const screenshot = "iVBORw0KGgoAAAANSUhEUgAAAHgAAABACAIAAABeLyRFAAAAnUlEQVR42u3csQ2AIBRAQTFOxih0TkTnKKzBCAxB4w4mENR7PQWXHwINoba+aXw7AtCgBRo0aIEGLdCrdvx58ymXx2uvM5poRwdogQYt0KBBCzRovfwJPvNlbKIdHQINWqBBg9bge/Qnr7cmGrRAgxZo0KAFGrRAgwYt0KBBIwANWqBBgxZo0AINGrRmFHzHZqJBCzRo0AINWqBX7QYGtw73Txnt2gAAAABJRU5ErkJggg==";

export type Payload = Record<string, unknown>;
const fixture = new URL("../../../next/products/hack/tools/screens/", import.meta.url);
const source = (file: string) => readFileSync(new URL(file, fixture), "utf8");

export async function openCard(page: Page, name: string, initial: Payload, tools: Record<string, Payload>, theme: string, live = false) {
  const prefix = "hack-" + name;
  const html = source(prefix + ".html").replaceAll("__NONCE__", "test-nonce")
    .replace("__ORIGIN__", "https://hack.test")
    .replace("__STYLE__", () => source(prefix + "-kit.css") + source("host.css"))
    .replace("__BRIDGE__", () => source("bridge.js"))
    .replace("__BUNDLE__", () => source(prefix + "-bundle.js"))
    .replace("__VIEW__", () => source(prefix + "-view.js"));
  await page.route("https://frame.test/**", (r) => r.fulfill({ contentType: "text/html", body: html }));
  if (live) await page.route("https://frame.test/host", r => r.fulfill({ contentType: "text/html", body: "<!doctype html><body></body>" }));
  await page.goto(live ? "https://frame.test/host" : "about:blank");
  await page.evaluate(({ initial, tools, theme, live, name }) => {
    const frame = document.createElement("iframe");
    frame.style.cssText = "border:0;width:100%;height:95vh";
    window.addEventListener("message", async ({ data, source }) => {
      if (source !== frame.contentWindow) return;
      const send = (msg: Record<string, unknown>) => frame.contentWindow!.postMessage({ jsonrpc: "2.0", ...msg }, "*");
      switch (data.method) {
        case "ui/initialize":
          send({
            id: data.id, result: {
              hostContext: {
                theme, displayMode: "inline", availableDisplayModes: ["inline", "fullscreen"],
                styles: { variables: { "--color-background-primary": theme === "dark" ? "#171717" : "#ffffff", "--color-text-secondary": theme === "dark" ? "#dddddd" : "#333333" } }
              }
            }
          }); break;
        case "ui/notifications/initialized":
          send({ method: "ui/notifications/tool-result", toolName: "hack_show_" + name, params: live ? await window.callScreenTool("hack_show_" + name, initial) : { structuredContent: initial } }); break;
        case "ui/request-display-mode":
          send({ id: data.id, result: { mode: data.params.mode } }); break;
        case "tools/call":
          if (live) {
            send({ id: data.id, toolName: data.params.name, result: await window.callScreenTool(data.params.name, data.params.arguments) });
          } else {
            send({ id: data.id, result: { structuredContent: tools[data.params.name] || {} } });
          }
          break;
        case "ui/update-model-context":
        case "ui/open-link":
          send({ id: data.id, result: {} }); break;
      }
    });
    document.body.append(frame);
    frame.src = "https://frame.test/screen";
  }, { initial, tools, theme, live, name });
  return page.frameLocator("iframe");
}
