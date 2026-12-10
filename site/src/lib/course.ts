import fs from 'node:fs';
import path from 'node:path';
import { createMarkdownProcessor, type MarkdownRenderer } from '@astrojs/markdown-remark';

export const ROOT = path.resolve(process.cwd(), '..');
export const REPO = process.env.GITHUB_REPOSITORY ?? '1funct0ry/foundry';
export const GH = `https://github.com/${REPO}`;
const BASE = (import.meta.env.BASE_URL ?? '/').replace(/\/$/, '');
export const url = (p: string) => `${BASE}${p.startsWith('/') ? p : `/${p}`}`;

export interface Section {
  num: number;
  title: string;
  file: string;
  kind: 'doc' | 'phase' | 'capstones';
  href: string;
  items: Item[];
}
export interface Item {
  kind: 'module' | 'capstone';
  n: number;
  title: string;
  pkg: string;
  slug: string;
  href: string;
  section: Section;
}
export interface FlatPage { title: string; href: string; }

const slugify = (s: string) =>
  s.toLowerCase().replace(/&/g, 'and').replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');

// ---------- COURSE.md -> sections ----------
export const sections: Section[] = [];
{
  const raw = fs.readFileSync(path.join(ROOT, 'COURSE.md'), 'utf8');
  let cur: Section | undefined;
  for (const line of raw.split('\n')) {
    let m = line.match(/^- \[(\d+)\. ([^\]]+)\]\(([^)]+)\)/);
    if (m) {
      const file = m[3];
      const base = path.basename(file, '.md');
      cur = {
        num: +m[1], title: m[2], file,
        kind: base.startsWith('phase-') ? 'phase' : base === 'capstones' ? 'capstones' : 'doc',
        href: base.startsWith('phase-') ? '' : `/${base}/`,
        items: [],
      };
      sections.push(cur);
      continue;
    }
    m = line.match(/^\s+- \[(Module|Capstone) (\d+): ([^\]]+)\]\([^)]*\)\s*—\s*`([^`]+)`/);
    if (m && cur) {
      const kind = m[1] === 'Module' ? 'module' : 'capstone';
      const n = +m[2];
      const slug = `${kind === 'module' ? 'm' + String(n).padStart(2, '0') : 'c' + n}-${slugify(m[3])}`;
      cur.items.push({
        kind, n, title: m[3], pkg: m[4], slug, section: cur,
        href: `/${kind === 'module' ? 'modules' : 'capstones'}/${slug}/`,
      });
    }
  }
  for (const s of sections) if (s.kind === 'phase') s.href = s.items[0].href;
}
export const modules = sections.flatMap((s) => s.items.filter((i) => i.kind === 'module'));
export const capstones = sections.flatMap((s) => s.items.filter((i) => i.kind === 'capstone'));

/** Reading order for prev/next. */
export const flat: FlatPage[] = sections.flatMap((s) =>
  s.kind === 'phase'
    ? s.items.map((i) => ({ title: `Module ${i.n}: ${i.title}`, href: i.href }))
    : s.kind === 'capstones'
      ? [{ title: 'Capstone Projects', href: s.href }, ...s.items.map((i) => ({ title: `Capstone ${i.n}: ${i.title}`, href: i.href }))]
      : [{ title: s.title, href: s.href }],
);

// ---------- code browser file index ----------
const CODE_ROOTS = ['ds', 'algo', 'problems', 'capstone'];
const CODE_EXT = new Set(['.go', '.md', '.txt', '.json', '.in', '.out', '.tsv', '.sh', '.log']);
export const codeFiles = new Set<string>();
export const codeDirs = new Set<string>();
function walk(rel: string) {
  codeDirs.add(rel);
  for (const e of fs.readdirSync(path.join(ROOT, rel), { withFileTypes: true })) {
    if (e.name.startsWith('.')) continue;
    const p = `${rel}/${e.name}`;
    if (e.isDirectory()) walk(p);
    else if (CODE_EXT.has(path.extname(e.name)) && fs.statSync(path.join(ROOT, p)).size < 150_000) codeFiles.add(p);
  }
}
for (const r of CODE_ROOTS) if (fs.existsSync(path.join(ROOT, r))) walk(r);
export const codeRoots = CODE_ROOTS.filter((r) => codeDirs.has(r));
export const problemCount = [...codeFiles].filter((f) => /^problems\/m\d+\/p\d+\.go$/.test(f)).length;

export function dirEntries(dir: string) {
  const prefix = dir ? dir + '/' : '';
  const out = new Map<string, boolean>();
  for (const d of codeDirs) if (d.startsWith(prefix) && !d.slice(prefix.length).includes('/') && d !== dir) out.set(d, true);
  for (const f of codeFiles) if (f.startsWith(prefix) && !f.slice(prefix.length).includes('/')) out.set(f, false);
  return [...out].map(([p, isDir]) => ({ path: p, name: p.slice(prefix.length), isDir }))
    .sort((a, b) => Number(b.isDir) - Number(a.isDir) || a.name.localeCompare(b.name, undefined, { numeric: true }));
}
export const readFile = (rel: string) => fs.readFileSync(path.join(ROOT, rel), 'utf8');

// ---------- link rewriting ----------
function docHref(file: string): string | undefined {
  const b = path.posix.basename(file, '.md');
  if (file === 'COURSE.md') return url('/');
  if (!file.startsWith('course/')) return undefined;
  if (b.startsWith('phase-')) return url(sections.find((s) => s.file === file)?.href ?? '/');
  return url(`/${b}/`);
}
function mapHref(href: string, from: string): string {
  if (/^[a-z][a-z0-9+.-]*:/i.test(href)) return href;
  const [p, hash = ''] = href.split('#');
  const anchor = hash.match(/^(module|capstone)-(\d+)-/);
  if (anchor) {
    const it = [...modules, ...capstones].find((i) => i.kind === anchor[1] && i.n === +anchor[2]);
    if (it) return url(it.href);
  }
  if (!p) return `#${hash}`;
  const resolved = path.posix.normalize(path.posix.join(path.posix.dirname(from), p)).replace(/\/$/, '');
  const doc = docHref(resolved);
  if (doc) return hash ? `${doc}#${hash}` : doc;
  if (codeFiles.has(resolved) || codeDirs.has(resolved)) return url(`/code/${resolved}/`);
  return `${GH}/blob/main/${resolved}`;
}
export const rewriteLinks = (md: string, from: string) =>
  md.replace(/\]\(([^)\s]+)\)/g, (_m, h) => `](${mapHref(h, from)})`);

// ---------- markdown splitting & rendering ----------
const fenceRe = /^\s*(```+|~~~+)/;
/** Apply fn to each line that is outside a fenced code block. */
function mapOutsideFences(lines: string[], fn: (l: string) => string) {
  let fence = '';
  return lines.map((l) => {
    const m = l.match(fenceRe);
    if (m) {
      if (!fence) fence = m[1][0];
      else if (m[1][0] === fence) fence = '';
      return l;
    }
    return fence ? l : fn(l);
  });
}
function tidy(lines: string[], promote: boolean) {
  let out = lines.slice();
  while (out.length && /^(\s*|---)$/.test(out[out.length - 1])) out.pop();
  if (promote) out = mapOutsideFences(out, (l) => (/^###/.test(l) ? l.slice(1) : l));
  return out.join('\n');
}

export interface Doc { title: string; body: string; from: string; }
const cache = new Map<string, Doc>();
function loadSplit(file: string) {
  const parts = new Map<string, string[]>();
  const intro: string[] = [];
  let key = '';
  let fence = '';
  const lines = readFile(file).split('\n');
  for (const l of lines) {
    const fm = l.match(fenceRe);
    if (fm) {
      if (!fence) fence = fm[1][0];
      else if (fm[1][0] === fence) fence = '';
    }
    const h = !fence && l.match(/^## (Module|Capstone) (\d+):/);
    if (h) { key = `${h[1].toLowerCase()}-${h[2]}`; parts.set(key, []); continue; }
    (key ? parts.get(key)! : intro).push(l);
  }
  return { parts, intro };
}
export function getDoc(kind: 'doc' | 'overview' | 'module' | 'capstone', file: string, n?: number): Doc {
  const ck = `${kind}:${file}:${n}`;
  const hit = cache.get(ck);
  if (hit) return hit;
  let doc: Doc;
  if (kind === 'doc') {
    const lines = readFile(file).split('\n');
    const title = lines[0].replace(/^#\s*\d+\.\s*/, '');
    doc = { title, from: file, body: tidy(lines.slice(1), false) };
  } else {
    const { parts, intro } = loadSplit(file);
    if (kind === 'overview') {
      doc = { title: intro[0].replace(/^#\s*\d+\.\s*/, ''), from: file, body: tidy(intro.slice(1), false) };
    } else {
      doc = { title: '', from: file, body: tidy(parts.get(`${kind}-${n}`) ?? [], true) };
    }
  }
  cache.set(ck, doc);
  return doc;
}

let proc: Promise<MarkdownRenderer> | undefined;
export async function renderMarkdown(md: string) {
  proc ??= createMarkdownProcessor({
    gfm: true,
    smartypants: false,
    syntaxHighlight: { type: 'shiki', excludeLangs: [] },
    shikiConfig: { themes: { light: 'one-light', dark: 'one-dark-pro' }, defaultColor: false } as any,
  });
  const r = await (await proc).render(md);
  return { html: r.code, headings: r.metadata.headings as { depth: number; slug: string; text: string }[] };
}
export async function renderDoc(d: Doc) {
  return renderMarkdown(rewriteLinks(d.body, d.from));
}
export async function renderCode(content: string, lang: string) {
  const longest = Math.max(0, ...(content.match(/`+/g) ?? []).map((s) => s.length));
  const fence = '`'.repeat(Math.max(3, longest + 1));
  return (await renderMarkdown(`${fence}${lang}\n${content.replace(/\n$/, '')}\n${fence}`)).html;
}
export const langOf = (f: string) =>
  ({ '.go': 'go', '.json': 'json', '.sh': 'bash', '.md': 'markdown' } as Record<string, string>)[path.extname(f)] ?? 'text';
