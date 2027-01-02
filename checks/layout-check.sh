#!/bin/sh
# checks/layout-check.sh — the layout check (GOAL.md "A layout check that
# measures", part 1 of the panels goal).
#
# Plays a village of 400 days (seed 1, --llm stub), serves it keeping
# running, and in a real headless browser opens every panel of today's
# page at both sizes — 1280x800 and 390x844:
#   closed, families (list), families-tree, discoveries, villagers,
#   villager, admin
# and measures what a person would call broken:
#   clipped-text      text cut off, also with "…", or sticking out of
#                     its box / of the viewport
#   broken-word       a word broken over two lines
#   small-pressable   something that can be pressed is smaller than
#                     44x44 pixels on the phone; on a desktop a button
#                     under the page's usual 30px height (the convention
#                     the panel checks already use)
#   covered-pressable something that can be pressed lies under
#                     something else (an open sheet on the phone may
#                     cover what is behind it; things scrolled out of
#                     view are left out)
#   horizontal-scroll the page scrolls sideways
#   page-error        an error in the page
# One fault is one line: size, panel, element, what is wrong and the
# text or pixels. The same fault in many rows of a list is one line.
# A new panel is one more entry in the PANELS sequence in drive.js
# below (open it, wait for it, audit it) — no other change.
#
# On every run the check also tests itself: one fault of each kind is
# put into the open page on purpose, at both sizes, and the audit must
# name it.
#
# What it finds is compared with checks/layout-baseline.txt, the list
# of faults present before this goal (for now also those in Families
# and the villager's panel). A fault that is not on the list fails,
# and so does a line on the list that is no longer true. The page
# itself is unchanged by this part.
# Report: .git/openloop-evidence/layout-check.txt. Takes at most a
# minute.
set -u
cd "$(dirname "$0")/.." || exit 1
START=$(date +%s)
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8963}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
BASELINE="$PWD/checks/layout-baseline.txt"
[ -f "$BASELINE" ] || die "baseline list missing: $BASELINE"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
# A village of 400 days, seed 1, stub brain.
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
# Serve from the throwaway directory, so the admin panel's saves list
# starts empty and the audit does not depend on saves/ in the repo.
(cd "$TMP" && exec "$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1) & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp, baselinePath] = process.argv.slice(2);

// The audit, run inside the page. It looks into shadow roots, and
// leaves out what is scrolled out of view when it asks what covers
// a button. One line per fault, grouped by kind + element, so the
// same fault in many rows of a list is one line.
function layoutAudit(panel, width, height) {
  const faults = [], seen = new Set();
  const norm = s => String(s || '').replace(/\|/g, '/').replace(/\d+/g, '#').replace(/\s+/g, ' ').trim().slice(0, 48);
  function desc(el) {
    if (!el || !el.tagName) return 'document';
    const normId = id => '#' + id.replace(/-\d+$/, '-#');
    if (el.id) return normId(el.id);
    let d = el.tagName.toLowerCase();
    const cls = (typeof el.className === 'string' ? el.className : '').trim().split(/\s+/).filter(Boolean).slice(0, 2);
    if (cls.length) d += '.' + cls.join('.');
    const p = el.parentElement;
    if (p && p.id) return normId(p.id) + ' ' + d;
    const host = el.getRootNode && el.getRootNode().host;
    if (host && host.id) return normId(host.id) + ' ' + d;
    if (p && typeof p.className === 'string' && p.className.trim()) return '.' + p.className.trim().split(/\s+/)[0] + ' ' + d;
    return d;
  }
  function add(kind, el, detail) {
    const key = width + '|' + panel + '|' + kind + '|' + desc(el);
    if (seen.has(key)) return;
    seen.add(key);
    faults.push(width + 'x' + height + ' | ' + panel + ' | ' + kind + ' | ' + desc(el) + ' | ' + detail);
  }
  const all = [];
  (function walk(root) {
    for (const n of [...root.childNodes]) {
      if (n.nodeType !== 1) continue;
      all.push(n);
      if (n.shadowRoot) walk(n.shadowRoot); else walk(n);
    }
  })(document);
  const isVisible = el => {
    if (el.checkVisibility && !el.checkVisibility()) return false; // in a closed menu it still has a size
    const cs = getComputedStyle(el);
    if (cs.display === 'none' || cs.visibility === 'hidden' || cs.visibility === 'collapse') return false;
    const r = el.getBoundingClientRect();
    return r.width > 0 && r.height > 0;
  };
  const isScroll = v => v === 'auto' || v === 'scroll';
  // Ancestors through shadow roots: a part inside a wa-* host is
  // clipped and scrolled by the host's ancestors, not by its
  // shadow root, so parentElement alone misses them.
  const ancestors = el => {
    const out = [];
    let node = el;
    while (node) {
      const parent = node.parentElement;
      if (parent) { out.push(parent); node = parent; continue; }
      const root = node.getRootNode && node.getRootNode();
      if (root && root.host) { node = root.host; continue; }
      break;
    }
    return out;
  };
  const clipsAncestor = el => {
    for (const p of ancestors(el)) {
      const cs = getComputedStyle(p);
      if (['hidden', 'clip'].includes(cs.overflowX) || ['hidden', 'clip'].includes(cs.overflowY) || isScroll(cs.overflowX) || isScroll(cs.overflowY)) return true;
    }
    return false;
  };
  // On a phone the emulation can widen innerWidth itself to fit the
  // widest thing, so compare with the size asked for, not only innerWidth.
  if (document.documentElement.scrollWidth > width + 1 || innerWidth > width + 1)
    add('horizontal-scroll', null, 'scrollWidth ' + document.documentElement.scrollWidth + 'px > viewport width ' + width + 'px (innerWidth ' + innerWidth + 'px)');
  for (const el of all) {
    if (['SCRIPT', 'STYLE', 'CANVAS', 'SVG', 'PATH'].includes(el.tagName)) continue;
    if (!isVisible(el)) continue;
    const r = el.getBoundingClientRect(), cs = getComputedStyle(el);
    const parent = el.parentElement;
    if (parent && isVisible(parent) && cs.position !== 'absolute' && cs.position !== 'fixed') {
      const pcs = getComputedStyle(parent), pr = parent.getBoundingClientRect();
      const parentClips = ['hidden', 'clip'].includes(pcs.overflowX) || ['hidden', 'clip'].includes(pcs.overflowY) || isScroll(pcs.overflowX) || isScroll(pcs.overflowY);
      if (!parentClips && (r.right > pr.right + 1 || r.left < pr.left - 1 || r.bottom > pr.bottom + 1 || r.top < pr.top - 1))
        add('clipped-text', el, 'rect ' + Math.round(r.width) + 'x' + Math.round(r.height) + 'px at ' + Math.round(r.left) + ',' + Math.round(r.top) + ' sticks out of its parent ' + Math.round(pr.width) + 'x' + Math.round(pr.height) + 'px, text "' + norm(el.textContent) + '"');
    }
    if (!clipsAncestor(el) && (r.right > innerWidth + 1 || r.left < -1 || r.bottom > innerHeight + 1 || r.top < -1))
      add('clipped-text', el, 'rect ' + Math.round(r.width) + 'x' + Math.round(r.height) + 'px at ' + Math.round(r.left) + ',' + Math.round(r.top) + ' sticks out of the viewport ' + innerWidth + 'x' + innerHeight + ', text "' + norm(el.textContent) + '"');
    let direct = '';
    for (const n of el.childNodes) if (n.nodeType === 3) direct += n.textContent;
    if (direct.trim()) {
      if ((['hidden', 'clip'].includes(cs.overflowX) && el.scrollWidth > el.clientWidth + 1) ||
          (['hidden', 'clip'].includes(cs.overflowY) && el.scrollHeight > el.clientHeight + 1))
        add('clipped-text', el, 'scrollWidth ' + el.scrollWidth + 'px x scrollHeight ' + el.scrollHeight + 'px > client ' + el.clientWidth + 'x' + el.clientHeight + 'px, text "' + norm(direct) + '"');
      else if (cs.textOverflow === 'ellipsis' && el.scrollWidth > el.clientWidth + 1)
        add('clipped-text', el, 'text-overflow ellipsis, scrollWidth ' + el.scrollWidth + 'px > clientWidth ' + el.clientWidth + 'px, text "' + norm(direct) + '"');
    }
    if ((cs.wordBreak === 'break-all' || cs.wordBreak === 'break-word' || cs.overflowWrap === 'anywhere' || cs.overflowWrap === 'break-word') && cs.textOverflow !== 'ellipsis') {
      for (const n of el.childNodes) {
        if (n.nodeType !== 3) continue;
        const re = /[A-Za-z][A-Za-z]{7,}/g; let m;
        while ((m = re.exec(n.textContent))) {
          if (m[0].includes('-')) continue;
          const range = document.createRange();
          range.setStart(n, m.index); range.setEnd(n, m.index + m[0].length);
          const rects = range.getClientRects();
          if (rects.length > 1 && Math.max(...[...rects].map(q => q.top)) - Math.min(...[...rects].map(q => q.top)) > 2) {
            add('broken-word', el, 'word "' + norm(m[0]) + '" over ' + rects.length + ' lines');
            break;
          }
        }
      }
    }
  }
  const PRESSABLE = 'button, a[href], input, select, textarea, summary, [role="button"], .villager-row';
  const SHEETS = ['#families', '#discoveries', '#away', '#familyPicker'];
  for (const el of all) {
    if (!el.matches || !el.matches(PRESSABLE)) continue;
    if (el.disabled || el.type === 'hidden') continue;
    if (!isVisible(el)) continue;
    const r = el.getBoundingClientRect();
    if (width < 700) {
      if (r.width < 43.5 || r.height < 43.5)
        add('small-pressable', el, Math.round(r.width) + 'x' + Math.round(r.height) + 'px < 44x44px on the phone, text "' + norm(el.textContent || el.getAttribute('aria-label') || el.placeholder || '') + '"');
    } else if ((el.tagName === 'BUTTON' || el.tagName === 'SUMMARY') && r.height < 29.5) {
      add('small-pressable', el, Math.round(r.height) + 'px high < 30px on the desktop, text "' + norm(el.textContent || el.getAttribute('aria-label') || el.placeholder || '') + '"');
    }
    const cx = r.x + r.width / 2, cy = r.y + r.height / 2;
    if (cx < 0 || cx > innerWidth || cy < 0 || cy > innerHeight) continue;
    let scrolledOut = false;
    for (const p of ancestors(el)) {
      const pcs = getComputedStyle(p);
      if (isScroll(pcs.overflowX) || isScroll(pcs.overflowY)) {
        const pr = p.getBoundingClientRect();
        if (cx < pr.left - 1 || cx > pr.right + 1 || cy < pr.top - 1 || cy > pr.bottom - 1) { scrolledOut = true; break; }
      }
    }
    if (scrolledOut) continue;
    const sheet = (width < 700 ? SHEETS.concat('#admin') : SHEETS).find(s => document.querySelector(s + ':not([hidden])'));
    for (const [fx, fy] of [[0.5, 0.5], [0.25, 0.25], [0.25, 0.75], [0.75, 0.25], [0.75, 0.75]]) {
      const hit = document.elementFromPoint(r.x + r.width * fx, r.y + r.height * fy);
      if (!hit || hit === el || el.contains(hit) || hit.contains(el)) continue;
      // The hit may be inside a shadow root (a wa-* part): walk to the
      // outermost host before deciding what covers what.
      let hitHost = hit; while (hitHost && hitHost.getRootNode && hitHost.getRootNode() !== hitHost && hitHost.getRootNode().host) hitHost = hitHost.getRootNode().host;
      if (hitHost === el) continue;
      // A pressable inside a shadow root (a wa-* button's inner
      // button) whose hit lands on its own host is not covered: the
      // host is itself, seen from outside its shadow root.
      if (hitHost === (el.getRootNode && el.getRootNode().host)) continue;
      if (el.classList.contains('talk-sign') && !hit.closest('.talk-sign')) continue; // it stands over two people on the map, and walks under whatever is open there
      if (!el.hasAttribute('data-layout-fault') && sheet && (hit.closest(sheet) || hitHost.closest?.(sheet)) && !el.closest(sheet)) continue; // an open sheet may cover what is behind it (a self-test fault must still be named, even under a modal drawer)
      add('covered-pressable', el, 'hit ' + (hit.id ? '#' + hit.id : hit.tagName.toLowerCase()) + ' at ' + Math.round(fx * 100) + '%,' + Math.round(fy * 100) + '% of ' + Math.round(r.width) + 'x' + Math.round(r.height) + 'px, text "' + norm(el.textContent || el.getAttribute('aria-label') || '') + '"');
      break;
    }
  }
  return faults;
}
const SLEEP = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile', 'about:blank'], { stdio: 'ignore' });
  const report = [];
  const allFaults = [];
  try {
    let page;
    for (let t = 0; t < 50 && !page; t++) {
      await SLEEP(200);
      page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null);
    }
    need(page, 'no chrome page');
    const ws = new WebSocket(page.webSocketDebuggerUrl);
    await new Promise(r => { ws.onopen = r; });
    let n = 0; const wait = new Map(), errors = [];
    ws.onmessage = e => {
      const m = JSON.parse(e.data);
      if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
      if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
      if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value).join(' '));
      if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
    };
    const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
    const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
    const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await SLEEP(150); } throw new Error('never: ' + what); };
    const click = async (find, what) => {
      const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2; const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y] : null })()`);
      need(at, what + ' cannot be clicked');
      for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
      await SLEEP(250);
    };
    await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
    const installAudit = async () => {
    await run('window.__layoutAudit = ' + layoutAudit.toString());
    await run(`window.__injectLayoutFault = kind => {
      document.getElementById('layout-fault')?.remove();
      document.getElementById('layout-fault-cover')?.remove();
      const d = document.createElement((kind === 'small' || kind === 'covered') ? 'button' : 'div');
      d.id = 'layout-fault'; d.setAttribute('data-layout-fault', kind);
      d.style.position = 'fixed'; d.style.zIndex = '999'; d.style.background = '#c00'; d.style.color = '#fff';
      if (kind === 'cutoff') { d.style.cssText += 'top:20px;left:20px;width:70px;overflow:hidden;white-space:nowrap;'; d.textContent = 'LAYOUT-FAULT cutoff text that is far too long to fit in this box'; }
      else if (kind === 'broken') { d.style.cssText += 'top:20px;left:20px;width:60px;word-break:break-all;'; d.textContent = 'LAYOUT-FAULT Supercalifragilisticexpialidocious'; }
      else if (kind === 'small') { d.style.cssText += 'top:20px;left:20px;width:20px;height:20px;min-height:0;padding:0;'; d.textContent = 'x'; }
      else if (kind === 'covered') { d.style.cssText += 'top:20px;left:20px;width:60px;height:60px;'; d.textContent = 'LAYOUT-FAULT covered';
        const cover = document.createElement('div'); cover.id = 'layout-fault-cover'; cover.setAttribute('data-layout-fault', 'covered');
        cover.style.cssText = 'position:fixed;z-index:1000;top:20px;left:20px;width:80px;height:80px;background:#00c;';
        document.body.append(cover); }
      else if (kind === 'wide') { d.style.cssText += 'position:absolute;top:20px;left:0;height:10px;width:' + (innerWidth + 200) + 'px;background:#c00;'; d.textContent = 'LAYOUT-FAULT wide'; }
      document.body.append(d); return true; }`);
    };
    const collect = async (panel, width, height, errStart) => {
      await SLEEP(250);
      const faults = await run(`window.__layoutAudit(${JSON.stringify(panel)}, ${width}, ${height})`);
      if (errors.length > errStart)
        faults.push(width + 'x' + height + ' | ' + panel + ' | page-error | page | ' + String(errors[errors.length - 1]).replace(/\|/g, '/').replace(/\d+/g, '#').replace(/\s+/g, ' ').trim().slice(0, 48));
      return faults;
    };
    const openPage = async () => {
      await send('Page.navigate', { url });
      await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
      await installAudit(); // a navigation wipes the helpers installed on the old page
      await SLEEP(400);
    };
    // One size, in order: every panel of the page. A new panel is one
    // more block here: open it, wait for it, audit it.
    async function runSize(width, height, mobile) {
      await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
      await openPage();
      let errStart = errors.length;
      if (width >= 700 && await run(`!document.getElementById('panel').hidden`)) {
        await click(`document.getElementById('close')`, 'close the inspector');
        await until(`document.getElementById('panel').hidden`, 'everything closed');
      }
      allFaults.push(...await collect('closed', width, height, errStart));
      errStart = errors.length;
      await click(`document.getElementById('familiesBtn')`, 'the Families button');
      await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li').length > 0`, 'the families list');
      allFaults.push(...await collect('families', width, height, errStart));
      await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family');
      await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the family tree');
      allFaults.push(...await collect('families-tree', width, height, errStart));
      await click(`document.getElementById('familiesClose')`, 'close families');
      await until(`document.getElementById('families').hidden`, 'families closed');
      errStart = errors.length;
      await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button');
      await until(`!document.getElementById('discoveries').hidden && document.querySelectorAll('#discoveriesList li').length > 0`, 'the discoveries list');
      allFaults.push(...await collect('discoveries', width, height, errStart));
      await click(`document.getElementById('discoveriesClose')`, 'close discoveries');
      await until(`document.getElementById('discoveries').hidden`, 'discoveries closed');
      errStart = errors.length;
      if (await run(`document.getElementById('panel').hidden && document.documentElement.clientWidth >= 700`)) {
        await click(`document.getElementById('inspect')`, 'the Inspector button');
        await until(`!document.getElementById('panel').hidden`, 'the inspector');
      }
      await click(`document.getElementById('listTab')`, 'the Villagers tab');
      await until(`!document.getElementById('panel').hidden && !document.getElementById('villager-list').hidden && document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list');
      allFaults.push(...await collect('villagers', width, height, errStart));
      errStart = errors.length;
      await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
      await until(`document.querySelector('#sel .title')?.textContent.trim().length > 0`, 'the villager panel');
      allFaults.push(...await collect('villager', width, height, errStart));
      errStart = errors.length;
      if (width < 700) { // Admin is in the menu there
        await click(`document.querySelector('#more summary')`, 'the menu button');
        await until(`document.getElementById('more').open`, 'the menu');
        allFaults.push(...await collect('menu', width, height, errStart));
        errStart = errors.length;
      }
      await click(`document.getElementById('adminToggle')`, 'the Admin button');
      await until(`document.body.classList.contains('admin-open')`, 'the admin panel');
      await SLEEP(400);
      allFaults.push(...await collect('admin', width, height, errStart));
      await click(`document.getElementById('adminClose')`, 'close admin');
      // Self-test at this size: one fault of each kind, put into the
      // open page on purpose, must be named by the audit.
      await openPage();
      await click(`document.getElementById('familiesBtn')`, 'the Families button for the self-test');
      await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li').length > 0`, 'the families list for the self-test');
      for (const [kind, want] of [['cutoff', 'clipped-text'], ['broken', 'broken-word'], ['small', 'small-pressable'], ['covered', 'covered-pressable'], ['wide', 'horizontal-scroll']]) {
        errStart = errors.length;
        need(await run(`window.__injectLayoutFault(${JSON.stringify(kind)})`), 'inject ' + kind);
        const faults = await collect('self-test', width, height, errStart);
        need(faults.some(f => f.includes(' | ' + want + ' | ') && (want === 'horizontal-scroll' || f.includes('#layout-fault'))), width + 'x' + height + ' self-test: audit did not name the injected ' + kind + ' fault: ' + faults.join(' ; '));
        report.push('self-test ' + width + 'x' + height + ': injected ' + kind + ' named (' + want + ')');
        await run(`document.getElementById('layout-fault')?.remove(); document.getElementById('layout-fault-cover')?.remove();`);
        await SLEEP(100);
      }
      errStart = errors.length;
      await run(`setTimeout(() => { throw new Error('LAYOUT-FAULT page error'); }, 10)`);
      await SLEEP(300);
      const faults = await collect('self-test', width, height, errStart);
      need(faults.some(f => f.includes(' | page-error | ')), width + 'x' + height + ' self-test: audit did not name the injected page error');
      report.push('self-test ' + width + 'x' + height + ': injected page-error named');
      await click(`document.getElementById('familiesClose')`, 'close families after the self-test');
    }
    await runSize(1280, 800, false);
    await runSize(390, 844, true);
    const identity = line => line.split('|').slice(0, 4).map(s => s.trim()).join(' | ');
    const baseline = fs.readFileSync(baselinePath, 'utf8').split('\n').map(s => s.trim()).filter(s => s && !s.startsWith('#')).map(identity);
    const found = [...new Set(allFaults.map(identity))].sort();
    const want = [...new Set(baseline)].sort();
    const fresh = found.filter(f => !want.includes(f));
    const stale = want.filter(f => !found.includes(f));
    report.push('faults found (' + found.length + '):');
    for (const f of allFaults) report.push('  ' + f);
    if (fresh.length) report.push('NEW faults not on the baseline list:\n' + fresh.map(f => '  ' + f).join('\n'));
    if (stale.length) report.push('STALE baseline lines no longer true:\n' + stale.map(f => '  ' + f).join('\n'));
    fs.writeFileSync(out + '/layout-check.txt', report.join('\n') + '\n');
    if (fresh.length || stale.length) { console.log('FAIL: layout check: ' + fresh.length + ' new fault(s), ' + stale.length + ' stale baseline line(s) — see ' + out + '/layout-check.txt'); process.exitCode = 1; }
    else console.log('PASS: layout check at 1280x800 and 390x844 — ' + found.length + ' known faults, all on the baseline list, self-test named every injected fault; report in ' + out + '/layout-check.txt');
  } catch (e) {
    if (allFaults.length) { report.push('partial report after failure (' + e.message + '):'); for (const f of allFaults) report.push('  ' + f); try { fs.writeFileSync(out + '/layout-check.txt', report.join('\n') + '\n'); } catch {} }
    console.log('FAIL: ' + e.message);
    process.exitCode = 1;
  } finally {
    ch.kill();
  }
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; });
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9463}" "$S" "$OUT" "$TMP" "$BASELINE" || die "the layout check failed"
ELAPSED=$(( $(date +%s) - START ))
echo "layout-check.sh: ${ELAPSED}s"
[ "$ELAPSED" -le 60 ] || die "the layout check took ${ELAPSED}s, over one minute"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: layout-check.sh"
