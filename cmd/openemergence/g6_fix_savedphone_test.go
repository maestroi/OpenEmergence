package main

// [fix] phone save note (2026-12-24 ux play): at 390x844 the save
// confirmation wrapped into a ~64px-wide column starting above the viewport
// (y=-52) and garbled the header row over the Admin/••• buttons. The fix must
// keep #saved inside the header/controls row, on screen, and not overlapping
// the control buttons. This test drives the real page in chrome-headless-shell
// over CDP at a 390x844 phone viewport, clicks Save, and measures the rects.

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

// savedPhoneDriver spawns chrome at a 390x844 phone viewport, clicks #save and
// prints the measured rects as JSON (saved/header + every control button).
const savedPhoneDriver = `
const{spawn}=require("child_process");
const ch=spawn(process.argv[2],["--no-sandbox","--remote-debugging-port="+process.argv[3],"--user-data-dir="+process.argv[4],"about:blank"],{stdio:"ignore"});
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
  await send("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:2,mobile:true});
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,4000));
  await send("Runtime.evaluate",{expression:'document.getElementById("save").click()'});
  await new Promise(x=>setTimeout(x,1500));
  const expr='(()=>{const R=e=>{const r=e.getBoundingClientRect();return{x:r.x,y:r.y,w:r.width,h:r.height}};'+
   'const s=document.getElementById("saved");'+
   'return JSON.stringify({cw:document.documentElement.clientWidth,txt:(s.innerText||"").trim(),'+
   'saved:R(s),header:R(document.querySelector("header")),'+
   'admin:R(document.getElementById("adminToggle")),more:R(document.querySelector("#more summary")),'+
   'inspect:R(document.getElementById("inspect")),pause:R(document.getElementById("pause")),'+
   'speed:R(document.getElementById("speed")),camera:R(document.getElementById("camera"))});})()';
  const v=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  console.log(v.result.value);
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);`

type rect struct {
	X, Y, W, H float64
}

func (r rect) right() float64  { return r.X + r.W }
func (r rect) bottom() float64 { return r.Y + r.H }

func overlaps(a, b rect) bool {
	return a.X < b.right() && b.X < a.right() && a.Y < b.bottom() && b.Y < a.bottom()
}

func TestG6FixSavedNoteStaysInPhoneHeader(t *testing.T) {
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
	// otherwise race chrome's profile flush (documented flake, testing.go
	// "unlinkat ... chrome-profile/Default: directory not empty").
	profile, err := os.MkdirTemp("", "oe-savednote-chrome-")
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
	if err := os.WriteFile(driver, []byte(savedPhoneDriver), 0o644); err != nil {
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
		t.Fatal("saved-note phone driver timed out")
	}
	if runErr != nil {
		t.Fatalf("driver: %v\n%s", runErr, out)
	}
	var m struct {
		CW      int    `json:"cw"`
		Txt     string `json:"txt"`
		Saved   rect   `json:"saved"`
		Header  rect   `json:"header"`
		Admin   rect   `json:"admin"`
		More    rect   `json:"more"`
		Inspect rect   `json:"inspect"`
		Pause   rect   `json:"pause"`
		Speed   rect   `json:"speed"`
		Camera  rect   `json:"camera"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &m); err != nil {
		t.Fatalf("driver output %q: %v", out, err)
	}
	if m.CW != 390 {
		t.Fatalf("phone emulation quirk: layout viewport is %d, want 390", m.CW)
	}
	if !strings.Contains(m.Txt, "saved") {
		t.Errorf("#saved must show the save confirmation after the click; txt=%q", m.Txt)
	}
	const eps = 0.5
	if m.Saved.W <= 2 {
		t.Errorf("#saved is invisible (width %.1f)", m.Saved.W)
	}
	// On screen at 390x844.
	if m.Saved.Y < -eps || m.Saved.bottom() > 844+eps || m.Saved.X < -eps || m.Saved.right() > 390+eps {
		t.Errorf("#saved leaves the viewport: %+v", m.Saved)
	}
	// Inside the header/controls row.
	if m.Saved.Y < m.Header.Y-eps || m.Saved.bottom() > m.Header.bottom()+eps ||
		m.Saved.X < m.Header.X-eps || m.Saved.right() > m.Header.right()+eps {
		t.Errorf("#saved escapes the header row: saved %+v header %+v", m.Saved, m.Header)
	}
	// Not overlapping the control buttons (the play saw it garble Admin/•••).
	for name, b := range map[string]rect{
		"#adminToggle": m.Admin, "#more summary": m.More, "#inspect": m.Inspect,
		"#pause": m.Pause, "#speed": m.Speed, "#camera": m.Camera,
	} {
		if overlaps(m.Saved, b) {
			t.Errorf("#saved %+v overlaps %s %+v", m.Saved, name, b)
		}
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Errorf("save must write the file: %v", err)
	}
	fmt.Fprintf(os.Stderr, "saved=%+v header=%+v txt=%q\n", m.Saved, m.Header, m.Txt)
}
