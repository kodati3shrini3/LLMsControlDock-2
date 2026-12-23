// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// bytes reads the picture from memory.
	"bytes"
	// image/png checks that the picture is a real PNG.
	"image/png"
	// net/http provides the method and status names.
	"net/http"
	// os reads the stylesheet.
	"os"
	// strings looks for texts in the page.
	"strings"
	// testing is Go's test tool.
	"testing"
) // end of imports

// TestTombaCatIsOnTheMainPageOnly checks that the picture is served, is a valid PNG, sits left of the icon on the main page and nowhere else.
func TestTombaCatIsOnTheMainPageOnly(t *testing.T) {
	// A monitor with a fake Ollama, the same helper as the logo tests.
	rig := newThemeRig(t)
	// Ask for the picture.
	status, header, body := get(t, rig.h, http.MethodGet, "/tombacat.png")
	// It must be served as a PNG.
	if status != http.StatusOK || header.Get("Content-Type") != "image/png" {
		// Report it.
		t.Fatalf("GET /tombacat.png = %d %q", status, header.Get("Content-Type"))
	} // end of the status check
	// It must really be one.
	if _, err := png.Decode(bytes.NewReader([]byte(body))); err != nil {
		// Report it.
		t.Fatalf("not a PNG: %v", err)
	} // end of the decode check
	// The main page.
	_, _, main := get(t, rig.h, http.MethodGet, "/")
	// Where the picture and the icon are.
	cat, icon := strings.Index(main, `class="catpad"`), strings.Index(main, `<img class="appicon" src="/icon.png" width="44"`)
	// The picture must come first.
	if cat < 0 || icon < 0 || cat > icon {
		// Report it.
		t.Errorf("the picture is not left of the icon (%d, %d)", cat, icon)
	} // end of the order check
	// Other pages must not show it.
	for _, path := range []string{"/about", "/help", "/settings"} {
		// Read the page.
		_, _, page := get(t, rig.h, http.MethodGet, path)
		// Look for it.
		if strings.Contains(page, "tombacat.png") {
			// Report it.
			t.Errorf("%s shows the picture", path)
		} // end of the check
	} // end of the loop
} // end of TestTombaCatIsOnTheMainPageOnly

// TestTombaCatLinesUpWithTheBar checks that the left margin of the picture's white pad cancels its white edge, so the lettering starts where the bars of the boxes below start.
func TestTombaCatLinesUpWithTheBar(t *testing.T) {
	// Read the stylesheet.
	css, err := os.ReadFile("web/app.css")
	// It must be readable.
	if err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the read check
	// The pad rule.
	_, rule, found := strings.Cut(string(css), ".hdrbrand .catpad {")
	// Keep only that rule.
	rule, _, _ = strings.Cut(rule, "} /* end of rule */")
	// The white edge and the margin that cancels it at the left.
	if !found || !strings.Contains(rule, "padding: 4px;") || !strings.Contains(rule, "margin: -12px -2px -12px -4px;") {
		// Report the rule.
		t.Errorf("the picture does not line up with the bar below: %s", rule)
	} // end of the check
} // end of TestTombaCatLinesUpWithTheBar

// TestTombaCatOpensLargeAndClosesAgain checks the enlarged view: absent at first, shown after the click with no automatic reload, and closed by a link back to the main page.
func TestTombaCatOpensLargeAndClosesAgain(t *testing.T) {
	// A monitor with a fake Ollama.
	rig := newThemeRig(t)
	// The full-size picture.
	status, header, body := get(t, rig.h, http.MethodGet, "/tombacat-large.png")
	// It must be served as a PNG.
	if status != http.StatusOK || header.Get("Content-Type") != "image/png" {
		// Report it.
		t.Fatalf("GET /tombacat-large.png = %d %q", status, header.Get("Content-Type"))
	} // end of the status check
	// It must really be one, with the size the page announces.
	cfg, err := png.DecodeConfig(bytes.NewReader([]byte(body)))
	// Compare the size.
	if err != nil || cfg.Width != 949 || cfg.Height != 918 {
		// Report it.
		t.Fatalf("large picture %dx%d, %v", cfg.Width, cfg.Height, err)
	} // end of the size check
	// The main page before the click.
	_, _, closed := get(t, rig.h, http.MethodGet, "/")
	// The small picture is a link, there is no large view, and the page updates itself.
	if !strings.Contains(closed, `<a class="catpad" href="/?cat=open"`) || strings.Contains(closed, "tombacat-large.png") || !strings.Contains(closed, `http-equiv="refresh"`) {
		// Report it.
		t.Errorf("wrong page before the click")
	} // end of the closed check
	// The page after the click.
	_, _, open := get(t, rig.h, http.MethodGet, "/?cat=open")
	// The large view is a link back, and the page must not reload under it.
	if !strings.Contains(open, `<a class="catview" href="/"`) || !strings.Contains(open, "tombacat-large.png") || strings.Contains(open, `http-equiv="refresh"`) {
		// Report it.
		t.Errorf("wrong enlarged view")
	} // end of the open check
} // end of TestTombaCatOpensLargeAndClosesAgain
