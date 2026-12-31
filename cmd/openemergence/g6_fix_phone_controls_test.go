package main

// [fix] phone controls (2026-12-24 ux re-check): at 390x844 Rain and Save
// rendered underneath the zoom cluster and the map canvas (they live in the
// closed #more menu; the open menu covered the zoom buttons), so a tap on
// them did nothing. Since 2026-12-31 the phone header is one line: Pause,
// speed, Rain, Save and Admin sit in the menu, and two fingers zoom instead of
// buttons. This test drives the real page in chrome-headless-shell over CDP at
// 390x844, checks elementFromPoint at the centre of each control in the open
// menu, and pinches the map.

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
// rects and elementFromPoint hit-tests of the menu's controls, pinches the map
// out and in, and prints JSON.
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
  await send("Emulation.setTouchEmulationEnabled",{enabled:true,maxTouchPoints:2});
  const js=async x=>(await send("Runtime.evaluate",{expression:x,returnByValue:true})).result.value;
  const shut=await js('document.getElementById("pause").checkVisibility()');
  const at=await js('(()=>{const r=document.querySelector("#more summary").getBoundingClientRect();return[r.x+r.width/2,r.y+r.height/2]})()');
  const touch=(type,...pts)=>send("Input.dispatchTouchEvent",{type,touchPoints:pts.map(([x,y],id)=>({x,y,id}))});
  await touch("touchStart",at);await touch("touchEnd");
  await new Promise(x=>setTimeout(x,300));
  const expr='(()=>{const ids=["pause","speed","rain","save","adminToggle","zoomOut","fit","zoomIn"];'+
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
  const out=JSON.parse(v.result.value);out.shut=String(shut);
  await js('document.getElementById("more").open=false');
  const pinch=async(a,z)=>{const two=d=>[[195-d,500],[195+d,500]];
   await touch("touchStart",two(a)[0]);await touch("touchStart",...two(a));
   for(let k=1;k<=6;k++){await touch("touchMove",...two(a+(z-a)*k/6));await new Promise(x=>setTimeout(x,30))}
   await touch("touchEnd",two(z)[0]);await touch("touchEnd");await new Promise(x=>setTimeout(x,300));
   return await js('zoom+","+selected')};
  out.pinched_small=await pinch(120,20);out.spread_wide=await pinch(30,120);
  console.log(JSON.stringify(out));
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
	if m["shut"] != "false" {
		t.Errorf("the menu's buttons show while it is closed")
	}
	for _, id := range []string{"zoomOut", "fit", "zoomIn"} {
		if m[id+"_rect"] != "0,0,0,0" {
			t.Errorf("#%s is still on the phone page at %s", id, m[id+"_rect"])
		}
	}
	// Two fingers: small shows the whole map, wide zooms in; nobody is selected by it.
	if m["pinched_small"] != "0,null" {
		t.Errorf("pinching small gives zoom,selected = %s, want 0,null", m["pinched_small"])
	}
	if m["spread_wide"] != "2,null" {
		t.Errorf("spreading two fingers gives zoom,selected = %s, want 2,null", m["spread_wide"])
	}
	for _, id := range []string{"pause", "speed", "rain", "save", "adminToggle"} {
		if m[id] != "true" {
			t.Errorf("#%s does not hit-test to itself at 390x844 (elementFromPoint at its centre hit something else; rect %q)", id, m[id+"_rect"])
		}
		// A zero rect means the control is not rendered at all.
		var x, y, w, h float64
		if _, err := fmt.Sscanf(m[id+"_rect"], "%f,%f,%f,%f", &x, &y, &w, &h); err != nil {
			t.Fatalf("#%s rect %q unparsable", id, m[id+"_rect"])
		}
		if w < 20 || h < 20 || x < 0 || y < 0 || x+w > 390.5 || y+h > 844.5 {
			t.Errorf("#%s rect %s is off-screen or collapsed at 390x844", id, m[id+"_rect"])
		}
	}
}
