# CLAUDE.md

Rules for any AI agent changing this repository.

## Before you write code

1. Read `ARCHITECTURE.md` (the map, the rules, one recipe per kind of change), then `PRINCIPLES.md`
   (the owner's design rules). For Simple Hack work, also `web/hack/README.md` for screens.
2. Say where the change belongs before writing it: the package that owns the data or the rule,
   and the recipe you will follow. If no package owns it, or the recipe does not fit, stop and
   follow "When a change does not fit" in `ARCHITECTURE.md`.
3. Follow the recipe step by step, naming the exact files it names. Copy the nearest neighbour.

## Never

- Never add a special case (`if <this caller>`), a second way of doing something the platform
  already does, or a line in `next/arch/allow.txt` / `scripts/arch-web/allow.txt` without a reason
  and the owner's rule that permits it. Lowering a count there is always welcome.
- Never put product words or "Simple Host" in platform code; never import one product from another.
- Never touch the live services: no deploy, no `systemctl`, no nginx, no production database,
  no `sudo`, never read `/etc/*.env`, never print a secret. Do not push unless asked.
- Never skip hooks or checks.

## Before you commit

- `make arch-check` (seconds) must pass. Its failures name the rule, the file:line and the recipe.
- Then the package's tests (`cd next && go test ./<package>/...`) and, for screens,
  `make hack-web-check` (Simple Host: `make -C next web-check`).
- Commit messages are plain sentences saying what changed.

## Work on the old root module

`host/`, `products/` and the root `cmd/` still run the live services until the switch. Their working
rules, deploy runbook and hard rules are in `docs/architecture/root-module-claude.md`; read it before
changing anything there.
