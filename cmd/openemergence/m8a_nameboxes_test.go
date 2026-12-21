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

// TestM8aNameBoxes pins M8a (GOAL "Villager names never draw on top of each
// other"): web/app.js lays the villager names out so no two name boxes overlap
// — a name that would overlap an already-placed one moves up until it is
// clear — records the laid-out boxes on window.__nameBoxes ({x,y,w,h} CSS px,
// viewport coords, PLAN contract) and keeps every name inside the 390×844
// phone viewport, including around the field at the start of seed 1. Red
// before the layout exists: the page never sets window.__nameBoxes.
func TestM8aNameBoxes(t *testing.T) {
	const (
		port   = "8966"
		chrome = "/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome"
	)
	// Resolve playwright-core like checks/G3M6.sh: /tmp or an offline npm
	// restore; skip where the machinery is absent (never on this dev box).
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
	bin := filepath.Join(os.TempDir(), "oe-m8a-test")
	build := exec.Command("go", "build", "-o", bin, "./cmd/openemergence")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	serve := exec.Command(bin, "serve", "--seed", "1", "--port", port)
	serveLog, err := os.Create(filepath.Join(os.TempDir(), "oe-m8a-serve.log"))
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
	// Wait for the port to accept connections.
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
    for (const x of bs) {
      if (x.x < 0 || x.y < 0 || x.x + x.w > innerWidth || x.y + x.h > 844)
        return 'name box outside the 390x844 viewport: ' + JSON.stringify(x);
    }
    for (let i = 0; i < bs.length; i++) for (let j = i + 1; j < bs.length; j++) {
      const a = bs[i], c = bs[j];
      if (a.x < c.x + c.w && c.x < a.x + a.w && a.y < c.y + c.h && c.y < a.y + a.h)
        return 'name boxes overlap: ' + JSON.stringify(a) + ' vs ' + JSON.stringify(c);
    }
    return 'ok';
  });
  await b.close();
  console.log(res);
  process.exit(res === 'ok' ? 0 : 1);
})().catch(e => { console.error(String(e)); process.exit(1); });
`
	jsPath := filepath.Join(os.TempDir(), "oe-m8a-nameboxes.js")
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
		t.Fatalf("name box check: %v\n%s\nserve log:\n%s", err, strings.TrimSpace(string(out)), tailOf(t, filepath.Join(os.TempDir(), "oe-m8a-serve.log")))
	}
}

func tailOf(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return "(no serve log)"
	}
	s := string(b)
	if len(s) > 600 {
		s = s[len(s)-600:]
	}
	return s
}
