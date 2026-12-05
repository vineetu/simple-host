#!/usr/bin/env python3
"""Build deterministic Simple Hack kit ZIPs from maintained skill and metadata."""
import argparse
import json
from pathlib import Path
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[1]
KIT = ROOT / 'hack-toolkit'
META = KIT / 'metadata'
OUT = KIT / 'site' / 'downloads'
REPO = KIT.parents[3]
SKILLS = REPO / 'next/products/hack/web/static/skills'
OPENAI = REPO / 'plugins/openai-hack'
STAMP = (2026, 10, 3, 0, 0, 0)


def skill_files(prefix, source):
    return {f'{prefix}/{p.relative_to(source).as_posix()}': p.read_bytes()
            for p in source.rglob('*') if p.is_file()}


def manifest(path, version):
    data = json.loads(path.read_text())
    if version:
        data['version'] = version
    return data


def jsonbytes(data):
    return (json.dumps(data, indent=2, ensure_ascii=False) + '\n').encode()


def archive(filename, contents):
    filename = Path(filename)
    filename.parent.mkdir(parents=True, exist_ok=True)
    with ZipFile(filename, 'w') as z:
        for name, data in sorted(contents.items()):
            info = ZipInfo(name, STAMP)
            info.compress_type = ZIP_DEFLATED
            info.external_attr = 0o100644 << 16
            z.writestr(info, data, compresslevel=9)
    print(f'{filename}: {len(contents)} files')


def claude_archive(out, skills, version=None):
    meta = manifest(META / 'claude-plugin.json', version)
    name = meta['name']
    contents = skill_files(f'{name}/skills', skills)
    contents[f'{name}/.claude-plugin/plugin.json'] = jsonbytes(meta)
    contents[f'{name}/.claude-plugin/icon.png'] = (META / 'claude-icon.png').read_bytes()
    contents[f'{name}/.mcp.json'] = (META / 'claude-mcp.json').read_bytes()
    contents[f'{name}/README.md'] = (KIT / 'CLAUDE-README.md').read_bytes()
    archive(out / f"{name}-claude-{meta['version']}.zip", contents)


def main(skills, out=None, version=None):
    out = out or OUT
    listing = manifest(OPENAI / 'plugin.json', version)
    name = listing['name']
    contents = skill_files(f'{name}/skills', skills)
    for icon in ('icon.png', 'logo.png'):
        contents[f'{name}/assets/{icon}'] = (OPENAI / 'assets' / icon).read_bytes()
    contents[f'{name}/plugin.json'] = jsonbytes(listing)
    contents[f'{name}/mcp.json'] = (OPENAI / 'mcp.json').read_bytes()
    archive(out / f"{name}-openai-{listing['version']}.zip", contents)

    del contents[f'{name}/mcp.json']
    del listing['extensions']['com.openai']['review']
    contents[f'{name}/plugin.json'] = jsonbytes(listing)
    archive(out / f"{name}-skills-only-{listing['version']}.zip", contents)
    archive(out / f"{name}-skills-{listing['version']}.zip", skill_files('skills', skills))
    claude_archive(out, skills, version)
    for icon in ('icon.png', 'logo.png'):
        (out / icon).write_bytes(contents[f'{name}/assets/{icon}'])


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--claude-out', type=Path, help='build only the Claude package in this directory')
    parser.add_argument('--skills', '--claude-skills', type=Path, default=SKILLS, help='served skill directory')
    parser.add_argument('--out', type=Path, default=OUT, help='directory for the toolkit bundles')
    parser.add_argument('--version', help='release version for every bundle and manifest')
    args = parser.parse_args()
    if args.claude_out:
        claude_archive(args.claude_out, args.skills, args.version)
    else:
        main(args.skills, args.out, args.version)
