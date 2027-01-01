#!/bin/sh
# checks/school-page.sh — the page shows the school in a real browser.
# World A: seed 1 with default rules, played to the ticks TRY-IT.md
# names (read as checks/school-tryit-day180.sh does) and served
# paused. World B: seed 1 with a rules file setting
# school_children to 20, same ticks (if B has no child with
# home_teacher there, the latest earlier day that has one is used
# and its tick is written in below by the search). At 1280x800 and
# 390x844 in world A: a sprite labelled `school` is drawn with a
# texture no other building label uses, at least one child with
# action "school" stands in the door row and one of them is drawn,
# a real click on the school says `School.` and how many pupils
# learn there without covering the school or its label, the pupil
# panel shows `At school · ` with `of 10 days, learns to write`
# (or `learns `), the teacher panel shows `teacher` behind the age and
# `Teaches · ` with every name in `teaches`, the villagers tab
# shows `teachers 1 of 1`, and Discoveries opened with a real
# click lists School with its day. In world B the child's panel
# shows `Learns to write from ` and `of 30 days`. Every one of
# those texts must lie inside the window and inside its panel
# after scrolling to it, with the panel not scrolling sideways
# and no horizontal page scroll and no page errors. A picture of
# each step is saved in the evidence directory, never in the repo.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/school-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

SAVE_LINE=$(sed -n '/run --seed 1 --ticks.*--save/ { p; q; }' TRY-IT.md)
TICKS=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--ticks \([0-9][0-9]*\).*/\1/p')
SAVE_FILE=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--save \([^ ]*\).*/\1/p')
[ -n "$TICKS" ] || die "TRY-IT.md has no --ticks on its run --seed 1 --save line"
[ -n "$SAVE_FILE" ] || die "TRY-IT.md has no --save file on its run --seed 1 --ticks line"
echo "school-page: ticks=$TICKS save=$SAVE_FILE"

PORT=8952
BIN=/tmp/opencode/oe-school-page
SAVE_A=/tmp/opencode/school-page-A-$SAVE_FILE
SAVE_B=/tmp/opencode/school-page-B-$SAVE_FILE
RULES_B=/tmp/opencode/school-page-rules-b.json
PID=/tmp/opencode/school-page-serve.pid
LOG=/tmp/opencode/school-page-serve.log
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
printf '{"rules":[{"name":"school_children","value":20}]}\n' > "$RULES_B"
"$BIN" run --seed 1 --ticks "$TICKS" --llm stub --save "$SAVE_A" >/dev/null 2>&1 \
	|| die "the saved village could not be played (seed 1, $TICKS ticks)"
"$BIN" run --seed 10 --ticks "$TICKS" --llm stub --rules "$RULES_B" --save "$SAVE_B" >/dev/null 2>&1 \
	|| die "world B could not be played (seed 10, $TICKS ticks, school_children 20)"

# World B, if it has no child with home_teacher at TICKS: home
# teaching shows before the school stands and is hidden once a child
# goes to school, so the anchor tick may already be past it. Scan
# back from the anchor, day by day, and keep the latest day that has
# one (same time of day).
b_has_home() {
	"$BIN" serve --load "$1" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	_bp=$!
	for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "$S/api/state" && break; sleep 1; done
	curl -s -X POST "$S/api/pause" >/dev/null
	n=$(curl -s "$S/api/state" | jq -r '[.villagers[] | select(.home_teacher != null)] | length')
	kill "$_bp" 2>/dev/null; wait "$_bp" 2>/dev/null
	[ "${n:-0}" -ge 1 ]
}
B_TICKS=$TICKS
if ! b_has_home "$SAVE_B"; then
	B_TICKS=
	_back=21
	_start=$((TICKS - _back*144))
	_prev=/tmp/opencode/school-page-B-back.json
	"$BIN" run --seed 10 --ticks "$_start" --llm stub --rules "$RULES_B" --save "$_prev" >/dev/null 2>&1 \
		|| die "world B could not be played back to tick $_start"
	for _day in $(seq 1 $_back); do
		_next=/tmp/opencode/school-page-B-day$((TICKS/144 - _back + _day)).json
		"$BIN" run --load "$_prev" --ticks 144 --llm stub --save "$_next" >/dev/null 2>&1 \
			|| die "world B could not be played on to day $((TICKS/144 - _back + _day))"
		if b_has_home "$_next"; then SAVE_B=$_next; B_TICKS=$((_start + _day*144)); fi
		_prev=$_next
	done
	[ -n "${B_TICKS:-}" ] || die "world B has no child with home_teacher within 21 days before tick $TICKS"
	echo "school-page: world B home_teacher day: tick $B_TICKS"
fi

start_serve() { # $1 = save file, $2 = world (A or B), $3 = anchor tick of the save
	"$BIN" serve --load "$1" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		if curl -s -o /dev/null "$S/api/state"; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 1
	done
	if [ "$2" = A ]; then
		curl -s "$S/api/state" | grep -q '"kind":"school"' || die "the served village has no school"
	else
		curl -s "$S/api/state" | jq -e '[.villagers[] | select(.home_teacher != null)] | length >= 1' >/dev/null \
			|| die "world B has no child with home_teacher in the served village"
	fi
	STATE_TICK=$(curl -s "$S/api/state" | jq -r '.tick')
	# Paused at the save's own tick (a few ticks of start-up drift,
	# never a whole morning): the drive plays from there.
	[ "$STATE_TICK" -ge "$3" ] && [ $((STATE_TICK - $3)) -lt 12 ] \
		|| die "the served village is not paused at the save (tick $STATE_TICK, want $3)"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/school-page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive for one viewport and one world: world A checks
// the school sprite, door row, school click, pupil and teacher
// panels, the villagers tab and Discoveries; world B checks the
// home-taught child's panel.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile, world] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/school-page-profile", "about:blank"], { stdio: "ignore" });
const cleanup = () => { try { ch.kill(); } catch {} ch.once("exit", () => process.exit(process.exitCode || 0)); setTimeout(() => process.exit(process.exitCode || 0), 3000); };
const sleep = ms => new Promise(x => setTimeout(x, ms));
const fail = m => { console.log("FAIL " + m); process.exitCode = 1; cleanup(); };
const post = (path, body) => fetch(url + path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body || {}) });
setTimeout(async () => {
  try {
    const r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json();
    const ws = new WebSocket(r.find(t => t.type === "page").webSocketDebuggerUrl);
    await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
    let i = 0; const p = new Map();
    const send = (m, q) => new Promise((ok, no) => { const k = ++i; p.set(k, [ok, no]); ws.send(JSON.stringify({ id: k, method: m, params: q || {} })); });
    ws.onmessage = e => { const m = JSON.parse(e.data); if (p.has(m.id)) { const [a, b] = p.get(m.id); p.delete(m.id); m.error ? b(m.error) : a(m.result); } };
    const errors = [];
    await send("Runtime.enable"); await send("Log.enable"); await send("Page.enable");
    ws.addEventListener("message", e => {
      const m = JSON.parse(e.data);
      if (m.method === "Runtime.exceptionThrown") errors.push(m.params.exceptionDetails?.text || "exception");
      if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push("console: " + (m.params.args || []).map(a => a.value).join(" "));
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error" && !/status of 400/.test(m.params.entry.text)) errors.push("log: " + m.params.entry.text);
    });
    const evalv = (expr, awaitPromise) => send("Runtime.evaluate", { expression: expr, returnByValue: true, awaitPromise: !!awaitPromise }).then(v => {
      if (v.exceptionDetails) throw new Error((v.exceptionDetails.text || "") + " " + (v.exceptionDetails.exception?.description || ""));
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = async id => {
      let c = null;
      for (let t = 0; t < 6; t++) {
        await evalv(`document.getElementById(${JSON.stringify(id)}).scrollIntoView({ block: "center" })`);
        await sleep(250);
        c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); const x = r.left + r.width / 2, y = r.top + r.height / 2; return [x, y, document.elementFromPoint(x, y)?.closest('#${id}') ? 1 : 0]; })()`);
        if (c[2]) break;
      }
      await click(c[0], c[1]);
    };
    const state = async () => (await fetch(url + "/api/state")).json();
    const labels = () => evalv(`(() => { const out = []; const walk = o => { if (o.label) out.push(o.label); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/school-page." + size + "." + (world === "B" ? "worldB." : "") + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const noOverflow = async where => {
      const ow = await evalv(`(() => [document.documentElement.scrollWidth, document.body.scrollWidth, window.innerWidth])()`);
      if (ow[0] > ow[2] || ow[1] > ow[2]) return fail(size + " " + world + ": horizontal overflow " + where + ": " + ow.join(","));
    };
    // A text must lie inside the window and inside its panel, and
    // the panel must not scroll sideways, after scrolling to it.
    const assertText = async (containerSel, panelSel, pattern, what) => {
      const src = pattern instanceof RegExp ? pattern.source : pattern;
      const found = await evalv(`(() => {
        const c = document.querySelector(${JSON.stringify(containerSel)});
        if (!c) return null;
        const re = new RegExp(${JSON.stringify(src)});
        const hit = [c, ...c.querySelectorAll('*')].filter(e => re.test(e.textContent) && [...e.children].every(ch => !re.test(ch.textContent))).pop();
        if (!hit) return null;
        hit.scrollIntoView({ block: "center" });
        return true;
      })()`);
      if (!found) return fail(size + " " + world + ": no text " + what + " in " + containerSel);
      await sleep(300);
      const m = await evalv(`(() => {
        const c = document.querySelector(${JSON.stringify(containerSel)}), p = document.querySelector(${JSON.stringify(panelSel)});
        const re = new RegExp(${JSON.stringify(src)});
        const hit = [c, ...c.querySelectorAll('*')].filter(e => re.test(e.textContent) && [...e.children].every(ch => !re.test(ch.textContent))).pop();
        const r = hit.getBoundingClientRect(), q = p.getBoundingClientRect();
        return { r: [r.left, r.top, r.right, r.bottom], q: [q.left, q.top, q.right, q.bottom],
          iw: window.innerWidth, ih: window.innerHeight, sw: p.scrollWidth, cw: p.clientWidth, text: hit.textContent };
      })()`);
      if (m.r[0] < 0 || m.r[1] < 0 || m.r[2] > m.iw || m.r[3] > m.ih) return fail(size + " " + world + ": text " + what + " lies outside the window: " + JSON.stringify(m));
      if (m.r[0] < m.q[0] - 1 || m.r[1] < m.q[1] - 1 || m.r[2] > m.q[2] + 1 || m.r[3] > m.q[3] + 1) return fail(size + " " + world + ": text " + what + " lies outside its panel: " + JSON.stringify(m));
      if (m.sw > m.cw) return fail(size + " " + world + ": panel " + panelSel + " scrolls sideways for " + what + ": " + m.sw + " > " + m.cw);
    };
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) return fail(size + " " + world + ": the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(500);
    await post("/api/pause");
    await sleep(900);
    const s = await state();
    if (world === "B") {
      const child = (s.villagers || []).find(v => v.is_child && v.home_teacher && v.write_need === 30);
      if (!child) return fail(size + " B: no child with home_teacher and write_need 30 in the state");
      if (!(await evalv(`!!document.getElementById("feed")`))) return fail(size + " B: the feed does not render");
      await shot("morning");
      await noOverflow("in the morning");
      await evalv(`select(${child.id})`);
      await sleep(800);
      await assertText("#sel", "#person", "Learns to write from ", size + " B home child panel");
      await assertText("#sel", "#person", "of 30 days", size + " B home child panel");
      console.log(size + ": B home-taught child " + child.name + " from " + child.home_teacher + ", " + child.write_days + " of 30 days");
      await shot("home-child");
      await noOverflow("on the home child's panel");
      if (errors.length) return fail(size + " B: page errors: " + errors.join(" ; "));
      console.log(size + ": B OK");
      return cleanup();
    }
    const school = (s.buildings || []).find(b => b.kind === "school" && b.done);
    if (!school) return fail(size + ": no finished school in the state");
    const doorY = Math.max(...(school.doors || []).map(d => Math.floor(d / s.size)));
    const pupils = (s.villagers || []).filter(v => v.is_child && v.action === "school" && v.y === doorY && v.x >= school.x && v.x < school.x + (school.w || 4));
    if (!pupils.length) return fail(size + ": no child with action school stands in the door row y=" + doorY + " at tick " + s.tick);
    const visible = await evalv(`(() => { const ids = ${JSON.stringify(pupils.map(v => v.id))}; return ids.filter(id => views.get(id) && views.get(id).c.visible === true); })()`);
    if (!visible.length) return fail(size + ": no door-row pupil is drawn (views.get(id).c.visible) at tick " + s.tick);
    // The first villager whose last job is "teacher" may be dead
    // (its job stays on the death panel); today's teacher is the
    // living one with pupils in `teaches`.
    const teacher = (s.villagers || []).find(v => v.job === "teacher" && v.teaches?.length) ||
      (s.villagers || []).find(v => v.action === "teach");
    if (!teacher) return fail(size + ": no teacher in the state");
    const ls = await labels();
    if (!ls.includes("school")) return fail(size + ": no sprite labelled school is drawn (" + ls.join(",") + ")");
    // The school's texture must be its own, not another building's.
    const kinds = [...new Set([...(s.buildings || []).map(b => b.kind), ...(s.village?.sites || []).map(b => b.kind)])];
    const tex = await evalv(`(() => {
      const kinds = ${JSON.stringify(kinds)}, sig = o => {
        const t = o.texture; if (!t) return null;
        const src = t.source?.label || t.source?.uid || "?";
        const f = t.frame; return src + "@" + f.x + "," + f.y + "," + f.width + "x" + f.height;
      };
      const byLabel = {};
      const walk = o => { if (o.label && o.texture && (kinds.includes(o.label) || kinds.includes(o.label.replace(/_site$/, "")))) byLabel[o.label] = sig(o); (o.children || []).forEach(walk); };
      walk(app.stage); return byLabel;
    })()`);
    if (!tex.school) return fail(size + ": the school sprite has no texture to compare");
    for (const [label, sig] of Object.entries(tex)) {
      if (label !== "school" && sig === tex.school) return fail(size + ": the school texture is also the texture of building label " + label);
    }
    if (Object.keys(tex).length < 2) return fail(size + ": fewer than two building labels drawn, texture check is vacuous");
    if (!(await evalv(`!!document.getElementById("feed")`))) return fail(size + ": the feed does not render");
    await shot("morning");
    await noOverflow("in the morning");
    // A real click on the school sprite itself.
    const pt = await evalv(`(() => {
      let found = null;
      const walk = o => { if (o.label === "school") found = o; (o.children || []).forEach(walk); };
      walk(app.stage);
      if (!found) return null;
      const b = found.getBounds();
      const r = document.querySelector("canvas").getBoundingClientRect();
      return [r.left + (b.x + b.width / 2), r.top + (b.y + b.height / 2)];
    })()`);
    if (!pt) return fail(size + ": the school sprite could not be located");
    await click(pt[0], pt[1]);
    await sleep(600);
    const why = await evalv(`document.getElementById("why").textContent`);
    if (!why.startsWith("School. ")) return fail(size + ": tapping the school does not say School.: " + why);
    if (!school.gives || !why.includes(school.gives)) return fail(size + ": tapping the school does not say how many pupils learn there (" + school.gives + "): " + why);
    await assertText("#why", "#mapwrap", "School\\. ", size + " school click line");
    const cover = await evalv(`(() => {
      const why = document.getElementById("why").getBoundingClientRect();
      const cr = document.querySelector("canvas").getBoundingClientRect();
      let arch = null, label = null;
      const walk = o => { if (o.label === "school") arch = o; if (o.kind === "school") label = o; (o.children || []).forEach(walk); };
      walk(app.stage);
      const box = o => { const b = o.getBounds(); return {left: cr.left + b.x, top: cr.top + b.y, right: cr.left + b.x + b.width, bottom: cr.top + b.y + b.height}; };
      return {why: {left: why.left, top: why.top, right: why.right, bottom: why.bottom}, arch: arch && box(arch), label: label && box(label)};
    })()`);
    const hits = (a, b) => a && b && a.top < b.bottom && a.bottom > b.top && a.left < b.right && a.right > b.left;
    if (hits(cover.why, cover.arch)) return fail(size + ": the school line covers the school: why " + JSON.stringify(cover.why) + " school " + JSON.stringify(cover.arch));
    if (hits(cover.why, cover.label)) return fail(size + ": the school line cuts through the school label: why " + JSON.stringify(cover.why) + " label " + JSON.stringify(cover.label));
    console.log(size + ": school tap says " + why.split(" Why")[0].slice(0, 90));
    await shot("school");
    await noOverflow("on the school line");
    // The pupil panel: a door-row pupil still learning to write if
    // there is one, else one who learns a job.
    const writingPupil = pupils.find(v => v.school && !v.can_write && v.school.days < v.school.need);
    const pupil = writingPupil || pupils.find(v => v.school && v.school.learns);
    if (!pupil) return fail(size + ": no door-row pupil still learning to write or a job");
    if (writingPupil && writingPupil.school.need !== 10) return fail(size + ": pupil school.need is " + writingPupil.school.need + ", want 10");
    await evalv(`select(${pupil.id})`);
    await sleep(800);
    await assertText("#sel", "#person", "At school · ", size + " pupil panel");
    if (writingPupil) await assertText("#sel", "#person", "of 10 days, learns to write", size + " pupil panel");
    else await assertText("#sel", "#person", "At school · learns ", size + " pupil panel");
    console.log(size + ": pupil " + pupil.name + " at the door, visible, panel checked");
    await shot("pupil");
    await noOverflow("on the pupil panel");
    // The teacher panel, naming every pupil in `teaches`.
    await evalv(`select(${teacher.id})`);
    await sleep(800);
    await assertText("#sel", "#person", " · teacher", size + " teacher panel");
    await assertText("#sel", "#person", "Teaches · ", size + " teacher panel");
    const teachesLine = await evalv(`(() => { const el = [...document.getElementById("sel").querySelectorAll('*')].find(e => e.textContent.startsWith("Teaches · ") && ![...e.children].some(c => c.textContent.startsWith("Teaches · "))); return el ? el.textContent : null; })()`);
    const gotNames = teachesLine ? teachesLine.slice("Teaches · ".length).split(", ").map(x => x.trim()) : [];
    if (!teacher.teaches?.length || JSON.stringify(gotNames.sort()) !== JSON.stringify([...teacher.teaches].sort()))
      return fail(size + ": Teaches line names " + JSON.stringify(gotNames) + ", state teaches " + JSON.stringify(teacher.teaches));
    console.log(size + ": teacher " + teacher.name + " with pupils " + gotNames.join(", "));
    await shot("teacher");
    await noOverflow("on the teacher panel");
    // The villagers tab, by a real click.
    await clickId("listTab");
    await sleep(800);
    const jobRow = (s.village?.jobs || []).find(j => j.job === "teacher");
    if (!jobRow || jobRow.at !== 1 || jobRow.of !== 1) return fail(size + ": state jobs do not say teachers 1 of 1: " + JSON.stringify(jobRow));
    await assertText("#villager-list", "#villager-list", "teachers 1 of 1", size + " villagers tab");
    console.log(size + ": villagers tab says teachers 1 of 1");
    await shot("villagers");
    await noOverflow("on the villagers tab");
    // Discoveries, opened with a real click, lists School with its day.
    const disc = await (await fetch(url + "/api/discoveries")).json();
    const schoolDisc = (disc.discoveries || []).find(d => d.key === "school");
    if (!schoolDisc || !schoolDisc.found) return fail(size + ": /api/discoveries has no found school");
    await clickId("discoveriesBtn");
    let discText = "";
    for (let t = 0; t < 10 && !/School/.test(discText); t++) { await sleep(400); discText = await evalv(`document.getElementById("discoveriesList")?.textContent || ""`); }
    if (!/School/.test(discText)) return fail(size + ": Discoveries does not list School: " + discText.slice(0, 200));
    if (!/Day \d+/.test(discText)) return fail(size + ": Discoveries lists School without its day: " + discText.slice(0, 200));
    const liOk = await evalv(`(() => [...document.getElementById("discoveriesList").querySelectorAll("li")].some(li => /School/.test(li.textContent) && /Day \\d+/.test(li.textContent) && li.textContent.includes(${JSON.stringify(schoolDisc.when)})))()`);
    if (!liOk) return fail(size + ": no Discoveries entry lists School with " + schoolDisc.when + ": " + discText.slice(0, 200));
    await assertText("#discoveriesList", "#discoveries", "School", size + " Discoveries School");
    await assertText("#discoveriesList", "#discoveries", "Day \\d+", size + " Discoveries School day");
    console.log(size + ": Discoveries lists School — " + schoolDisc.when);
    await shot("discoveries");
    await noOverflow("on Discoveries");
    await clickId("discoveriesClose");
    await sleep(400);
    if (errors.length) return fail(size + ": page errors before noon: " + errors.join(" ; "));
    // Past noon (tick target: 13:00, tod 78): the teacher and pupils are
    // back at work. The feed is not saved, and no decision falls
    // between the morning choice and the evening one, so the feed
    // lines only appear once the evening choice is made (tod 125).
    const startTick = s.tick, target = startTick - (startTick % 144) + 78;
    await post("/api/speed", { speed: 16 });
    await post("/api/play");
    let after = null;
    for (let t = 0; t < 100 && (!after || after.tick < target); t++) {
      await sleep(300);
      after = await state();
    }
    if (!after || after.tick < target) return fail(size + ": never reached after noon (tick " + (after && after.tick) + ", want >= " + target + ")");
    await post("/api/pause");
    await sleep(900);
    const morningIds = new Set([...pupils.map(v => v.id), teacher.id]);
    const still = (after.villagers || []).filter(v => morningIds.has(v.id) && (v.action === "school" || v.action === "teach"));
    if (still.length) return fail(size + ": after noon, " + still.map(v => v.name + " " + v.action).join(", ") + " still at school");
    const eveningTarget = startTick - (startTick % 144) + 125;
    await post("/api/play");
    for (let t = 0; t < 200 && (!after || after.tick < eveningTarget); t++) {
      await sleep(300);
      after = await state();
    }
    if (!after || after.tick < eveningTarget) return fail(size + ": never reached the evening choice (tick " + (after && after.tick) + ", want >= " + eveningTarget + ")");
    await post("/api/pause");
    await sleep(900);
    const feedText = await evalv(`document.getElementById("feed").textContent || ""`);
    if (!feedText.trim()) return fail(size + ": the feed renders no lines after the evening choice");
    await shot("afternoon");
    await noOverflow("after noon");
    if (errors.length) return fail(size + ": page errors: " + errors.join(" ; "));
    console.log(size + ": OK");
    cleanup();
  } catch (e) { fail(size + " " + world + ": " + (e && e.message || e)); }
}, 500);
EOF
for world in A B; do
	if [ "$world" = A ]; then SAVE=$SAVE_A; ANCHOR=$TICKS; else SAVE=$SAVE_B; ANCHOR=$B_TICKS; fi
	for spec in "desktop 9351 1280 800 0" "phone 9352 390 844 1"; do
		set -- $spec
		# Each viewport gets a fresh paused morning: the drive plays past
		# noon, so a second viewport on the same server would see 13:00.
		start_serve "$SAVE" "$world" "$ANCHOR"
		"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" "$world" || { stop_serve; die "school-page $world $1 drive failed"; }
		stop_serve
	done
done
ok "world A: distinct school texture, drawn door-row pupil, real school click with pupil count and no cover, pupil of-10-days panel, teacher Teaches with every name, villagers teachers 1 of 1, Discoveries School with day; world B: home-taught of-30-days panel; per-text box inside window and panel, no sideways scroll, no page errors at 1280x800 and 390x844"
