#!/usr/bin/env python3
"""Build deterministic Simple Hack kit ZIPs from maintained skill and metadata."""
import argparse
import io
import json
from pathlib import Path
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[1]
KIT = ROOT / 'hack-toolkit'
META = KIT / 'metadata'
OUT = KIT / 'site' / 'downloads'
SKILLS = KIT / 'skills'
SKILL_NAMES = ('run-hackathon', 'join-hackathon', 'judge-hackathon',
               'website-deploy', 'website-deploy-builder')
STAMP = (2026, 10, 3, 0, 0, 0)


def jsonbytes(path):
    return path.read_bytes()


def icon(size):
    from PIL import Image
    im = Image.open(META / 'claude-icon.png').convert('RGBA').resize((size, size), Image.LANCZOS)
    buf = io.BytesIO()
    im.save(buf, 'PNG', optimize=False)
    return buf.getvalue()


def skill_files(prefix, source=SKILLS, names=SKILL_NAMES):
    return {f'{prefix}/{name}/{path.relative_to(source / name).as_posix()}': path.read_bytes()
            for name in names
            for path in sorted((source / name).rglob('*')) if path.is_file()}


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


def claude_archive(out, skills):
    meta = json.loads((META / 'claude-plugin.json').read_text())
    name = meta['name']
    contents = skill_files(f'{name}/skills', skills, sorted(p.name for p in skills.iterdir() if p.is_dir()))
    contents[f'{name}/.claude-plugin/plugin.json'] = jsonbytes(META / 'claude-plugin.json')
    contents[f'{name}/.claude-plugin/icon.png'] = (META / 'claude-icon.png').read_bytes()
    contents[f'{name}/.mcp.json'] = jsonbytes(META / 'claude-mcp.json')
    contents[f'{name}/README.md'] = (KIT / 'CLAUDE-README.md').read_bytes()
    archive(out / f"{name}-claude-{meta['version']}.zip", contents)


def main(claude_skills):
    listing = json.loads((META / 'listing.json').read_text())
    review = json.loads((META / 'review.json').read_text())
    name = listing['name']
    version = listing['version']
    listing['$schema'] = 'https://agent-plugins.org/schemas/1.0.0/plugin.schema.json'
    common = skill_files(f'{name}/skills')
    common[f'{name}/assets/logo.png'] = icon(512)
    common[f'{name}/assets/icon.png'] = icon(256)
    skills_only = dict(common)
    skills_only[f'{name}/plugin.json'] = (json.dumps(listing, indent=2, ensure_ascii=False)+'\n').encode()
    archive(OUT / f'simple-hack-skills-only-{version}.zip', skills_only)
    full = dict(common)
    full_listing = json.loads(json.dumps(listing))
    full_listing['extensions']['com.openai']['review'] = review
    full[f'{name}/plugin.json'] = (json.dumps(full_listing, indent=2, ensure_ascii=False)+'\n').encode()
    full[f'{name}/mcp.json'] = jsonbytes(META / 'mcp.json')
    archive(OUT / f'simple-hack-openai-{version}.zip', full)
    claude_archive(OUT, claude_skills)
    archive(OUT / f'simple-hack-skills-{version}.zip', skill_files('skills'))
    (OUT / 'logo.png').write_bytes(common[f'{name}/assets/logo.png'])
    (OUT / 'icon.png').write_bytes(common[f'{name}/assets/icon.png'])


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--claude-out', type=Path, help='build only the current Claude package in this directory')
    parser.add_argument('--claude-skills', type=Path, help='served skill directory (for staged builds)')
    args = parser.parse_args()
    skills = args.claude_skills or KIT.parents[3] / 'next/products/hack/web/static/skills'
    if args.claude_out:
        claude_archive(args.claude_out, skills)
    else:
        main(skills)
