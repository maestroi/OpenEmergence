package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Two walkers whose names overlap stand at fractions of a square. The later name
// moves up once and is done: rounding must not keep it moving for ever, which
// froze the page.
func TestNamesComeToRest(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found")
	}
	src, err := os.ReadFile("../../web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(src), "function layoutNames() {")
	body, _, ok2 := strings.Cut(body, "\n}\n")
	if !ok || !ok2 {
		t.Fatal("no layoutNames in web/app.js")
	}
	js := `const window = {}, mapScale = 1, villagersL = {}, views = new Map(), state = {villagers: [{id: 0}, {id: 1}]};
const app = {canvas: {getBoundingClientRect: () => ({left: 0, top: 0})}, stage: {x: 0, y: 0}};
function layoutNames() {` + body + `
}
for (let y = -600; y < 600; y += .0137) { // rounding differs where a name passes 128, 256, ...
  for (const id of [0, 1]) views.set(id, {name: {width: 40, height: 16, y: -20}, c: {x: 100, y: y+id*.3}});
  layoutNames();
  const [a, b] = window.__nameBoxes;
  if (a.y < b.y + b.h - 1e-3) throw new Error('names overlap: ' + JSON.stringify([a, b]));
}`
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, node, "-e", js).CombinedOutput(); err != nil {
		t.Errorf("%v (killed: a name never came to rest)\n%s", err, out)
	}
}
