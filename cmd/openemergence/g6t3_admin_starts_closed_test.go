package main

// (T3 item 6 follow-up, 2026-12-24 — TICKETS T3's reporter note, which
// outranks the merge item's G5M2b guard fix 65e1f37): the page starts with
// the admin panel CLOSED on the desktop and on the phone, as on main —
// 65e1f37's desktop opens-on-load reverts. Every control still works once a
// person opens the panel: this test drives the real page over CDP and
// asserts (1) #admin-add-food is not visible and the panel is closed on a
// 1280x900 desktop load with no clicks, (2) clicking the Admin button opens
// it (playwright's visibility rule: non-empty bounding box, not
// display/visibility hidden), (3) the phone layout (390x844) keeps it
// closed on load. checks/G5M2b.sh clicks the Admin button first, as a
// person does.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// adminClosedDriver spawns chrome at a 1280x900 desktop window, measures
// #admin-add-food closed, clicks the Admin button and measures again, then
// emulates a 390x844 phone and reloads; prints JSON.
const adminClosedDriver = `
const{spawn}=require("child_process");
const ch=spawn(process.argv[2],["--no-sandbox","--remote-debugging-port="+process.argv[3],"--user-data-dir="+process.argv[4],"--window-size=1280,900","about:blank"],{stdio:"ignore"});
// Wait for chrome's exit event before leaving: killing it and exiting at once
// races TempDir cleanup against its profile flush (the documented flake).
const cleanup=()=>{try{ch.kill()}catch{};ch.once("exit",()=>process.exit(0));setTimeout(()=>process.exit(0),3000)};
setTimeout(async()=>{
 try{
  const r=await(await fetch("http://127.0.0.1:"+process.argv[3]+"/json")).json();
  const ws=new WebSocket(r.find(t=>t.type==="page").webSocketDebuggerUrl);
  await new Promise((ok,no)=>{ws.onopen=ok;ws.onerror=no});
  let i=0;const p=new Map();
  const send=(m,q)=>new Promise((ok,no)=>{const k=++i;p.set(k,[ok,no]);ws.send(JSON.stringify({id:k,method:m,params:q||{}}))});
  ws.onmessage=e=>{const m=JSON.parse(e.data);if(p.has(m.id)){const[a,b]=p.get(m.id);p.delete(m.id);m.error?b(m.error):a(m.result)}};
  await send("Page.enable");
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,3000));
  // Playwright's visibility rule (what G5M2b's waitForSelector waits on):
  // a non-empty bounding box, no visibility/display hiding; click scrolls.
  const expr='(()=>{const b=document.getElementById("admin-add-food");if(!b)return JSON.stringify({vis:"missing"});'+
   'const r=b.getBoundingClientRect();'+
   'return JSON.stringify({w:Math.round(r.width),h:Math.round(r.height),'+
   'vis:(getComputedStyle(b).visibility!=="hidden"&&getComputedStyle(b).display!=="none")?"true":"false",'+
   'open:document.body.classList.contains("admin-open")?"true":"false"})})()';
  const before=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  // A person opens the panel: click the Admin toggle button, re-measure.
  await send("Runtime.evaluate",{expression:'document.getElementById("adminToggle").click()'});
  await new Promise(x=>setTimeout(x,500));
  const after=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  await send("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,3000));
  const pv=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  console.log(JSON.stringify({before:JSON.parse(before.result.value),after:JSON.parse(after.result.value),phone:JSON.parse(pv.result.value)}));
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);`

func TestG6T3AdminPanelStartsClosedAndOpensOnAdminClick(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless page drive needs it")
	}
	shell := os.Getenv("HOME") + "/.local/bin/chrome-headless-shell"
	if _, err := os.Stat(shell); err != nil {
		t.Skip("chrome-headless-shell not available")
	}
	dir := t.TempDir()
	savePath := filepath.Join(dir, "world-save.json")
	// The chrome profile lives outside t.TempDir(): testing's RemoveAll would
	// otherwise race chrome's profile flush (documented flake).
	profile, err := os.MkdirTemp("", "oe-admclosed-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	w := sim.NewWorld(1)
	var mu sync.Mutex
	srv := httptest.NewServer(newHandlerLocked(w, &mu, &paceCtrl{speed: 1}, savePath, nil))
	defer srv.Close()

	cdpPort := freePort(t)
	driver := filepath.Join(dir, "driver.js")
	if err := os.WriteFile(driver, []byte(adminClosedDriver), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var out []byte
	var runErr error
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		out, runErr = exec.CommandContext(ctx, node, driver, shell,
			strconv.Itoa(cdpPort), profile, srv.URL).CombinedOutput()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(100 * time.Second):
		t.Fatal("admin-closed driver timed out")
	}
	if runErr != nil {
		t.Fatalf("driver: %v\n%s", runErr, out)
	}
	var m struct {
		Before struct {
			W, H      int
			Vis, Open string
		}
		After struct {
			W, H      int
			Vis, Open string
		}
		Phone struct {
			W, H      int
			Vis, Open string
		}
	}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("driver output %q: %v", out, err)
	}
	fmt.Fprintf(os.Stderr, "admin-closed: %s\n", strings.TrimSpace(string(out)))
	// The page starts with the panel CLOSED on the desktop (TICKETS T3 item
	// 6 follow-up, as on main): 65e1f37's opens-on-load is reverted.
	if m.Before.Open != "false" {
		t.Errorf("the admin panel is open on a desktop load — TICKETS T3 item 6 wants it closed (open %q)", m.Before.Open)
	}
	// Playwright's visibility rule: a non-empty bounding box — a closed
	// panel's control measures 0x0 even though its own computed display is
	// not "none" (the parent hides it).
	if m.Before.W > 2 || m.Before.H > 2 {
		t.Errorf("#admin-add-food is visible on a desktop load with no clicks (rect %dx%d) — the panel must start closed", m.Before.W, m.Before.H)
	}
	// Every control works once a person opens the panel: the Admin click
	// opens it (playwright's visibility rule — what G5M2b waits on after
	// its Admin-first click).
	if m.After.Open != "true" || m.After.Vis != "true" || m.After.W < 20 || m.After.H < 20 {
		t.Errorf("the Admin click did not open the panel on desktop (open %q vis %q rect %dx%d)", m.After.Open, m.After.Vis, m.After.W, m.After.H)
	}
	// The phone layout keeps the panel closed on load: the fixed overlay
	// must not cover the map and the control row by default.
	if m.Phone.Open != "false" {
		t.Errorf("the admin panel opens by default on a 390x844 phone load — the fixed overlay covers the map")
	}
	if m.Phone.W > 2 {
		t.Errorf("#admin-add-food is visible on a phone load (rect %dx%d) — the panel must stay closed there", m.Phone.W, m.Phone.H)
	}
}
