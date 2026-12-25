package main

// [fix] Save button confirmation (ux M8-1222-0103): clicking Save must leave
// a VISIBLE confirmation — #saved's rendered innerText must be non-empty.
// The old #saved sat inside the closed <details id="more"> menu, so its
// textContent was set but innerText stayed "" and nothing showed on screen.
// This test drives the real page in chrome-headless-shell over CDP (the
// same surface the item's check uses) and asserts the confirmation renders.

import (
	"context"
	"net"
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

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// driver prints the rendered innerText of #saved after clicking #save.
const saveConfirmDriver = `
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
  await send("Page.navigate",{url:process.argv[5]});
  await new Promise(x=>setTimeout(x,4000));
  await send("Runtime.evaluate",{expression:'document.getElementById("save").click()'});
  await new Promise(x=>setTimeout(x,1500));
  const v=await send("Runtime.evaluate",{expression:'((document.getElementById("saved")||{}).innerText||"").trim()',returnByValue:true});
  console.log(JSON.stringify(v.result.value));
  cleanup();
 }catch(e){console.error(e);cleanup()}
},1500);`

func TestSaveConfirmationVisible(t *testing.T) {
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
	profile, err := os.MkdirTemp("", "oe-saveconfirm-chrome-")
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
	if err := os.WriteFile(driver, []byte(saveConfirmDriver), 0o644); err != nil {
		t.Fatal(err)
	}
	// The driver spawns and kills chrome itself; give it a generous bound.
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
		t.Fatal("save confirmation driver timed out")
	}
	if runErr != nil {
		t.Fatalf("driver: %v\n%s", runErr, out)
	}
	got := strings.TrimSpace(string(out))
	if got == `""` || got == "" {
		t.Errorf("#saved innerText must show the save confirmation; driver said %s (raw %q)", got, out)
	}
	if !strings.Contains(got, "saved:") {
		t.Errorf("#saved innerText must read 'saved: <path>'; got %s", got)
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Errorf("save must write the file: %v", err)
	}
}
