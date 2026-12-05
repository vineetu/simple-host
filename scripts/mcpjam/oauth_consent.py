#!/usr/bin/env python3
"""Run an interactive `mcpjam oauth ...` command and approve its consent page
as the fixture's test account, the way the page's own script does.

Usage: BASE=https://localhost:18443 FIX=/path/to/fixture oauth_consent.py <mcpjam command with --print-url>
"""
import os, re, ssl, subprocess, sys, threading, urllib.parse, urllib.request

BASE = os.environ["BASE"]
SESSION = open(os.path.join(os.environ["FIX"], "session")).read().strip()
ctx = ssl.create_default_context(cafile=os.environ.get("NODE_EXTRA_CA_CERTS"))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *a, **k):
        return None


opener = urllib.request.build_opener(urllib.request.HTTPSHandler(context=ctx), NoRedirect)
proc = subprocess.Popen(sys.argv[1:], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
# Drain stdout alongside stderr so a chatty child never blocks.
stdout = []
reader = threading.Thread(target=lambda: stdout.append(proc.stdout.read()), daemon=True)
reader.start()
url = None
for line in proc.stderr:
    m = re.search(r"(https://\S+/oauth/authorize\?\S+)", line)
    if m:
        url = m.group(1)
        break
    sys.stderr.write(line)
if not url:
    proc.wait(timeout=300)
    sys.exit("oauth_consent: the command printed no consent URL")
headers = {"Cookie": "__Host-sh_session=" + SESSION}
page = opener.open(urllib.request.Request(url, headers=headers), timeout=30).read().decode()
if 'name="decision"' not in page:
    sys.exit("oauth_consent: expected the signed-in approval form")
query = urllib.parse.parse_qs(urllib.parse.urlparse(url).query)
query["decision"] = ["approve"]
decision = urllib.request.Request(url.split("?")[0], data=urllib.parse.urlencode(query, doseq=True).encode(),
                                  headers={**headers, "Origin": BASE})
try:
    opener.open(decision, timeout=30)
    sys.exit("oauth_consent: expected a redirect")
except urllib.error.HTTPError as err:
    if err.code != 302:
        raise
    redirect_to = err.headers["Location"]
# The callback is the CLI's own loopback listener.
try:
    urllib.request.urlopen(redirect_to, timeout=30).read()
except Exception:
    pass
err = proc.stderr.read()
proc.wait(timeout=300)
reader.join(timeout=30)
sys.stderr.write(err)
sys.stdout.write("".join(stdout))
sys.exit(proc.returncode)
