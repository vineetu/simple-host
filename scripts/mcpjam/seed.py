#!/usr/bin/env python3
"""Seed the Simple Hack fixture (scripts/mcpjam/fixture.sh). Usage: seed.py hack <FIX dir>

Run by fixture.sh itself. user.key organises event `mcpjam-hack`, open to
join; participant.key joins it and creates team `Byte Club`; judge.key joins as
its judge; newcomer.key stays out for the participant eval to join with
join.code. A second event, `mcpjam-judging`, is in judging with team `Pixel
Pushers` past its deadline and the same judge. Writes event.slug and join.code."""
import json, os, sys, urllib.request

PRODUCT, FIX = sys.argv[1], sys.argv[2]
URL = f"http://127.0.0.1:{os.environ.get('FIXTURE_PORT', '18190')}/mcp"


def key(name):
    return open(os.path.join(FIX, name)).read().strip()


def call(who, name, args):
    body = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": name, "arguments": args}}).encode()
    req = urllib.request.Request(URL, data=body, method="POST", headers={
        "Host": os.environ["FIXTURE_HOST"], "Content-Type": "application/json", "X-API-Key": key(who), "MCP-Protocol-Version": "2025-06-18"})
    result = json.loads(urllib.request.urlopen(req).read())["result"]
    if result.get("isError"):
        sys.exit(f"{name}: {result['content'][0]['text']}")
    return result.get("structuredContent") or {}


def event(slug, title, team):
    call("user.key", "hack_create_event", {"slug": slug, "title": title})
    call("user.key", "hack_set_event_stage", {"slug": slug, "stage": "open"})
    links = call("user.key", "hack_get_event", {"slug": slug})["organiser"]
    for kind, who in (("join", "participant"), ("judge", "judge")):
        code = links[kind + "_url"].rsplit("/", 1)[-1]
        call(who + ".key", "hack_accept_link", {"kind": kind, "code": code, "accept_coc": True})
    call("participant.key", "hack_create_team", {"slug": slug, "name": team})
    return links["join_url"].rsplit("/", 1)[-1]


if PRODUCT != "hack":
    sys.exit("usage: seed.py hack <FIX dir>")
slug = "mcpjam-hack"
join = event(slug, "MCPJam Hack", "Byte Club")
done = "mcpjam-judging"
event(done, "MCPJam Judging", "Pixel Pushers")
call("participant.key", "hack_update_entry", {"slug": done, "card": {
    "title": "Lunch Line", "problem": "Queues are long.", "tagline": "Order ahead.",
    "tools": ["HTML"], "maturity": "working", "video_url": "https://example.com/demo"}})
for stage in ("building", "judging"):
    call("user.key", "hack_set_event_stage", {"slug": done, "stage": stage})
for name, value in (("event.slug", slug), ("join.code", join)):
    with open(os.path.join(FIX, name), "w") as f:
        f.write(value)
print("Seeded open and judging events, two teams and one judge.")
