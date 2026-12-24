package main

// (T3 item 1 guard, 2026-12-24): the merge brought main's top bar, where the
// admin panel hides behind the Admin toggle (`body:not(.admin-open) #admin
// { display:none }`). goal-5's ground-truth browser probe checks/G5M2b.sh
// waits for `#admin-world-controls #admin-add-food` to be visible on a
// 1200x800 desktop page with no clicks — it passed while #admin was a
// permanent desktop sidebar and the merge closed it. Desktop must therefore
// load with the panel open (the toggle still closes it); the phone layout
// keeps it closed so the fixed overlay never covers the map by default.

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

// adminOpenDriver spawns chrome at a 1280x900 desktop window, measures
// #admin-add-food, then emulates a 390x844 phone and reloads; prints JSON.
const adminOpenDriver = `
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
  const d=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  await send("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,3000));
  const pv=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  console.log(JSON.stringify({desktop:JSON.parse(d.result.value),phone:JSON.parse(pv.result.value)}));
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);`

func TestG6T3DesktopAdminWorldControlsOpenOnLoad(t *testing.T) {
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
	profile, err := os.MkdirTemp("", "oe-admopen-chrome-")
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
	if err := os.WriteFile(driver, []byte(adminOpenDriver), 0o644); err != nil {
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
		t.Fatal("admin-open driver timed out")
	}
	if runErr != nil {
		t.Fatalf("driver: %v\n%s", runErr, out)
	}
	var m struct {
		Desktop struct {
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
	fmt.Fprintf(os.Stderr, "admin-open: %s\n", strings.TrimSpace(string(out)))
	// G5M2b's wait: #admin-add-food visible by playwright's rule (non-empty
	// bounding box, not display/visibility hidden) on a desktop page load
	// with no clicks — the panel may be scrolled, click scrolls into view.
	if m.Desktop.W < 20 || m.Desktop.H < 20 || m.Desktop.Vis != "true" {
		t.Errorf("#admin-add-food is not visible on a 1280x900 desktop load (rect %dx%d vis %q) — G5M2b's waitForSelector times out", m.Desktop.W, m.Desktop.H, m.Desktop.Vis)
	}
	if m.Desktop.Open != "true" {
		t.Error("the admin panel is not open on a desktop load — G5M2b never clicks the Admin toggle")
	}
	// The phone layout keeps the panel closed: the fixed overlay must not
	// cover the map and the control row by default (the phone fixes hold).
	if m.Phone.Open != "false" {
		t.Error("the admin panel opens by default on a 390x844 phone load — the fixed overlay covers the map")
	}
	if m.Phone.W > 2 {
		t.Errorf("#admin-add-food is visible on a phone load (rect %dx%d) — the panel must stay closed there", m.Phone.W, m.Phone.H)
	}
}
