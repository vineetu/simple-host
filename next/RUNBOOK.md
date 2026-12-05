# Simple Host (next): runbook

One Go binary, `cmd/simple-host-next`, behind nginx (hosted) or Caddy (self-hosted Compose).
It serves the platform (`SH_APP_DOMAIN`), every site address and the public pages itself.

## Settings (environment)

| Name | What it is | Default |
|---|---|---|
| `SH_ADDR` | Where to listen | `127.0.0.1:8095` |
| `DATABASE_URL` | Postgres; tables are made on an empty database at start | (required) |
| `SH_DATA_DIR` | Site versions, namespace SQLite files, file stores, exports, `certs/` | `/srv/simple-host-next` |
| `SH_APP_DOMAIN` | The service's own host; older accounts' `site.handle.<this>` and short names | `simple-host.app` |
| `SH_SITE_DOMAIN` | New accounts' `site--handle.<this>` | `simple-host.site` |
| `PASSCODE_ENC_KEY` | base64 of 32 bytes; the SAME key as the old service, so passcodes carry | (required) |
| `RESEND_API_KEY` | Resend key for sign-in codes, export links, idle-site emails | (none: no mail) |
| `MAIL_FROM` | Sender | `Simple Host <hello@simple-host.app>` |
| `SH_MAIL_URL` | Resend's address (a fake in tests) | `https://api.resend.com/emails` |
| `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET` | The platform's one spam-check key pair | (none: spam check off) |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Google sign-in; the button is hidden when unset | (off) |
| `COMPANY_CLIENT_ID`, `COMPANY_CLIENT_SECRET`, `COMPANY_AUTH_URL`, `COMPANY_TOKEN_URL`, `COMPANY_USER_URL` | A company's own sign-in (self-hosted) | (off) |
| `ACME_EAB_GOOGLE`, `ACME_EAB_ZEROSSL` | `<key id>:<base64url HMAC>` for the 2nd and 3rd certificate issuer | (that issuer skipped) |
| `SH_VAPID_KEY` | base64url of a P-256 private key: browser push | (push off) |
| `AGENTCAT_PROJECT_ID`, `SH_AGENTCAT_URL` | AgentCat receives every tool call | (off) / AgentCat's public events URL |
| `SH_SELF_HOSTED` | `1`: first-run `/setup`, operator makes accounts | (hosted) |
| `CF_ZONE_ID`, `CF_API_TOKEN` | Cloudflare in front of `*.SH_SITE_DOMAIN` (see Cloudflare below) | (off) |
| `SH_CF_API_URL` | Cloudflare's API (a fake in tests) | `https://api.cloudflare.com/client/v4` |
| `SH_COUNTRY_FILE` | IP-to-country file, MaxMind `.mmdb` (the box's DB-IP `dbip-city-lite.mmdb` works), for the admin world map | (no countries) |
| `SH_OPENAI_CHALLENGE` | Exact plain-text domain verification token served at `/.well-known/openai-apps-challenge` on the app domain | (unset returns 404) |
| `SH_REVIEW_EMAIL`, `SH_REVIEW_PASSWORD_HASH` | The plugin reviewer's password sign-in: one non-operator account, shown as "Other ways to sign in" on `/signin` only on the way to approving an AI app; 10 tries per 15 minutes per address and in all. Old `REVIEW_ACCOUNT_EMAIL` / `REVIEW_ACCOUNT_PASSWORD_HASH`, same values. New hash: `printf '%s\n' "$PW" \| simple-host-next review-hash` (16+ characters) | (off) |

Fixed, not settings: the limits table (`core/limits`), Let's Encrypt → Google → ZeroSSL
directories, Turnstile and dns.google addresses, the Meta Muse client.
The operator is `people.operator` (carried by the copy tool; on a self-hosted install, `/setup`).

## Run it

```sh
cd next && go build -o simple-host-next ./cmd/simple-host-next
DATABASE_URL=postgres://… PASSCODE_ENC_KEY=… RESEND_API_KEY=… SH_COUNTRY_FILE=/srv/simple-host/geoip/dbip-city-lite.mmdb ./simple-host-next
curl -s -H 'Host: simple-host.app' http://127.0.0.1:8095/healthz     # {"ok":true}
```
Tests: `go test ./...` (one throwaway Postgres in docker on 127.0.0.1:54329, or `SH_TEST_POSTGRES`).
Self-hosted: `web/selfhost/compose.yaml` and `.env.example`; `docker compose up -d`, then open `https://DOMAIN/setup` and enter the setup code the service printed in its log (`docker compose logs`).

## What the web server must do

- Terminate HTTPS and forward every host to `SH_ADDR`, keeping `Host`.
- Send `X-Forwarded-Proto: https` and `X-Real-IP: $remote_addr` (trusted only from loopback).
  The client address feeds rate limits, visitor counting and the country lookup; no country header is used.
- Port 80: `/.well-known/acme-challenge/` to the service, everything else redirected to HTTPS.
- `/mcp`: `proxy_buffering off` and a long read timeout (the event stream).
- Uploads: `client_max_body_size` at least 150m (sites are capped at 100 MB, sent as base64 JSON).

## Cloudflare (optional)

Only `site--handle.SH_SITE_DOMAIN` and `handle.SH_SITE_DOMAIN` go through Cloudflare (proxied
`*.SH_SITE_DOMAIN`); own domains, short names and `site.handle.SH_APP_DOMAIN` stay direct.
Without the two settings the service purges nothing.

- Settings: `CF_ZONE_ID` (the site domain's zone) and `CF_API_TOKEN`, a token with one
  permission: Zone → Cache Purge, on that zone only.
- Every change a public visitor would see (publish, rollback, delete, restore, offline, access,
  take-down, short name, domain, handle) sends one `purge_cache` by tag in the background, tried
  4 times. A final failure is one log line. Visitors may see the old version for up to a minute;
  the edge keeps a page an hour at most, so a missed purge heals by itself.
- Cache rules on the zone, in this order:
  1. Bypass cache when the request has a `Cookie` or `Authorization` header, or its method is not
     GET or HEAD.
  2. GET and HEAD on `*.SH_SITE_DOMAIN`: eligible for cache, edge TTL "use cache-control header
     from origin" (the service sends `Cloudflare-CDN-Cache-Control` and `Cache-Tag` itself).
- Do not compress twice: leave compression to Cloudflare and keep nginx `gzip off` for these hosts
  (or turn Cloudflare's off), so an already-compressed body is never compressed again.
- The visitor's address is nginx's job; the service still trusts only `X-Real-IP` from loopback.
  In nginx: `set_real_ip_from <range>;` for each range in https://www.cloudflare.com/ips-v4 and
  https://www.cloudflare.com/ips-v6 (refreshed by hand when Cloudflare changes them),
  `real_ip_header CF-Connecting-IP;` and `proxy_set_header X-Real-IP $remote_addr;`. A connection
  that does not come from Cloudflare is still served and counted under its own address.
- Cached page views never reach the service, so visit numbers for open sites must come from
  Cloudflare's analytics (not built here).

## Copy tool (`cmd/sh-copy`)

```sh
go build -o sh-copy ./cmd/sh-copy
export OLD_DATABASE_URL=postgres://readonly@…/simplehost   # a read-only role
export OLD_DATA_DIR=/srv/simple-host                         # old sites and storage
export OLD_CERT_READY_DIR=…   # one file per handle with its own *.handle.simple-host.app certificate
export OLD_LETSENCRYPT_DIR=/etc/letsencrypt/live
export DATABASE_URL=… SH_DATA_DIR=/srv/simple-host-next SH_APP_DOMAIN=simple-host.app SH_SITE_DOMAIN=simple-host.site
./sh-copy copy     # copy or copy again: keeps ids, upserts, removes what is gone; versions hard-linked
./sh-copy check    # every difference old vs new, one per line; exit 1 if any
./sh-copy report   # owners affected by dropped features (emails for the owner to approve)
```
Same disk for old and new data (hard links). Run with the new service stopped, or accept a re-copy.

## Certificates

- Read per request from `SH_DATA_DIR/certs/<host>/{fullchain,privkey}.pem` (own and shared domains,
  issued by the service; renewed by its domains worker every 5 minutes as needed).
- Carried wildcards stay in `/etc/letsencrypt/live` (`*.simple-host.app`, `*.simple-host.site`,
  per-handle `*.<handle>.simple-host.app`, the 4 shared domains) and are renewed by `certbot.timer`.
- nginx chooses per request: a `map $ssl_server_name $sh_cert` file points those names at their
  letsencrypt folder; anything else falls to `SH_DATA_DIR/certs/$ssl_server_name`. nginx must be
  ≥ 1.15.9 and able to read `certs/`. Issuing a new certificate needs no reload.

## Switch (PLAN section 5, as built)

Before: all 41 tests and the copy fixture test green; two `sh-copy copy` + `check` runs in a row with
zero differences; every address answers through `curl --resolve <host>:443:127.0.0.1` against the new
vhost on a test port; one Let's Encrypt staging certificate issued; your own Claude and ChatGPT work on
copied tokens; top 20 sites and every recipe pass in a real browser; the `report` emails approved;
`pg_dump` of the old database taken.

1. Install `simple-host-next.service` (`SH_ADDR=127.0.0.1:8095`, its own database, `/srv/simple-host-next`,
   `SH_COUNTRY_FILE`, the old `PASSCODE_ENC_KEY`) and start it.
2. Generate `/etc/nginx/simple-host-next-certs.map` from `/etc/letsencrypt/live` (names above).
3. Stop the old service, run the final `sh-copy copy`, then `sh-copy check` (must print nothing).
4. Move the old vhost symlinks to `sites-old/`; enable `simple-host-next.conf`: port 80 as above; port 443
   one catch-all server, `ssl_certificate $sh_cert; ssl_certificate_key $sh_key;`,
   `proxy_pass http://127.0.0.1:8095`, the headers above, buffering off for `/mcp`.
5. `nginx -t`, then reload.
6. Disable the old `domain-certs`, `family-certs` and `site-certs` units (they rewrite vhosts). Keep
   `certbot.timer`; check no renewal hook writes old vhost files.

Back: restore the symlinks, reload nginx, start the old service. Keep the old service and data
untouched for 30 days. Writes on the new service are not carried back (copy namespace SQLite files by
hand if needed), so keep the window short.

## Schema versions (HK3 platform)

The binary upgrades the database at start, one version at a time, each in its own transaction;
an upgrade waits at most 5 s for its locks and tries again, so it never hangs on a live table.
Every upgrade only adds: a column, or a wider check.

| Version | Adds |
|---|---|
| 1 | the tables as 416aacb7b made them |
| 2 | `sites.publish_closed_at`; `notify_rules.kind` may be `hook` (a product's watch on saved data) |
| 3 | `oauth_codes.grant_id`, `oauth_tokens.used_at` (a code or refresh token used twice ends the connection) |

This build is version 3. A product's own tables are recorded apart, in `product_schema(n)`;
Simple Host has none.

Rollback to an older binary: it refuses a newer schema, so first remove the newer version rows,
`DELETE FROM schema_version WHERE version > <its version>`. The added columns are harmless to it
and can stay. Going below version 3 also needs `DELETE FROM oauth_tokens WHERE used_at IS NOT NULL`:
an older binary does not read `used_at` and would accept spent refresh tokens again.
Spent refresh tokens are swept daily once older than a refresh token's life (`connector.Work`).

## As installed on the hosted server (25 Nov 2026)

`next/deploy/` holds the files in use: the nginx configuration, the systemd unit, `env.example`,
the switch steps and the go-back script. `mcp.<app domain>` and `www.<app domain>` are answered by
the main-address block with `Host` set to the app domain, because connected AI apps and directory
checkers use `mcp.<app domain>/mcp`. Keep them when the configuration is regenerated.

## Old callers (next/compat, temporary)

Old tool names, old routes and the old skill are translated by `next/compat` until the cut-off
(`SH_COMPAT_UNTIL`, default 2026-12-25). Every use is counted: `GET /v1/admin/compat` (operator).
1. **Quiet** (`SH_COMPAT_NOTICE=off`, the default): translated silently; REST answers still carry
   the machine-readable `Deprecation`/`Sunset`/`Link` headers.
2. **Notice on** (`SH_COMPAT_NOTICE=on`, restart): an old tool list is told once per MCP session
   (once an hour per account without a session id) to start a new chat or refresh the connection;
   the old skill gets `X-Skill-Notice`/`_notice` to reinstall from `/skills.zip`. Both name the date.
3. **Cut-off** (the day after `SH_COMPAT_UNTIL`): old calls are refused with a message that says the
   old way is retired and how to move. Email the people still in `/v1/admin/compat` before this.
4. **Delete the package** two weeks later (a test fails until then): steps in `next/compat/README.md`.
