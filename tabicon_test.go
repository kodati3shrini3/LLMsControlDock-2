// This file checks that every page names the program's icon for the browser tab.
package main

import ( // import lists the packages this file uses.
	"os"            // os reads the page files.
	"path/filepath" // filepath lists the page files.
	"strings"       // strings searches the text of a page.
	"testing"       // testing runs the checks.
) // end of the imports

// TestEveryPageHasTheTabIcon makes sure that no page, old or new, is without the icon on the browser tab.
func TestEveryPageHasTheTabIcon(t *testing.T) {
	// All page files of the program.
	files, err := filepath.Glob("web/*.html")
	// The list must be readable and not empty.
	if err != nil || len(files) == 0 {
		// Report it.
		t.Fatalf("no page files found: %v", err)
	} // end of the list check
	// Look at the pages one by one.
	for _, name := range files {
		// Read the page.
		data, err := os.ReadFile(name)
		// Stop when a page cannot be read.
		if err != nil {
			// Report it.
			t.Fatal(err)
		} // end of the read check
		// Only a full page has a head; a part of a page needs no icon.
		if !strings.Contains(string(data), "<head>") {
			// Go on with the next file.
			continue
		} // end of the head check
		// The icon must be named exactly once.
		if n := strings.Count(string(data), `<link rel="icon" type="image/png" href="/icon.png">`); n != 1 {
			// Report it.
			t.Errorf("%s names the tab icon %d times, want 1", name, n)
		} // end of the icon check
	} // end of the loop over the pages
} // end of the test
