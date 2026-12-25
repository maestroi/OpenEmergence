package main

// [fix] phone controls (2026-12-24 ux re-check): at 390x844 Rain and Save
// rendered underneath the zoom cluster and the map canvas (they live in the
// closed #more menu; the open menu covered the zoom buttons), so a tap on
// them did nothing. The fix must lay the phone control row out so Pause,
// speed, Rain, Save and the zoom buttons each hit-test to themselves — this
// test drives the real page in chrome-headless-shell over CDP at 390x844 and
// checks elementFromPoint at each control's centre.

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

// controlsPhoneDriver spawns chrome at a 390x844 phone viewport, measures the
// rects and elementFromPoint hit-tests of pause/rain/save/zoom and prints JSON.
const controlsPhoneDriver = `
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
  await send("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,3000));
  const expr='(()=>{const ids=["pause","rain","save","zoomOut","fit","zoomIn"];'+
   'const out={};'+
   'for(const id of ids){const b=document.getElementById(id);if(!b){out[id]="missing";continue}'+
   'const r=b.getBoundingClientRect();'+
   'const e=document.elementFromPoint(r.x+r.width/2,r.y+r.height/2);'+
   'out[id]=(e===b||b.contains(e))?"true":"false";'+
   'out[id+"_rect"]=Math.round(r.x)+","+Math.round(r.y)+","+Math.round(r.width)+","+Math.round(r.height)}'+
   'const hit=b=>{const r=b.getBoundingClientRect();const e=document.elementFromPoint(r.x+r.width/2,r.y+r.height/2);return e===b||b.contains(e)};'+
   'out.labels=[...document.querySelectorAll("button")].filter(b=>["Pause","Rain","Save"].includes(b.textContent.trim())).map(b=>b.textContent.trim()+"="+hit(b)).join(",");'+
   'return JSON.stringify(out)})()';
  const v=await send("Runtime.evaluate",{expression:expr,returnByValue:true});
  console.log(v.result.value);
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);`

func TestG6FixPhoneControlsHitTestThemselves(t *testing.T) {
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
	profile, err := os.MkdirTemp("", "oe-ctlhit-chrome-")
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
	if err := os.WriteFile(driver, []byte(controlsPhoneDriver), 0o644); err != nil {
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
		t.Fatal("phone-controls driver timed out")
	}
	if runErr != nil {
		t.Fatalf("driver: %v\n%s", runErr, out)
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &m); err != nil {
		t.Fatalf("driver output %q: %v", out, err)
	}
	fmt.Fprintf(os.Stderr, "hit-test: %v\n", m)
	// The item check's own filter: every button labelled Pause/Rain/Save must
	// hit-test to itself (a hidden duplicate label would fail it).
	if m["labels"] != "Pause=true,Rain=true,Save=true" {
		t.Errorf("labelled Pause/Rain/Save buttons do not all hit-test to themselves: %q", m["labels"])
	}
	for _, id := range []string{"pause", "rain", "save", "zoomOut", "fit", "zoomIn"} {
		if m[id] != "true" {
			t.Errorf("#%s does not hit-test to itself at 390x844 (elementFromPoint at its centre hit something else; rect %q)", id, m[id+"_rect"])
		}
		// A zero rect means the control is not rendered at all (the closed
		// <details> menu's buttons had none).
		var x, y, w, h float64
		if _, err := fmt.Sscanf(m[id+"_rect"], "%f,%f,%f,%f", &x, &y, &w, &h); err != nil {
			t.Fatalf("#%s rect %q unparsable", id, m[id+"_rect"])
		}
		if w < 20 || h < 20 || x < 0 || y < 0 || x+w > 390.5 || y+h > 844.5 {
			t.Errorf("#%s rect %s is off-screen or collapsed at 390x844", id, m[id+"_rect"])
		}
	}
}
