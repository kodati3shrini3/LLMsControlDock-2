// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// os reads the page templates from the web folder.
	"os"
	// path/filepath lists the page templates.
	"path/filepath"
	// strings searches the texts.
	"strings"
	// testing is Go's test framework.
	"testing"
) // end of imports

// TestPageWidthFollowsTheWindow checks that no fixed width limit of the old size is left on the page or on the About card.
func TestPageWidthFollowsTheWindow(t *testing.T) {
	// The stylesheet as text.
	css := string(appCSS)
	// The rule of the page body.
	body := ruleOf(css, "body")
	// It must not hold the old limit of 80rem any more.
	if strings.Contains(body, "max-width: 80rem") {
		// Report it.
		t.Errorf("the body still has the old fixed width: %q", body)
	} // end of the old-limit check
	// It must have a very high limit, so that only an extreme screen is limited.
	if !strings.Contains(body, "max-width: 200rem") {
		// Report it.
		t.Errorf("the body has no very high width limit: %q", body)
	} // end of the high-limit check
	// The side gutter grows with the window.
	if !strings.Contains(body, "clamp(") {
		// Report it.
		t.Errorf("the side gutter of the body does not follow the window: %q", body)
	} // end of the gutter check
	// The About card must not have its own narrow limit.
	if card := ruleOf(css, ".aboutcard"); strings.Contains(card, "max-width") {
		// Report it.
		t.Errorf("the About card has its own width limit: %q", card)
	} // end of the card check
	// A narrow class must not come back on any page.
	files, err := filepath.Glob("web/*.html")
	// The list must work.
	if err != nil || len(files) == 0 {
		// Stop the test.
		t.Fatalf("cannot list the page templates: %v", err)
	} // end of the list check
	// Check each template.
	for _, f := range files {
		// The template text.
		b, err := os.ReadFile(f)
		// It must be readable.
		if err != nil {
			// Stop the test.
			t.Fatalf("cannot read %s: %v", f, err)
		} // end of the read check
		// No fixed-width class on the body.
		if strings.Contains(string(b), `<body class="narrow">`) {
			// Report it.
			t.Errorf("%s still has a narrow page width", f)
		} // end of the class check
	} // end of the template loop
} // end of TestPageWidthFollowsTheWindow
