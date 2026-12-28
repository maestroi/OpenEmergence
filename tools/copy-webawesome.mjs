#!/usr/bin/env node
// tools/copy-webawesome.mjs — copy the used Web Awesome 3.16.0 files into
// the repository, again, from the npm package.
//
//   node tools/copy-webawesome.mjs
//
// Source: node_modules/@awesome.me/webawesome if present, otherwise
// `npm pack @awesome.me/webawesome@3.16.0` into a temporary directory.
// Only the files the page uses are copied, following the import graph of
// the component entry points below (chunks they load, nothing else) and
// the @import chain of the default theme. The licence goes with them,
// and the library's guide for the parts used lands beside web/PANELS.md
// in web/PANELS-guide/. The page loads the result from its own server;
// nothing is fetched at run time. Run this again after bumping
// VERSION below, and update web/PANELS.md's version note to match.
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const VERSION = '3.16.0';
const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const OUT = path.join(ROOT, 'web/vendor/webawesome');
const GUIDE_OUT = path.join(ROOT, 'web/PANELS-guide');

// The parts the panels use (see web/PANELS.md). Add a part here, re-run,
// and the copy follows its imports.
const ENTRIES = [
  'components/button/button.js',
  'components/drawer/drawer.js',
  'components/dialog/dialog.js',
  'components/tab-group/tab-group.js',
  'components/tab/tab.js',
  'components/tab-panel/tab-panel.js',
  'components/details/details.js',
  'components/card/card.js',
  'components/badge/badge.js',
  'components/divider/divider.js',
  'components/tooltip/tooltip.js',
  'components/callout/callout.js',
  'components/input/input.js',
  'components/icon/icon.js',
  'components/icon/library.js',
];
const THEME_ENTRY = 'styles/themes/default.css';
const GUIDE_FILES = [
  'SKILL.md',
  'references/installation.md',
  'references/themes.md',
  'references/customizing.md',
  'references/usage.md',
  'references/choosing-components.md',
  ...['button', 'drawer', 'dialog', 'tab', 'tab-group', 'tab-panel', 'details',
    'card', 'badge', 'divider', 'tooltip', 'callout', 'input', 'icon']
    .map(c => 'references/components/' + c + '.md'),
];

function findPackage() {
  const local = path.join(ROOT, 'node_modules/@awesome.me/webawesome');
  if (fs.existsSync(path.join(local, 'package.json'))) return local;
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'webawesome-'));
  const tgz = execFileSync('npm', ['pack', `@awesome.me/webawesome@${VERSION}`, '--silent'], { cwd: tmp, encoding: 'utf8' }).trim().split('\n').pop();
  execFileSync('tar', ['xzf', path.join(tmp, tgz), '-C', tmp], { stdio: 'inherit' });
  return path.join(tmp, 'package');
}

const pkgDir = findPackage();
const pkgJson = JSON.parse(fs.readFileSync(path.join(pkgDir, 'package.json'), 'utf8'));
if (pkgJson.version !== VERSION) {
  console.error(`FAIL: package version ${pkgJson.version}, want ${VERSION}`);
  process.exit(1);
}
const SRC = path.join(pkgDir, 'dist-cdn');

const seen = new Set();
const queue = [...ENTRIES, THEME_ENTRY];
while (queue.length) {
  const rel = queue.pop();
  if (seen.has(rel)) continue;
  seen.add(rel);
  const text = fs.readFileSync(path.join(SRC, rel), 'utf8');
  const dir = path.dirname(rel);
  for (const m of text.matchAll(/(?:from|import)\s*['"](\.[^'"]+)['"]/g)) {
    const dep = path.posix.normalize(path.posix.join(dir, m[1]));
    if (dep.endsWith('.js') || dep.endsWith('.css')) queue.push(dep);
  }
  for (const m of text.matchAll(/@import\s+url\(['"]([^'"]+)['"]\)/g)) {
    queue.push(path.posix.normalize(path.posix.join(dir, m[1])));
  }
}

fs.rmSync(OUT, { recursive: true, force: true });
let bytes = 0;
for (const rel of [...seen].sort()) {
  const dest = path.join(OUT, rel);
  fs.mkdirSync(path.dirname(dest), { recursive: true });
  fs.copyFileSync(path.join(SRC, rel), dest);
  bytes += fs.statSync(dest).size;
}
const licence = path.join(OUT, 'LICENSE');
fs.copyFileSync(path.join(pkgDir, 'LICENSE.md'), licence);
bytes += fs.statSync(licence).size;

fs.rmSync(GUIDE_OUT, { recursive: true, force: true });
for (const rel of GUIDE_FILES) {
  const dest = path.join(GUIDE_OUT, rel);
  fs.mkdirSync(path.dirname(dest), { recursive: true });
  fs.copyFileSync(path.join(SRC, 'skills/webawesome', rel), dest);
}
console.log(`webawesome ${VERSION}: ${seen.size} files, ${bytes} bytes (uncompressed) -> web/vendor/webawesome/`);
console.log(`guide: ${GUIDE_FILES.length} files -> web/PANELS-guide/`);
