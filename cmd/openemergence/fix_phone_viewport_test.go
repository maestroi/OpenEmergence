package main

import "testing"

// TestFixPhoneMapFitsPageWidth: the fix item "phone layout keeps the map
// inside the viewport on a real phone". Measured 2026-12-19 in headless
// chromium with Emulation.setDeviceMetricsOverride {390x844, dsf 2, mobile}
// active at page load: window.innerWidth reported 600 while the page's own
// layout viewport (documentElement.clientWidth, visualViewport.width) was
// 390 — the page sized its canvas from innerWidth, #mapwrap (align-items:
// flex-start, fit-content) grew to 600 and the page gained horizontal scroll
// (scrollWidth 600 > 390). GOAL Success 2: the map fills the page width, the
// whole 64x64 map visible, no sideways scrolling. The canvas must follow the
// page width (390), not innerWidth (600). Red on the pre-fix tree: canvas
// 600x600, stage scale 600/1024.
func TestFixPhoneMapFitsPageWidth(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--width", "600", "--page-width", "390", "--height", "844", "--click", "fit")
	if sum.Canvas == nil {
		t.Fatal("oe-mapshot reported no canvas size")
	}
	if sum.Canvas.W != 390 || sum.Canvas.H != 740 {
		t.Errorf("phone canvas must fit the page width (390 CSS px), not innerWidth (600), got %dx%d", sum.Canvas.W, sum.Canvas.H)
	}
	if want := 390.0 / 1024.0; sum.StageScale != want {
		t.Errorf("stage scale must be %v (1024-world-px map fills the 390 canvas), got %v", want, sum.StageScale)
	}
}
