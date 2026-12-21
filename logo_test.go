package main

// The imports this test file needs.
import (
	// bytes turns the picture text into something the PNG reader can read.
	"bytes"
	// image/png decodes the picture, so a damaged file fails the test.
	"image/png"
	// net/http provides the method and status names.
	"net/http"
	// strings searches the pages.
	"strings"
	// testing is Go's test framework.
	"testing"
)

// TestAppLogoIsServedAsAValidPNG checks the logo route sends a decodable PNG of the expected size, and only on GET.
func TestAppLogoIsServedAsAValidPNG(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// Fetch the logo.
	status, header, body := get(t, rig.h, http.MethodGet, "/logo.png")
	// It must be a PNG.
	if status != http.StatusOK || header.Get("Content-Type") != "image/png" {
		// Stop the test.
		t.Fatalf("status %d, type %q", status, header.Get("Content-Type"))
	} // end of the status check
	// Decode it: a damaged or wrong file fails here.
	img, err := png.Decode(bytes.NewReader([]byte(body)))
	// A failure means the file is not a PNG.
	if err != nil {
		// Stop the test.
		t.Fatalf("the logo is not a valid PNG: %v", err)
	} // end of the decode check
	// The size the pages expect (a little under four times the displayed size of 322 by 32, so it stays sharp).
	if b := img.Bounds(); b.Dx() != 1210 || b.Dy() != 120 {
		// Report the problem.
		t.Errorf("logo is %dx%d, want 1210x120", b.Dx(), b.Dy())
	} // end of the size check
	// The logo must stay light on the wire.
	if len(body) > 60*1024 {
		// Report the problem.
		t.Errorf("logo is %d bytes, want at most 60 KB", len(body))
	} // end of the weight check
	// Only GET is allowed.
	if status, _, _ := get(t, rig.h, http.MethodPost, "/logo.png"); status != http.StatusMethodNotAllowed {
		// Report the problem.
		t.Errorf("POST /logo.png = %d, want 405", status)
	} // end of the method check
} // end of TestAppLogoIsServedAsAValidPNG

// TestAppLogoIsTheMainHeading checks the main page heading is the logo, with the program name as its text alternative.
func TestAppLogoIsTheMainHeading(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// The main page.
	_, _, main := get(t, rig.h, http.MethodGet, "/")
	// The heading is the logo on its plate, and screen readers still hear the name.
	want := `<h1 class="logoh1"><span class="logoplate"><img class="applogo" src="/logo.png" width="322" height="32" alt="LLMsControlDock"></span></h1>`
	// Look for it.
	if !strings.Contains(main, want) {
		// Report the problem.
		t.Errorf("the main heading is not the logo; want %s", want)
	} // end of the heading check
	// The old text heading must be gone, so there is only one main heading.
	if strings.Contains(main, "<h1>LLMsControlDock</h1>") {
		// Report the problem.
		t.Errorf("the old text heading is still on the main page")
	} // end of the old heading check
	// There must be exactly one main heading.
	if n := strings.Count(main, "<h1"); n != 1 {
		// Report the problem.
		t.Errorf("the main page has %d h1 headings, want 1", n)
	} // end of the count check
	// The small icon stays: it is the browser tab and desktop icon too.
	if !strings.Contains(main, `<img class="appicon" src="/icon.png" width="44" height="44" alt="">`) {
		// Report the problem.
		t.Errorf("the small icon is missing from the main page header")
	} // end of the icon check
} // end of TestAppLogoIsTheMainHeading

// TestAppLogoSitsAboveTheHeadingOnAboutAndHelp checks both pages show the logo as decoration above their own heading.
func TestAppLogoSitsAboveTheHeadingOnAboutAndHelp(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// The pages and the heading each one keeps.
	for path, heading := range map[string]string{"/about": "<h1>About LLMsControlDock</h1>", "/help": "<h1>Help</h1>"} {
		// Fetch the page.
		status, _, body := get(t, rig.h, http.MethodGet, path)
		// The page must exist.
		if status != http.StatusOK {
			// Report the problem and go on with the next page.
			t.Errorf("%s: status %d", path, status)
			// Next page.
			continue
		} // end of the status check
		// The logo block: decoration, so its text alternative is empty.
		logo := `<div class="pagelogo"><span class="logoplate"><img class="applogo" src="/logo.png" width="322" height="32" alt=""></span></div>`
		// Where the logo block and the heading are.
		i, j := strings.Index(body, logo), strings.Index(body, heading)
		// Both must be there, the logo first.
		if i < 0 || j < 0 || i > j {
			// Report the problem.
			t.Errorf("%s: logo block at %d, heading at %d; want the logo before the heading", path, i, j)
		} // end of the order check
	} // end of the loop over the pages
} // end of TestAppLogoSitsAboveTheHeadingOnAboutAndHelp

// TestLogoPlateIsLightInBothThemes checks the plate has a fixed light colour, because the word "Control" in the logo is dark navy.
func TestLogoPlateIsLightInBothThemes(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// Fetch the stylesheet.
	_, _, css := get(t, rig.h, http.MethodGet, "/app.css")
	// Find the rule of the plate.
	start := strings.Index(css, ".logoplate {")
	// The rule must exist.
	if start < 0 {
		// Stop the test.
		t.Fatalf("the .logoplate rule is missing from the stylesheet")
	} // end of the rule check
	// Cut out the rule up to its closing brace.
	rule := css[start : start+strings.Index(css[start:], "}")]
	// The plate colour is a fixed white, not a theme colour that turns dark.
	if !strings.Contains(rule, "background: #ffffff;") {
		// Report the problem.
		t.Errorf("the logo plate is not a fixed white:\n%s", rule)
	} // end of the colour check
	// No theme variable may decide the plate colour.
	if strings.Contains(rule, "var(--") {
		// Report the problem.
		t.Errorf("the logo plate uses a theme colour, so it would turn dark in the dark theme:\n%s", rule)
	} // end of the variable check
} // end of TestLogoPlateIsLightInBothThemes

// TestLogoHasNoPlateInEitherTheme checks the picture is transparent: in the light and in the dark theme the plate has no colour; the base rule keeps the white plate only for a page that names no theme.
func TestLogoHasNoPlateInEitherTheme(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// Fetch the stylesheet.
	_, _, css := get(t, rig.h, http.MethodGet, "/app.css")
	// The rule for both themes.
	start := strings.Index(css, `:root[data-theme="light"] .logoplate, :root[data-theme="dark"] .logoplate {`)
	// The rule must exist.
	if start < 0 {
		// Stop the test.
		t.Fatalf("the plate rule for the two themes is missing")
	} // end of the rule check
	// Cut out the rule up to its closing brace.
	rule := css[start : start+strings.Index(css[start:], "}")]
	// No colour behind the picture.
	if !strings.Contains(rule, "background: transparent;") {
		// Report the problem.
		t.Errorf("the plate is not transparent:\n%s", rule)
	} // end of the colour check
} // end of TestLogoHasNoPlateInEitherTheme
