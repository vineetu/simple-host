import type { ScreenDef } from "@/routes/registry";

export const screens: Record<string, ScreenDef> = {
  admin: { kind: "home", title: "Admin", load: () => import("./Admin") },
};
