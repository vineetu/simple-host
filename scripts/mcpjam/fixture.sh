#!/usr/bin/env bash
# Start a throwaway server for the connector checks. Needs DB_DSN (an empty
# database). PRODUCT selects the program; BIN is its binary (without BIN it is
# built into $FIX). PORT selects the port, for parallel worktrees.
#
# host (Simple Host, the default): the rewritten service (next/cmd/simple-host-next)
# on http://localhost:$PORT, the platform at localhost and sites at
# <site>--<handle>.site.localhost. It has no sign-in by code and keys are made in
# the dashboard, so the account (handle mcpjam-ci) and its key are written
# straight into the test database, as next's testkit.Person does. Writes
# $FIX/user.key.
#
# hack (Simple Hack, next/cmd/simple-hack): the server on 127.0.0.1:18190 and a TLS
# front on https://localhost:18443 by default (MCP OAuth needs https resource
# URLs; TLS_PORT moves it). Writes $FIX/user.key (the organiser of one seeded
# event), $FIX/friend.key (handle mcpjam-friend) and $FIX/cert.pem; seed.py also
# writes participant.key (a participant with a team), judge.key, newcomer.key
# (in no event yet), event.slug and join.code.
set -euo pipefail
: "${DB_DSN:?}"
PRODUCT=${PRODUCT:-host}
case "$PRODUCT" in host | hack) ;; *) echo "PRODUCT must be host or hack" >&2; exit 1 ;; esac
FIX=${FIX:-/tmp/mcpjam-fixture}
FIXTURE_PORT=${FIXTURE_PORT:-${PORT:-18190}}
TLS_PORT=${TLS_PORT:-18443}
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$FIX/data"
echo "$PRODUCT" >"$FIX/product"

umask 077
if [ -z "${BIN:-}" ]; then
  program=simple-hack
  [ "$PRODUCT" = host ] && program=simple-host-next
  BIN="$FIX/simple-$PRODUCT"
  (cd "$here/../../next" && CGO_ENABLED=0 go build -o "$BIN" "./cmd/$program")
fi
domain=localhost
if [ "$PRODUCT" = hack ] && [ "$TLS_PORT" != 443 ]; then domain="localhost:$TLS_PORT"; fi
DATABASE_URL="$DB_DSN" SH_ADDR="127.0.0.1:$FIXTURE_PORT" SH_DATA_DIR="$FIX/data" SH_APP_DOMAIN="$domain" SH_SITE_DOMAIN=site.localhost \
  PASSCODE_ENC_KEY=$(openssl rand -base64 32) nohup "$BIN" >"$FIX/server.log" 2>&1 </dev/null &
echo $! >"$FIX/server.pid"
for _ in $(seq 60); do
  curl -sf -o /dev/null -H "Host: $domain" "http://127.0.0.1:$FIXTURE_PORT/healthz" && break
  sleep 1
done
curl -sf -o /dev/null -H "Host: $domain" "http://127.0.0.1:$FIXTURE_PORT/healthz" || { tail -20 "$FIX/server.log"; exit 1; }

account() {
    key=sh_$(openssl rand 32 | basenc --base64url | tr -d '=\n')
    psql "$DB_DSN" -XAtq -v ON_ERROR_STOP=1 -v handle="$1" -v key="$key" -v hash="$(printf %s "$key" | sha256sum | cut -d' ' -f1)" >/dev/null <<'SQL'
WITH p AS (INSERT INTO people (email) VALUES (:'handle' || '@example.com') RETURNING id),
     n AS (INSERT INTO names (name, kind, person_id) SELECT :'handle', 'handle', id FROM p)
INSERT INTO keys (hash, person_id, name, last4) SELECT :'hash', id, 'connector check', right(:'key', 4) FROM p;
SQL
    printf %s "$key" >"$2"
    chmod 600 "$2"
}
if [ ! -s "$FIX/user.key" ]; then
  account mcpjam-ci "$FIX/user.key"
fi
if [ "$PRODUCT" = host ]; then
  echo "fixture up (host): http://localhost:$FIXTURE_PORT/mcp"
  exit 0
fi

openssl req -x509 -newkey rsa:2048 -nodes -keyout "$FIX/key.pem" -out "$FIX/cert.pem" -days 2 \
  -subj /CN=localhost -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" 2>/dev/null
TLS_PORT="$TLS_PORT" TARGET="http://127.0.0.1:$FIXTURE_PORT" TLS_KEY="$FIX/key.pem" TLS_CERT="$FIX/cert.pem" nohup node "$here/tls-proxy.mjs" >"$FIX/proxy.log" 2>&1 </dev/null &
echo $! >"$FIX/proxy.pid"
for _ in $(seq 60); do
  curl -sfk -o /dev/null "https://localhost:$TLS_PORT/healthz" && break
  sleep 1
done
curl -sfk -o /dev/null "https://localhost:$TLS_PORT/healthz" || { tail -20 "$FIX/server.log"; exit 1; }
if [ ! -s "$FIX/join.code" ]; then
  for role in friend participant judge newcomer; do
    account "mcpjam-$role" "$FIX/$role.key"
  done
  session=$(openssl rand -hex 32)
  psql "$DB_DSN" -XAtq -v ON_ERROR_STOP=1 -v hash="$(printf %s "$session" | sha256sum | cut -d' ' -f1)" >/dev/null <<'SQL'
INSERT INTO sessions (id_hash, person_id, expires_at)
SELECT :'hash', id, now() + interval '1 day' FROM people WHERE email = 'mcpjam-ci@example.com';
SQL
  printf %s "$session" >"$FIX/session"
  FIXTURE_PORT="$FIXTURE_PORT" FIXTURE_HOST="$domain" python3 "$here/seed.py" hack "$FIX"
fi
echo "fixture up (hack): https://localhost:$TLS_PORT/mcp"
