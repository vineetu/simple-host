import { Box } from "@/shared/Box";
import { useHack } from "@/lib/client";

export default function Beta() {
  const hack = useHack();
  return <Box className="text-ink" style={{ color: "var(--ink)" }}>{hack.name}</Box>;
}
