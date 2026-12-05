#!/usr/bin/env python3
"""Contract replay for a Simple Host program (K1): record its answers to a fixed
request list, and compare two recordings.

    replay.py record <binary> <answers.jsonl>   start the binary on a fresh test
                                                database, run the list, write answers
    replay.py diff <a.jsonl> <b.jsonl>          print every difference (exit 1 if any)

The binary runs on 127.0.0.1 with SH_APP_DOMAIN=sh.test and SH_SITE_DOMAIN=sh.site,
on a throwaway database in the test Postgres (docker container sh-next-test,
127.0.0.1:54329, as `go test` and `make web-real` use), with mail sent to a local
catcher. Every answer is recorded as status, the headers that matter and the body
(text, or the SHA-256 of a binary file, or a zip's listing), with the mail the
request sent. Generated ids, times, tokens and codes become <id1>, <t>, <tok1> in
order of first sight, so two runs of the same program compare equal.

Python standard library only.
"""
import base64
import hashlib
import http.client
import http.server
import io
import json
import os
import re
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.parse
import zipfile

APP, SITE = "sh.test", "sh.site"
PG = "postgres://postgres:test@127.0.0.1:54329/{db}?sslmode=disable"

# ---------------------------------------------------------------- normalising

UUID = re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}")
TIME = re.compile(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)?")
DAY = re.compile(r"\b20\d\d-\d\d-\d\d\b")
HTTPDATE = re.compile(r"(Mon|Tue|Wed|Thu|Fri|Sat|Sun), \d\d[ -][A-Z][a-z]{2}[ -]\d{4} \d\d:\d\d:\d\d GMT")
# A secret: base64url (or standard base64) of 24 bytes or more, with an
# optional prefix such as shk_ or shat_. Pure hex (content hashes) is kept.
TOKEN = re.compile(r"(?<![A-Za-z0-9_\-+/])([A-Za-z0-9_\-+/.]{32,}={0,2})")
# Secrets shorter than TOKEN: prefixed ids (an OAuth client id), hex tokens
# after a name, and the per-site cookie names.
SHORT = re.compile(r"(?:(?<=%3D)|(?<![A-Za-z0-9_]))(sh[a-z]*_[A-Za-z0-9_\-]{16,}|verify=[0-9a-f]{16,}|sh_pass_[0-9a-f]{8,}|sh_vsess=[0-9a-f]{32,})")
CODE = re.compile(r"(?<!\d)\d{6}(?!\d)")
TIMEKEYS = re.compile(r"(_at|_until|^at|issued_at|^exp)$")


class Norm:
    def __init__(self):
        self.ids, self.toks = {}, {}

    def _id(self, m):
        return self.ids.setdefault(m.group(0), "<id%d>" % (len(self.ids) + 1))

    def _tok(self, m):
        s = m.group(1)
        if re.fullmatch(r"[0-9a-f]+", s) or "/" in s.strip("/") and not re.search(r"[A-Z].*[0-9]|[0-9].*[A-Z]", s):
            return s  # a hash, or a path
        if re.fullmatch(r"[A-Za-z0-9.\-]+\.[a-z]{2,}", s):
            return s  # a host name
        return self.toks.setdefault(s, "<tok%d>" % (len(self.toks) + 1))

    def text(self, s, mail=False):
        s = UUID.sub(self._id, s)
        s = TIME.sub("<t>", s)
        s = HTTPDATE.sub("<httpdate>", s)
        s = DAY.sub("<day>", s)
        s = SHORT.sub(lambda m: self.toks.setdefault(m.group(1), "<tok%d>" % (len(self.toks) + 1)), s)
        s = TOKEN.sub(self._tok, s)
        if mail:
            s = CODE.sub("<code>", s)
        return s

    def value(self, v, key=""):
        if isinstance(v, dict):
            return {k: self.value(x, k) for k, x in v.items()}
        if isinstance(v, list):
            return [self.value(x, key) for x in v]
        if isinstance(v, (int, float)) and not isinstance(v, bool) and TIMEKEYS.search(key) and v > 1_000_000_000:
            return "<t>"
        if isinstance(v, (int, float)) and key in ("free_bytes", "used_bytes"):  # the machine's disk
            return "<n>"
        if isinstance(v, str):
            if key in ("duration", "took", "last4"):
                return "<n>"
            # strings that hold JSON (MCP text content) are normalised as JSON
            if v[:1] in "{[":
                try:
                    return "json:" + json.dumps(self.value(json.loads(v)), sort_keys=True)
                except ValueError:
                    pass
            return self.text(v)
        return v


# ---------------------------------------------------------------- the mail catcher

class Catcher(http.server.BaseHTTPRequestHandler):
    mails = []

    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        try:
            Catcher.mails.append(json.loads(body))
        except ValueError:
            Catcher.mails.append({"raw": body.decode("utf-8", "replace")})
        out = b'{"id":"fake"}'
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)

    def log_message(self, *a):
        pass


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    p = s.getsockname()[1]
    s.close()
    return p


def psql(sql, db="postgres"):
    subprocess.run(["docker", "exec", "sh-next-test", "psql", "-U", "postgres", "-d", db, "-v", "ON_ERROR_STOP=1", "-qAt", "-c", sql],
                   check=True, stdout=subprocess.PIPE)


# ---------------------------------------------------------------- the runner

KEPT_HEADERS = ["content-type", "cache-control", "cloudflare-cdn-cache-control", "cache-tag", "location", "www-authenticate",
                "set-cookie", "content-disposition", "content-security-policy", "x-frame-options", "x-content-type-options",
                "referrer-policy", "access-control-allow-origin", "access-control-allow-methods", "access-control-allow-headers",
                "allow", "retry-after", "link", "vary", "list-unsubscribe", "deprecation", "sunset", "x-skill-notice"]
BINARY = ("image/", "font/", "application/zip", "application/gzip", "application/octet-stream", "audio/", "video/", "application/x-gzip")


class Runner:
    def __init__(self, port):
        self.port, self.norm, self.saved, self.n = port, Norm(), {}, 0
        self.jars = {}   # person -> host -> {cookie: value}
        self.keys = {}   # person -> API key
        self.out = []

    # -- templating: {{name.a.b}} from saved answers, {{key:ana}} a key
    def fill(self, v):
        if isinstance(v, str):
            def sub(m):
                path = m.group(1).split(".")
                if path[0] == "key":
                    return self.keys[path[1]]
                x = self.saved[path[0]]
                for p in path[1:]:
                    x = x[int(p)] if isinstance(x, list) else x[p]
                return str(x)
            return re.sub(r"\{\{([^}]+)\}\}", sub, v)
        if isinstance(v, dict):
            return {k: self.fill(x) for k, x in v.items()}
        if isinstance(v, list):
            return [self.fill(x) for x in v]
        return v

    def send(self, method, host, path, who="anon", body=None, ctype=None, headers=None, read_for=None):
        h = {"Host": host, "X-Forwarded-Proto": "https", "User-Agent": "replay", "X-Real-IP": "203.0.113.7"}
        person, via = (who.split("@") + ["key"])[:2]
        if person != "anon":
            if via == "key":
                h["X-API-Key"] = self.keys[person]
            elif via == "bearer":
                h["Authorization"] = "Bearer " + self.saved[person + "_token"]["access_token"]
            jar = self.jars.get(person, {}).get(host, {})
            if via == "cookie" and jar:
                h["Cookie"] = "; ".join(k + "=" + v for k, v in jar.items())
        data = None
        if body is not None:
            if isinstance(body, (bytes, bytearray)):
                data = bytes(body)
            elif isinstance(body, str):
                data = body.encode()
            else:
                data = json.dumps(body).encode()
                ctype = ctype or "application/json"
        if ctype:
            h["Content-Type"] = ctype
        h.update(headers or {})
        c = http.client.HTTPConnection("127.0.0.1", self.port, timeout=read_for or 60)
        c.request(method, path, body=data, headers=h)
        res = c.getresponse()
        raw = b""
        if read_for:  # a stream: what comes in read_for seconds
            c.sock.settimeout(read_for)
            try:
                while True:
                    chunk = res.read1(65536)
                    if not chunk:
                        break
                    raw += chunk
            except (socket.timeout, TimeoutError):
                pass
        else:
            raw = res.read()
        c.close()
        if person != "anon":
            for k, v in res.getheaders():
                if k.lower() == "set-cookie":
                    name, _, rest = v.partition("=")
                    val = rest.split(";")[0]
                    jar = self.jars.setdefault(person, {}).setdefault(host, {})
                    if "Max-Age=0" in v or val == "":
                        jar.pop(name, None)
                    else:
                        jar[name] = val
        return res, raw

    def record(self, label, res, raw, mails):
        heads = {}
        for k, v in res.getheaders():
            k = k.lower()
            if k in KEPT_HEADERS:
                heads.setdefault(k, []).append(self.norm.text(v))
        ctype = res.getheader("Content-Type") or ""
        body = None
        if any(ctype.startswith(b) for b in BINARY) or b"\x00" in raw[:2048]:
            if raw[:4] == b"PK\x03\x04":
                z = zipfile.ZipFile(io.BytesIO(raw))
                body = {"zip": [[i.filename, hashlib.sha256(z.read(i)).hexdigest()] for i in z.infolist()]}
            else:
                body = {"sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw)}
        else:
            text = raw.decode("utf-8", "replace")
            try:
                body = {"json": self.norm.value(json.loads(text))} if ctype.startswith("application/json") and text else None
            except ValueError:
                body = None
            if body is None:
                t = self.norm.text(text)
                body = {"text": t} if len(t) <= 65536 else {"text_sha256": hashlib.sha256(t.encode()).hexdigest(), "bytes": len(t)}
        rec = {"n": self.n, "label": label, "status": res.status, "headers": heads, "body": body}
        if mails:
            rec["mail"] = [self.norm.value(m) for m in mails]
            for m in rec["mail"]:
                for k in ("text", "html", "subject"):
                    if isinstance(m.get(k), str):
                        m[k] = CODE.sub("<code>", m[k])
        self.out.append(rec)
        self.n += 1

    def code(self, email):
        for m in reversed(Catcher.mails):
            if email in (m.get("to") or []):
                found = re.search(r"code is (\d{6})", m.get("text", ""))
                if found:
                    return found.group(1)
        raise SystemExit("no code mailed to " + email)

    def step(self, s):
        s = dict(s)
        if "sql" in s:
            psql(s["sql"], self.db)
            return
        if "wait" in s:
            time.sleep(s["wait"])
            return
        if "signup" in s:  # a person signs in by an emailed code (cookie) and makes a key
            who, email = s["signup"], s["email"]
            self.req({"m": "POST", "path": "/v1/auth/code", "as": who + "@cookie", "body": {"email": email}, "label": "code " + who})
            body = {"email": email, "code": self.code(email)}
            if s.get("handle"):
                body["handle"] = s["handle"]
            self.req({"m": "POST", "path": "/v1/auth/verify", "as": who + "@cookie", "body": body, "label": "verify " + who, "save": who + "_me"})
            self.req({"m": "POST", "path": "/v1/keys", "as": who + "@cookie", "headers": {"X-SH-CSRF": "1"},
                      "body": {"name": "replay"}, "label": "key " + who, "save": who + "_key"})
            self.keys[who] = self.saved[who + "_key"]["key"]
            return
        if "tool" in s:  # one MCP tool call
            s = {**s, "m": "POST", "path": "/mcp", "as": s.get("as", "ana"), "label": "tool " + s["tool"] + " " + s.get("note", ""),
                 "body": {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": s["tool"], "arguments": s.get("args", {})}},
                 "save": s.get("save")}
        elif "rpc" in s:
            s = {"m": "POST", "path": "/mcp", "as": s.get("as", "ana"), "label": "rpc " + s["rpc"] + " " + s.get("note", ""),
                 "body": {"jsonrpc": "2.0", "id": 1, "method": s["rpc"], "params": s.get("params", {})}, "save": s.get("save")}
        self.req(s)

    def req(self, s):
        label = s.get("label") or (s.get("m", "GET") + " " + s.get("host", APP) + s.get("path", s.get("url", "")) + " as " + s.get("as", "anon"))
        s = self.fill(s)
        body = s.get("body")
        if "zip" in s:
            buf = io.BytesIO()
            with zipfile.ZipFile(buf, "w") as z:
                for name, text in s["zip"].items():
                    z.writestr(zipfile.ZipInfo(name, (2020, 1, 1, 0, 0, 0)), text)
            body = buf.getvalue()
        if "b64" in s:
            body = base64.b64decode(s["b64"])
        if "url" in s:  # a full address from an earlier answer
            u = urllib.parse.urlsplit(s.pop("url"))
            s["host"], s["path"] = u.netloc, u.path + ("?" + u.query if u.query else "")
        before = len(Catcher.mails)
        res, raw = self.send(s.get("m", "GET"), s.get("host", APP), s["path"], s.get("as", "anon"), body, s.get("ctype"),
                             s.get("headers"), s.get("stream"))
        time.sleep(0.02)
        # An export is mailed by a worker. Associate its mail with the request
        # that queued it, even when a slow replay spans several worker ticks.
        if recipient := s.get("mail_to"):
            deadline = time.monotonic() + 65
            while not any(m.get("to") == recipient or m.get("to") == [recipient] for m in Catcher.mails[before:]):
                if time.monotonic() >= deadline:
                    raise RuntimeError("no download mailed to " + recipient)
                time.sleep(0.1)
        mails = Catcher.mails[before:]
        self.record(label, res, raw, mails)
        if s.get("save"):
            try:
                v = json.loads(raw)
                if s["path"] == "/mcp":
                    v = v.get("result", {}).get("structuredContent", v)
                self.saved[s["save"]] = v
            except ValueError:
                loc = res.getheader("Location") or ""
                v = {k: x[0] for k, x in urllib.parse.parse_qs(urllib.parse.urlsplit(loc).query).items()}
                v["location"] = loc
                self.saved[s["save"]] = v


def record(binary, out):
    from k1 import STEPS  # the fixed request list, beside this file
    port, mailport = free_port(), free_port()
    db = "k1_%d_%d" % (os.getpid(), int(time.time()))
    work = tempfile.mkdtemp(prefix="k1-")
    psql("CREATE DATABASE " + db)
    mail = http.server.ThreadingHTTPServer(("127.0.0.1", mailport), Catcher)
    threading.Thread(target=mail.serve_forever, daemon=True).start()
    env = dict(os.environ, DATABASE_URL=PG.format(db=db), SH_ADDR="127.0.0.1:%d" % port, SH_DATA_DIR=os.path.join(work, "data"),
               SH_APP_DOMAIN=APP, SH_SITE_DOMAIN=SITE, PASSCODE_ENC_KEY=base64.b64encode(bytes([7] * 32)).decode(),
               RESEND_API_KEY="re_fake", SH_MAIL_URL="http://127.0.0.1:%d/emails" % mailport, MAIL_FROM="Simple Host <hello@sh.test>",
               GOOGLE_CLIENT_ID="fake.apps.googleusercontent.com", GOOGLE_CLIENT_SECRET="fake", TURNSTILE_SITE_KEY="1x00000000000000000000AA")
    for k in ("SH_SELF_HOSTED", "AGENTCAT_PROJECT_ID", "CF_ZONE_ID", "SH_VAPID_KEY", "SH_COMPAT_NOTICE"):
        env.pop(k, None)
    log = open(os.path.join(work, "server.log"), "w")
    srv = subprocess.Popen([binary], env=env, stdout=log, stderr=subprocess.STDOUT)
    try:
        for _ in range(200):
            try:
                c = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
                c.request("GET", "/healthz", headers={"Host": APP})
                if c.getresponse().status == 200:
                    break
            except OSError:
                time.sleep(0.1)
        r = Runner(port)
        r.db = db
        for s in STEPS:
            try:
                r.step(s)
            except Exception as e:  # a broken step is itself an answer
                r.out.append({"n": r.n, "label": "STEP FAILED " + json.dumps(s)[:200], "error": repr(e)})
                r.n += 1
        with open(out, "w") as f:
            for rec in r.out:
                f.write(json.dumps(rec, sort_keys=True) + "\n")
        print("%d answers in %s" % (len(r.out), out))
    finally:
        srv.terminate()
        srv.wait(10)
        mail.shutdown()
        shutil.copy(os.path.join(work, "server.log"), out + ".server.log")
        psql("DROP DATABASE IF EXISTS %s WITH (FORCE)" % db)
        shutil.rmtree(work, ignore_errors=True)


def diff(a, b):
    la = [json.loads(x) for x in open(a)]
    lb = [json.loads(x) for x in open(b)]
    bad = 0
    for i in range(max(len(la), len(lb))):
        x = la[i] if i < len(la) else None
        y = lb[i] if i < len(lb) else None
        if x != y:
            bad += 1
            print("--- answer %d: %s" % (i, (x or y).get("label")))
            for k in sorted(set((x or {}).keys()) | set((y or {}).keys())):
                if (x or {}).get(k) != (y or {}).get(k):
                    print("  %s\n    a: %s\n    b: %s" % (k, json.dumps((x or {}).get(k))[:1500], json.dumps((y or {}).get(k))[:1500]))
    print("%d answers compared, %d differ" % (max(len(la), len(lb)), bad))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    if len(sys.argv) == 4 and sys.argv[1] == "record":
        record(os.path.abspath(sys.argv[2]), sys.argv[3])
    elif len(sys.argv) == 4 and sys.argv[1] == "diff":
        sys.exit(diff(sys.argv[2], sys.argv[3]))
    else:
        print(__doc__)
        sys.exit(2)
