#!/usr/bin/env bash
# Build the OpenAI plugin package (ChatGPT + Codex directory, "With MCP") for
# one product: host (Simple Host, the default; kit plugins/openai) or hack
# (Simple Hack; kit plugins/openai-hack).
#
#   bash scripts/build-openai-plugin.sh [host|hack]  # the two zips below
#   FALLBACK=1 bash scripts/build-openai-plugin.sh   # host only: also the skills-only fallback
#
# Outputs, all with the plugin files at the ZIP ROOT (the portal accepts the
# plugin root "at the archive root or in one top-level directory"; root is the
# unambiguous one). <product> is simple-host or simple-hack:
#
#   dist/<product>-openai-plugin.zip   plugin.json, mcp.json, skills/, assets/
#       The whole portable package: the reference artifact, and what a local
#       marketplace install or any upload that takes a full package uses.
#   dist/<product>-openai-skills.zip   skills/<name>/SKILL.md only (the portal Skills tab upload)
#       The skill bundle for the With MCP draft's Skills tab. The MCP server
#       itself is entered in the portal's MCP tab by URL, never uploaded, and a
#       skills upload must not carry MCP configuration
#       (mcp_configuration_excluded).
#   dist/website-deploy-toolkit-<version>.zip   (FALLBACK=1 only)
#       The skills-only "Website Deploy Toolkit" listing (package
#       website-deploy-toolkit): plugin.json, assets/ and the connector-only OpenAI skills. Each skill declares the existing Simple
#       Host MCP connection as a dependency; there is no bundled MCP manifest. Its
#       plugin.json is plugins/openai/plugin.json renamed, with copy that does
#       not promise a connector.
#
# The skills come from the one source the server also serves
# (host/webassets/simple-host-website/skills for host,
# next/products/hack/web/static/skills for hack, or $SKILLS); the kit
# holds only the manifest, MCP entry, icons and the submission kit.
#
# Every check the portal documents for the package is run here first, so a
# failure shows up on this box rather than as a portal error code. The kit's
# test cases must also read the same in SUBMISSION.md and its json files.
set -euo pipefail
cd "$(dirname "$0")/.."
PRODUCT=${1:-host}
case "$PRODUCT" in
  host) KIT=plugins/openai DEFAULT_SKILLS=host/webassets/simple-host-website/skills ;;
  hack) KIT=plugins/openai-hack DEFAULT_SKILLS=next/products/hack/web/static/skills ;;
  *) echo "usage: $0 [host|hack]" >&2; exit 1 ;;
esac
NAME=simple-$PRODUCT
SKILLS=$(cd "${SKILLS:-$DEFAULT_SKILLS}" && pwd)
OUT=dist
mkdir -p "$OUT"

# The kit is the source of truth: the cases in SUBMISSION.md, the review
# cases in plugin.json (when present) and chatgpt-app-submission.json agree.
python3 - "$KIT" <<'PY'
import json, os, sys
kit = sys.argv[1]
man = json.load(open(os.path.join(kit, "plugin.json")))
sub = json.load(open(os.path.join(kit, "chatgpt-app-submission.json")))
md = open(os.path.join(kit, "SUBMISSION.md"), encoding="utf-8").read()
problems = []
i = man["extensions"]["com.openai"]["interface"]
if sub["app_info"]["description"] != i["longDescription"]: problems.append("app_info.description differs from longDescription")
if sub["app_info"]["subtitle"] != i["shortDescription"]: problems.append("app_info.subtitle differs from shortDescription")
cases = [(c["description"], c["user_prompt"], c["expected_output"]) for c in sub["test_cases"] + sub["negative_test_cases"]]
if len(sub["test_cases"]) != 5 or len(sub["negative_test_cases"]) != 3: problems.append("need 5 positive and 3 negative cases")
review = man["extensions"]["com.openai"].get("review", {}).get("test_cases")
if review is not None and [(c["description"], c["prompt"], c["expected_behavior"]) for c in review["positive"] + review["negative"]] != cases:
    problems.append("plugin.json review cases differ from chatgpt-app-submission.json")
# The first case carries the reviewer sign-in instructions after its description.
signin = sub["test_cases"][0]["description"].partition("\n\n")[2]
if not signin or signin not in md: problems.append("reviewer sign-in instructions differ or are missing")
for _, prompt, expected in cases:
    if prompt not in md or expected not in md: problems.append(f"SUBMISSION.md lacks the case: {prompt[:60]}")
for text in [i["longDescription"]] + i.get("capabilities", []) + i.get("defaultPrompt", []):
    if text not in md: problems.append(f"SUBMISSION.md lacks listing text: {text[:60]}")
if problems:
    print(f"{kit}: kit is out of step:"); [print("  -", p) for p in problems]; sys.exit(1)
print(f"{kit}: SUBMISSION.md and its json files agree")
PY

validate() { # validate <plugin dir> <mcp|skills-only>
  python3 - "$1" "$2" <<'PY'
import json, os, re, sys, struct, zlib
src, kind = sys.argv[1], sys.argv[2]  # kind: mcp (connector package) or skills-only
problems = []
def fail(msg): problems.append(msg)

man = json.load(open(os.path.join(src, "plugin.json")))
mcp = json.load(open(os.path.join(src, "mcp.json"))) if kind == "mcp" else None
if kind != "mcp" and os.path.exists(os.path.join(src, "mcp.json")): fail("a skills-only package must not carry mcp.json")
if man.get("$schema") != "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json": fail("plugin.json $schema")
if mcp is not None and mcp.get("$schema") != "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json": fail("mcp.json $schema")
name = man.get("name", "")
if not re.fullmatch(r"(?!.*(?:--|\.\.))[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?", name) or len(name) > 64: fail("plugin name format")
if not re.fullmatch(r"\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.+-]+)?", man.get("version", "")): fail("version is not semver")
if not man.get("description") or len(man["description"]) > 1024: fail("description missing or > 1024")
i = man["extensions"]["com.openai"]["interface"]
if man.get("author", {}).get("name") != i.get("developerName"): fail("author.name must equal interface.developerName (developer_name_defaulted)")
for k, lim in (("displayName", 30), ("shortDescription", 30), ("developerName", 80)):
    v = i.get(k, "")
    if not v or len(v) > lim or "\n" in v: fail(f"{k} missing, multi-line or > {lim}")
if not i.get("longDescription") or len(i["longDescription"]) > 4000: fail("longDescription")
if i.get("category") not in {"Productivity", "Creativity", "Developer Tools", "Business & Operations", "Data & Analytics", "Communication",
                             "Education & Research", "Security", "Finance", "Healthcare", "Travel", "Entertainment", "Other"}: fail("category")
caps = i.get("capabilities", [])
if len(caps) > 20 or any(not c or len(c) > 120 or "\n" in c for c in caps): fail("capabilities")
prompts = i.get("defaultPrompt", [])
norm = [" ".join(p.split()).lower() for p in prompts]
if len(prompts) > 3 or len(set(norm)) != len(norm) or any(not p or len(p) > 128 or "\n" in p or "@" in p for p in prompts): fail("defaultPrompt")
for k in ("websiteURL", "supportURL", "privacyPolicyURL", "termsOfServiceURL"):
    v = i.get(k, "")
    if not v.startswith("https://") or len(v) > 1024: fail(f"{k} must be https (required for remote MCP)")
if "screenshots" in i: fail("screenshots are only allowed when the MCP server returns UI (screenshots_not_allowed)")
def lum(h):
    c = [int(h[j:j + 2], 16) / 255 for j in (1, 3, 5)]
    c = [x / 12.92 if x <= 0.03928 else ((x + 0.055) / 1.055) ** 2.4 for x in c]
    return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]
def contrast(a, b):
    la, lb = lum(a), lum(b)
    return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
for k, bg in (("brandColor", "#FFFFFF"), ("brandColorDark", "#212121")):
    v = i.get(k)
    if v and (not re.fullmatch(r"#[0-9A-Fa-f]{6}", v) or contrast(v, bg) < 2): fail(f"{k} format or contrast")
def png_size(path):
    with open(path, "rb") as f:
        head = f.read(24)
    if head[:8] != b"\x89PNG\r\n\x1a\n": return None
    return struct.unpack(">II", head[16:24])
for k in ("composerIcon", "logo"):
    p = i.get(k, "")
    if not p.startswith("./assets/"): fail(f"{k} must be under ./assets/"); continue
    size = png_size(os.path.join(src, p[2:]))
    if not size or size[0] != size[1] or size[0] < 48 or size[0] > 4096: fail(f"{k} must be a square PNG 48..4096 px")
onboarding = man["extensions"]["com.openai"].get("onboardingSkill")
if onboarding is not None:
    if not onboarding.startswith("./skills/") or not onboarding.endswith("/SKILL.md"): fail("onboardingSkill must be ./skills/<name>/SKILL.md")
    elif not os.path.isfile(os.path.join(src, onboarding[2:])): fail("onboardingSkill path does not exist in the package")
review = man["extensions"]["com.openai"].get("review")
if review is not None:
    tc = review.get("test_cases", {})
    pos, neg = tc.get("positive", []), tc.get("negative", [])
    if len(pos) != 5 or len(neg) != 3: fail("review.test_cases must have exactly 5 positive and 3 negative cases")
    for case in pos + neg:
        if not case.get("description") or not case.get("prompt") or not case.get("expected_behavior"): fail("review test case missing description/prompt/expected_behavior")
    # The draft Hack listing leaves the reviewer recording to the portal.
    if name != "simple-hack" or "demo_recording_url" in review:
        if not review.get("demo_recording_url", "").startswith("https://"): fail("review.demo_recording_url must be https")
servers = mcp.get("mcpServers", {}) if mcp is not None else {"-": {"type": "streamable-http", "url": "https://-"}}
if not servers or any(s.get("type") != "streamable-http" or not s.get("url", "").startswith("https://") for s in servers.values()): fail("mcp.json: one streamable-http https server")

try:
    import yaml
except ImportError:
    yaml = None
skills_dir = os.path.join(src, "skills")
names = set()
for d in sorted(os.listdir(skills_dir)):
    path = os.path.join(skills_dir, d, "SKILL.md")
    if d.startswith(".") or not os.path.isfile(path): fail(f"skills/{d}: not a skill directory"); continue
    text = open(path, encoding="utf-8").read()
    m = re.match(r"---\n(.*?)\n---\n(.*)", text, re.S)
    if not m: fail(f"{d}: front matter"); continue
    try:  # the portal parses the front matter as YAML: an unquoted ": " in a value is an error there too
        fm = yaml.safe_load(m.group(1)) if yaml else dict(l.split(": ", 1) for l in m.group(1).splitlines())
    except Exception as e:
        fail(f"{d}: front matter is not valid YAML ({str(e).splitlines()[0]})"); continue
    if fm.get("name") != d: fail(f"{d}: front matter name must equal the directory")
    if not fm.get("description") or len(fm["description"]) > 1024: fail(f"{d}: description")
    if not m.group(2).strip(): fail(f"{d}: empty body")
    if len(f"{name}:{d}") > 64: fail(f"{d}: plugin:skill identity > 64")
    if len(text.encode()) > 256 * 1024: fail(f"{d}: SKILL.md > 256 KiB")
    for bad in ("X-API-Key", "api_key", "curl "):
        if kind == "mcp" and bad in text: fail(f"{d}: mentions {bad!r}; connector skills never ask for keys or use curl, and use the signed-in connector")
    names.add(d)
if not names: fail("no skills")
if problems:
    print(f"{src} checks FAILED:"); [print("  -", p) for p in problems]; sys.exit(1)
print(f"{src} checks ok ({kind}): {name} {man['version']}, skills: {', '.join(sorted(names))}")
PY
}
# Deterministic archives: fixed order, fixed timestamps, no extra attributes,
# no dotfiles, regular files only.
build_zip() { # build_zip <out.zip> <staging dir>
  local out="$1" stage="$2"
  rm -f "$out"
  (cd "$stage" && find . -type f ! -name '.*' | sed 's|^\./||' | LC_ALL=C sort | while read -r f; do touch -h -d '2026-01-01T00:00:00Z' "$f"; echo "$f"; done | zip -q -X -D "$OLDPWD/$out" -@)
}

STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT

# The plugin package is assembled first, then checked as it will ship.
SRC="$STAGE/full"
mkdir -p "$SRC" "$STAGE/skills"
cp "$KIT/plugin.json" "$KIT/mcp.json" "$SRC/"
cp -R "$KIT/assets" "$SRC/"
cp -R "$SKILLS" "$SRC/skills"
validate "$SRC" mcp
# The portal's Skills tab takes only skill folders: "one skill root or one
# directory of skill roots". No plugin.json or assets alongside them.
cp -R "$SKILLS" "$STAGE/skills/skills"
build_zip "$OUT/$NAME-openai-plugin.zip" "$STAGE/full"
build_zip "$OUT/$NAME-openai-skills.zip" "$STAGE/skills"

if [ "${FALLBACK:-}" = 1 ] && [ "$PRODUCT" = host ]; then
  mkdir -p "$STAGE/fallback/skills"
  python3 - "$SRC/plugin.json" "$STAGE/fallback/plugin.json" <<'PY'
import json, sys
man = json.load(open(sys.argv[1]))
man["name"] = "website-deploy-toolkit"
i = man["extensions"]["com.openai"]["interface"]
i["displayName"] = "Website Deploy Toolkit"
i["shortDescription"] = "Host and manage your websites"
man["description"] = "Skills for publishing and managing sites through an existing Simple Host connection."
i["longDescription"] = "These skills use an existing Simple Host connection. Connect Simple Host in your app before publishing or managing sites.\n\n" + i["longDescription"]
with open(sys.argv[2], "w") as f:
    json.dump(man, f, indent=2, ensure_ascii=False)
    f.write("\n")
PY
  cp -R "$SRC/assets" "$STAGE/fallback/"
  for s in website-deploy website-deploy-builder connect-domain; do cp -R "$SRC/skills/$s" "$STAGE/fallback/skills/"; done
  validate "$STAGE/fallback" skills-only
  TOOLKIT_VERSION=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["version"])' "$STAGE/fallback/plugin.json")
  build_zip "$OUT/website-deploy-toolkit-$TOOLKIT_VERSION.zip" "$STAGE/fallback"
fi

for z in "$OUT/$NAME-openai-plugin.zip" "$OUT/$NAME-openai-skills.zip" ${TOOLKIT_VERSION:+"$OUT/website-deploy-toolkit-$TOOLKIT_VERSION.zip"}; do
  python3 - "$z" <<'PY'
import re, sys, zipfile
z = zipfile.ZipFile(sys.argv[1])
names = z.namelist()
assert z.testzip() is None
assert sys.argv[1].endswith("-skills.zip") or "plugin.json" in names, "plugin.json must be at the archive root"
assert not sys.argv[1].endswith("-skills.zip") or all(n.startswith("skills/") for n in names), "the Skills tab upload carries skill folders only"
assert any(n.endswith("/SKILL.md") for n in names), "no skills"
assert all(not n.startswith("/") and ".." not in n.split("/") and "\\" not in n for n in names)
for n in names:  # re-check what actually shipped, not just the staging tree
    if n.endswith("/SKILL.md"):
        m = re.match(r"---\n(.*?)\n---\n", z.read(n).decode(), re.S)
        assert m, f"{n}: front matter"
        import yaml
        fm = yaml.safe_load(m.group(1))
        assert fm.get("name") and fm.get("description") and len(fm["description"]) <= 1024, f"{n}: name/description missing or description > 1024"
assert len(names) <= 5000 and sum(i.file_size for i in z.infolist()) < 512 << 20
print(f"{sys.argv[1]}: {len(names)} files, {sum(i.compress_size for i in z.infolist())} bytes compressed")
PY
done
ls -l "$OUT/$NAME"-openai-*.zip ${TOOLKIT_VERSION:+"$OUT/website-deploy-toolkit-$TOOLKIT_VERSION.zip"}

if [ "$PRODUCT" = hack ]; then
  python3 products/hack/webassets/hack-toolkit/build.py --claude-out "$OUT" --skills "$SKILLS"
fi
