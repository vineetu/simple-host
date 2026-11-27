#!/usr/bin/env python3
"""Front-end architecture guard (ARCHITECTURE.md, "Add a front-end screen").

Rules, over web/<app>/src (apps: hack, host) and web/kit:
  screens    every web/<app>/src/screens/<area>/ has a catalogue file, and
             src/ holds only the known top folders (a screen lives in
             screens/<area>/, shared things in shared/ or web/kit)
  areas      nothing imports a file of screens/<area>/ from outside that area
             (the registries pick screens up by glob)
  fetch      no raw fetch() outside the app's client folder
  tokens     no hex colour or px font size outside the token files
  (No font-weight above 400 below the phone breakpoint is checked at run
  time by the catalogue checks.)

Today's exceptions are in allow.txt beside this file ("rule | key | count |
reason"); a count may only go down. Usage:
  python3 scripts/arch-web/check.py [--root DIR] [--allow FILE]
  python3 scripts/arch-web/check.py --self-test
"""
import argparse
import os
import re
import sys

APPS = ("hack", "host")
TOP = {  # the folders (and files) web/<app>/src may hold
    "hack": {"app", "catalogue", "lib", "pages", "routes", "screens", "shared", "styles",
             "main.tsx", "navigation.gen.ts", "tokens.test.ts"},
    "host": {"app-shell", "catalogue", "lib", "screens", "styles", "App.tsx", "main.tsx"},
}
CLIENT = ("web/hack/src/lib/client/", "web/hack/src/lib/call.ts", "web/host/src/lib/api.ts", "web/kit/api/")
TOKENS = ("web/hack/src/styles/tokens.css", "web/host/src/styles/tokens.css")
SKIP_DIRS = {"node_modules", "dist", "test-results", "tests", "public", ".catalogue-pages", ".stale-check"}
CODE = (".ts", ".tsx")
# The composition of each app (its "cmd"): they mount every screen, so they
# may import any area. Hack picks areas up by glob; Host lists them.
REGISTRIES = ("web/hack/src/routes/", "web/hack/src/catalogue/", "web/host/src/main.tsx", "web/host/src/App.tsx",
              "web/host/src/catalogue/")

HEX = re.compile(r"(?<![\w&])#[0-9a-fA-F]{3}(?:[0-9a-fA-F]{1,5})?\b")
PX_FONT = re.compile(r"font-size\s*:\s*\d+(?:\.\d+)?px|text-\[\d+(?:\.\d+)?px\]|fontSize\s*:\s*['\"]?\d+")
FETCH = re.compile(r"(?<![\w.])fetch\(")
IMPORT = re.compile(r"""(?:from\s+|import\s*\(\s*|import\s+)["']([^"']+)["']""")
RECIPE = 'ARCHITECTURE.md, recipe "Add a front-end screen"'


def files(root):
    for base in ["web/kit"] + ["web/%s/src" % a for a in APPS]:
        top = os.path.join(root, base)
        for d, dirs, names in os.walk(top):
            dirs[:] = sorted(x for x in dirs if x not in SKIP_DIRS)
            for n in sorted(names):
                rel = os.path.relpath(os.path.join(d, n), root).replace(os.sep, "/")
                if ".test." in n or not n.endswith(CODE + (".css",)):
                    continue
                yield rel


def resolve(rel, spec):
    """The repo path an import names, or None for a package."""
    app = rel.split("/")[1]
    if spec.startswith("@kit/"):
        return "web/kit/" + spec[5:]
    if spec.startswith("@/"):
        return "web/%s/src/%s" % (app, spec[2:])
    if spec.startswith("."):
        return os.path.normpath(os.path.join(os.path.dirname(rel), spec)).replace(os.sep, "/")
    return None


def area(rel):
    m = re.match(r"web/(\w+)/src/screens/([^/]+)/", rel)
    return (m.group(1), m.group(2)) if m else None


def check(root):
    found = []  # (rule, key, where, message)
    for app in APPS:
        src = os.path.join(root, "web", app, "src")
        if not os.path.isdir(src):
            continue
        for name in sorted(os.listdir(src)):
            if name not in TOP[app]:
                found.append(("screens", "web/%s/src/%s" % (app, name), "web/%s/src/%s" % (app, name),
                              "a new top folder in src/: a screen lives in screens/<area>/, shared things in shared/ or web/kit"))
        scr = os.path.join(src, "screens")
        for a in sorted(os.listdir(scr)) if os.path.isdir(scr) else []:
            here = os.path.join(scr, a)
            if os.path.isdir(here) and not any(n.startswith("catalogue") for n in os.listdir(here)):
                k = "web/%s/src/screens/%s" % (app, a)
                found.append(("screens", k, k, "screen area with no catalogue file: every state of every screen goes in screens/<area>/catalogue.ts"))
    for rel in files(root):
        text = open(os.path.join(root, rel), encoding="utf-8").read()
        for n, line in enumerate(text.split("\n"), 1):
            where = "%s:%d" % (rel, n)
            if rel.endswith(CODE):
                found += code_line(rel, line, where)
            if rel not in TOKENS and not rel.startswith("web/kit/styles/"):
                if HEX.search(line):
                    found.append(("tokens", rel + ": colour", where, "a hex colour outside tokens.css: use a token (var(--...)) or a Tailwind token class"))
                if PX_FONT.search(line):
                    found.append(("tokens", rel + ": font size", where, "a px font size outside tokens.css: use the type roles (type-page, type-section, ...)"))
    return found


def code_line(rel, line, where):
    out = []
    if FETCH.search(line) and not rel.startswith(CLIENT):
        out.append(("fetch", rel, where, "raw fetch() outside the client: call the service through the app's client (hack: src/lib/client, host: src/lib/api.ts)"))
    mine = area(rel)
    for spec in IMPORT.findall(line):
        to = resolve(rel, spec)
        theirs = area(to + "/") if to else None
        if theirs and theirs != mine and "*" not in spec and not rel.startswith(REGISTRIES):
            out.append(("areas", "%s -> %s" % (rel, "/".join(theirs)), where,
                        "imports from screens/%s, another area: move what both need to src/shared/ (or web/kit)" % theirs[1]))
    return out


def read_allow(p):
    allow, bad = {}, []
    if not os.path.exists(p):
        return allow, bad
    for n, line in enumerate(open(p, encoding="utf-8"), 1):
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        f = line.split(" | ")
        if len(f) != 4 or not f[2].isdigit() or int(f[2]) < 1 or not f[3].strip():
            bad.append("allow.txt:%d: want \"rule | key | count | reason\"" % n)
            continue
        allow[f[0] + " | " + f[1]] = (int(f[2]), n)
    return allow, bad


def judge(found, allow):
    by = {}
    for x in found:
        by.setdefault(x[0] + " | " + x[1], []).append(x)
    out = []
    for k, xs in sorted(by.items()):
        if k in allow and len(xs) <= allow[k][0]:
            if len(xs) < allow[k][0]:
                out.append("allow.txt:%d: %r is down to %d (allowed %d). Good: lower the count." % (allow[k][1], k, len(xs), allow[k][0]))
            continue
        for rule, key, where, msg in xs:
            out.append("[%s] %s: %s\n    follow %s.\n    an exception needs the owner's rule and a line in scripts/arch-web/allow.txt: %s | %s | <count> | <reason>"
                       % (rule, where, msg, RECIPE, rule, key))
    for k, (_, n) in sorted(allow.items()):
        if k not in by:
            out.append("allow.txt:%d: %r no longer happens. Good: delete the line." % (n, k))
    return out


def self_test(here):
    """Each rule fires on fixtures/bad and none on fixtures/good."""
    bad = check(os.path.join(here, "fixtures", "bad"))
    good = check(os.path.join(here, "fixtures", "good"))
    want = {"screens": 2, "areas": 1, "fetch": 1, "tokens": 2}
    got = {}
    for x in bad:
        got[x[0]] = got.get(x[0], 0) + 1
    fails = ["rule %s: want %d findings on fixtures/bad, got %d" % (r, n, got.get(r, 0)) for r, n in want.items() if got.get(r, 0) != n]
    fails += ["fixtures/good: %s %s" % (x[0], x[2]) for x in good]
    for f in fails:
        print("arch-web self-test:", f)
    print("arch-web self-test: %s" % ("FAIL" if fails else "ok (%d rules fire, the good tree passes)" % len(want)))
    return 1 if fails else 0


def main():
    here = os.path.dirname(os.path.abspath(__file__))
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(here)))
    ap.add_argument("--allow", default=os.path.join(here, "allow.txt"))
    ap.add_argument("--self-test", action="store_true")
    ap.add_argument("--list", action="store_true", help="print today's findings as allow.txt lines")
    a = ap.parse_args()
    if a.self_test:
        return self_test(here)
    found = check(a.root)
    if a.list:
        counts = {}
        for x in found:
            counts[x[0] + " | " + x[1]] = counts.get(x[0] + " | " + x[1], 0) + 1
        for k, n in sorted(counts.items()):
            print("%s | %d | " % (k, n))
        return 0
    allow, bad = read_allow(a.allow)
    out = bad + judge(found, allow)
    for line in out:
        print(line)
    print("arch-web: %s" % ("%d problems" % len(out) if out else "ok (%d known exceptions in allow.txt)" % len(allow)))
    return 1 if out else 0


if __name__ == "__main__":
    sys.exit(main())
