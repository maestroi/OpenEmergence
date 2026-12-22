package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestNameBoxesTrackCamera pins the PLAN __nameBoxes contract against the
// merged spectator camera (PR #5 graphics-basic): the boxes are recorded in
// viewport CSS px, and the camera starts centred on the world centre
// (512,512 world px) at phone zoom 1, so the box nearest the viewport centre
// must lie within 80px of it and at least one box must sit fully inside the
// 390×844 viewport. Before the camera offset was applied to the recording,
// every box landed at the raw world coordinate (x ≥ 456 at 390 wide) — none
// inside the viewport, none near its centre. LESSONS: greps cannot see the
// page; this drives the real Chromium.
func TestNameBoxesTrackCamera(t *testing.T) {
	const (
		port   = "8967"
		chrome = "/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome"
	)
	pwdir := ""
	for _, d := range []string{"/tmp/opencode/uitest/node_modules", "/tmp/opencode/node_modules"} {
		if _, err := os.Stat(filepath.Join(d, "playwright-core")); err == nil {
			pwdir = d
			break
		}
	}
	if pwdir == "" {
		if _, err := os.Stat(filepath.Join("/tmp/opencode/uitest/node_modules", "playwright-core")); err != nil {
			ins := exec.Command("npm", "install", "--prefix", "/tmp/opencode/uitest",
				"--offline", "--no-audit", "--no-fund", "playwright-core")
			_ = ins.Run()
			if _, err := os.Stat(filepath.Join("/tmp/opencode/uitest/node_modules", "playwright-core")); err == nil {
				pwdir = "/tmp/opencode/uitest/node_modules"
			}
		}
	}
	if pwdir == "" {
		t.Skip("playwright-core not found and offline npm install failed (dev-box machinery)")
	}
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("chrome missing at " + chrome)
	}

	root := filepath.Join("..", "..")
	bin := filepath.Join(os.TempDir(), "oe-namebox-cam-test")
	build := exec.Command("go", "build", "-o", bin, "./cmd/openemergence")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	serve := exec.Command(bin, "serve", "--seed", "1", "--port", port)
	serveLog, err := os.Create(filepath.Join(os.TempDir(), "oe-namebox-cam-serve.log"))
	if err != nil {
		t.Fatal(err)
	}
	serve.Stdout, serve.Stderr = serveLog, serveLog
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = serve.Process.Kill()
		_ = serve.Wait()
		_ = serveLog.Close()
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		c, err := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second)
		if err == nil {
			_ = c.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("serve never came up on %s", port)
		}
		time.Sleep(200 * time.Millisecond)
	}
	// Freeze the world near tick 0 so the spawn positions the camera starts
	// centred on are the ones the page draws.
	pause := exec.Command("curl", "-sf", "-X", "POST", "http://127.0.0.1:"+port+"/api/pause")
	if out, err := pause.CombinedOutput(); err != nil {
		t.Fatalf("pause: %v\n%s", err, out)
	}

	js := `
const {chromium} = require(process.env.OE_PWDIR);
(async () => {
  const b = await chromium.launch({executablePath: process.env.OE_CHROME, args: ['--no-sandbox']});
  const p = await b.newPage({viewport: {width: 390, height: 844}});
  await p.goto(process.env.OE_URL + '/');
  await p.waitForFunction(() => window.__nameBoxes && window.__nameBoxes.length >= 10, {timeout: 20000});
  const res = await p.evaluate(() => {
    const bs = window.__nameBoxes;
    if (bs.length < 10) return 'only ' + bs.length + ' name boxes';
    const cx = innerWidth / 2, cy = innerHeight / 2;
    let bd = 1e9, best = null;
    for (const b of bs) {
      const d = Math.hypot(b.x + b.w / 2 - cx, b.y + b.h / 2 - cy);
      if (d < bd) { bd = d; best = b; }
    }
    if (bd > 80)
      return 'no name box within 80px of the viewport centre (the camera maps the world centre there): nearest ' + JSON.stringify(best) + ' d=' + Math.round(bd);
    let inside = 0;
    for (const b of bs)
      if (b.x >= 0 && b.y >= 0 && b.x + b.w <= innerWidth && b.y + b.h <= innerHeight) inside++;
    if (!inside) return 'no name box fully inside the 390x844 viewport';
    return 'ok';
  });
  await b.close();
  console.log(res);
  process.exit(res === 'ok' ? 0 : 1);
})().catch(e => { console.error(String(e)); process.exit(1); });
`
	jsPath := filepath.Join(os.TempDir(), "oe-namebox-cam.js")
	if err := os.WriteFile(jsPath, []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	node := exec.CommandContext(ctx, "node", jsPath)
	node.Env = append(os.Environ(),
		"OE_PWDIR="+filepath.Join(pwdir, "playwright-core"),
		"OE_CHROME="+chrome,
		"OE_URL=http://127.0.0.1:"+port)
	out, err := node.CombinedOutput()
	if err != nil {
		t.Fatalf("name box camera check: %v\n%s", err, strings.TrimSpace(string(out)))
	}
}
