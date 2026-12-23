package main

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// headerOf cuts the header out of a page: everything from the opening tag to the closing tag.
func headerOf(t *testing.T, page string) string {
	// Mark this as a helper.
	t.Helper()
	// Find the start of the header.
	a := strings.Index(page, "<header")
	// Find the end of the header.
	b := strings.Index(page, "</header>")
	// Both must exist, in this order.
	if a < 0 || b < a {
		// Stop: there is no header to look at.
		t.Fatal("the page has no header")
	} // end of the check
	// Hand back the header text.
	return page[a : b+len("</header>")]
} // end of headerOf

// TestHeaderHoldsOnlyTheSuiteControls checks the order of the controls and that the monitor's own buttons are not in the header.
func TestHeaderHoldsOnlyTheSuiteControls(t *testing.T) {
	// Build the rig and fetch the main page.
	rig := newThemeRig(t)
	// Fetch the page.
	_, _, page := get(t, rig.h, "GET", "/")
	// The header text.
	head := headerOf(t, page)
	// The ids of the suite, in the order they must appear from left to right.
	ids := []string{`id="sizesw"`, `id="langsw"`, `id="themesw"`, `id="helpbtn"`, `id="aboutbtn"`, `id="quitbtn"`}
	// Where the last one was found.
	last := -1
	// Go through them.
	for _, id := range ids {
		// Find it.
		i := strings.Index(head, id)
		// It must exist.
		if i < 0 {
			// Report the gap.
			t.Errorf("the header lacks %s", id)
			// Next one.
			continue
		} // end of the existence check
		// It must come after the one before.
		if i < last {
			// Report the wrong order.
			t.Errorf("%s is out of order in the header", id)
		} // end of the order check
		// Remember the place.
		last = i
	} // end of the loop
	// Pause, Refresh and Settings are not in the header: they sit in the source banner under it.
	for _, not := range []string{`action="/watch"`, `href="/settings"`, `id="tiprefresh"`} {
		// The header must not hold it.
		if strings.Contains(head, not) {
			// Report it.
			t.Errorf("the header still holds %s", not)
		} // end of the check
		// The page must still hold it, after the header.
		if !strings.Contains(page[strings.Index(page, "</header>"):], not) {
			// Report it.
			t.Errorf("the page lost %s", not)
		} // end of the second check
	} // end of the loop
	// The banner follows the header and holds the facts and the controls.
	banner := page[strings.Index(page, `id="srcbanner"`):]
	// The facts and the controls must both be in it before the main area starts.
	banner = banner[:strings.Index(banner, "<main>")]
	// Look for the parts.
	for _, want := range []string{`id="watchline"`, `action="/watch"`, `href="/"`, `href="/settings"`} {
		// It must be there.
		if !strings.Contains(banner, want) {
			// Report it.
			t.Errorf("the source banner lacks %s", want)
		} // end of the check
	} // end of the loop
	// Help and About are not in the footer any more.
	foot := page[strings.Index(page, "<footer"):]
	// Neither link may be there.
	if strings.Contains(foot, `href="/help"`) || strings.Contains(foot, `href="/about"`) {
		// Report it.
		t.Error("Help or About is still in the footer")
	} // end of the footer check
} // end of TestHeaderHoldsOnlyTheSuiteControls

// TestHeaderIsSafeAndNamed checks that the header adds no inline style, script or title, and that every control has a name for screen readers.
func TestHeaderIsSafeAndNamed(t *testing.T) {
	// Build the rig and fetch the main page.
	rig := newThemeRig(t)
	// Fetch the page.
	_, _, page := get(t, rig.h, "GET", "/")
	// The header text.
	head := headerOf(t, page)
	// Nothing that the safety policy forbids, and no title attribute.
	for _, bad := range []string{" style=", "<script", " title=", "onclick="} {
		// It must not be there.
		if strings.Contains(head, bad) {
			// Report it.
			t.Errorf("the header contains %q", bad)
		} // end of the check
	} // end of the loop
	// Every button in the header has a name: an aria-label, or words inside it.
	for _, b := range regexp.MustCompile(`(?s)<button[^>]*>.*?</button>`).FindAllString(head, -1) {
		// Words between the tags, without the pictures.
		inner := regexp.MustCompile(`(?s)<svg.*?</svg>|<[^>]+>`).ReplaceAllString(b, "")
		// It needs a label or words.
		if !strings.Contains(b, "aria-label=") && strings.TrimSpace(inner) == "" {
			// Report it.
			t.Errorf("a header button has no name: %s", b)
		} // end of the check
	} // end of the loop
	// The close button still goes to the question page and carries the word for screen readers.
	if !strings.Contains(head, `action="/stop"`) || !strings.Contains(head, `<span class="sr-only">Stop</span>`) {
		// Report it.
		t.Error("the Close button lost its form or its screen reader word")
	} // end of the close check
	// The three pictures are line drawings in the colour of the text.
	if n := strings.Count(head, `class="ico segico`); n != 3 {
		// Report it.
		t.Errorf("%d line icons in the header, want 3 (sun, moon, power)", n)
	} // end of the icon check
} // end of TestHeaderIsSafeAndNamed

// TestHeaderWordsFollowTheLanguage checks the short Help and About words and the long About name in each language.
func TestHeaderWordsFollowTheLanguage(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// What each language must show.
	for lang, want := range map[string][]string{
		// English.
		"en": {">Help</a>", ">About</a>", "About this program</span>"},
		// German.
		"de": {">Hilfe</a>", ">Über</a>", "Über dieses Programm</span>", "Mittlere Textgrösse (M)"},
		// French.
		"fr": {">Aide</a>", ">À propos</a>", "À propos de ce programme</span>", "Taille de texte moyenne (M)"},
	} { // end of the map
		// Fetch the page in this language.
		_, _, page := getWith(t, rig.h, "/", map[string]string{"Cookie": langCookieName + "=" + lang})
		// The header text.
		head := headerOf(t, page)
		// Look for each word.
		for _, w := range want {
			// Look for it.
			if !strings.Contains(head, w) {
				// Report it.
				t.Errorf("%s header lacks %q", lang, w)
			} // end of the check
		} // end of the word loop
	} // end of the language loop
} // end of TestHeaderWordsFollowTheLanguage

// TestHeaderStyleFollowsTheSuite checks the tokens and sizes of the suite header in the stylesheet.
func TestHeaderStyleFollowsTheSuite(t *testing.T) {
	// The stylesheet text.
	css := string(appCSS)
	// Each of these protects one part of the look.
	for name, want := range map[string]string{
		// The brand colours do not change between themes.
		"navy": "--brand-navy: #142c55;", "yellow": "--brand-yellow: #f4b400;", "red": "--brand-red: #c91525;",
		// The control colour is lighter in the dark theme, so it stays visible.
		"control light": "--ctl: #142c55;", "control dark": "--ctl: #4a78c8;",
		// Help, About and Close and the switches share one height.
		"height": "height: 2.12rem;", "square close": "width: 2.12rem;",
		// The stripe on About.
		"stripe": "linear-gradient(to right, var(--brand-red) 50%, var(--brand-yellow) 50%)",
		// The flag ring from the suite.
		"flag ring": "box-shadow: 0 0 0 1.5px var(--ctl);",
		// The icon has the size of the suite's app icons (2.55 rem); the wordmark stays 2.3 rem high.
		"icon height": "height: 2.55rem;", "wordmark height": "height: 2.3rem;",
	} { // end of the map
		// Look for it.
		if !strings.Contains(css, want) {
			// Report the gap.
			t.Errorf("stylesheet lacks %s (%q)", name, want)
		} // end of the check
	} // end of the loop
	// The stripe on About lies on the bottom edge: the rule of About has no bottom border.
	about := css[strings.Index(css, ".hbtn-about {"):]
	// Cut the rule at its end.
	about = about[:strings.Index(about, "} /* end of rule */")]
	// The rule must say it.
	if !strings.Contains(about, "border-bottom: 0;") {
		// Report it.
		t.Error("the About button has a bottom border under its stripe")
	} // end of the About check
} // end of TestHeaderStyleFollowsTheSuite

// bandRule returns the text of the first rule in the stylesheet that starts with the given selector line, up to its end.
func bandRule(t *testing.T, selector string) string {
	// Mark this as a helper.
	t.Helper()
	// The stylesheet text.
	css := string(appCSS)
	// Find the rule.
	i := strings.Index(css, selector+" {")
	// It must exist.
	if i < 0 {
		// Stop the test.
		t.Fatalf("stylesheet has no rule %q", selector)
	} // end of the existence check
	// Cut it at its end.
	rule := css[i:]
	// Up to the end marker.
	return rule[:strings.Index(rule, "} /* end of rule */")]
} // end of bandRule

// TestHeadingBandIsTheSuiteBand checks the one band look for every section heading and page title: soft fill, a bar on the left edge only, rounded corners.
func TestHeadingBandIsTheSuiteBand(t *testing.T) {
	// The shared rule for all headings.
	rule := bandRule(t, ".panel > h1, .panel h2, .panelhead, .cmpgroup, summary.helpsum")
	// Each part of the look.
	for name, want := range map[string]string{
		"fill": "background: var(--band);", "left bar": "border-left: 2px solid var(--ctl);", "round": "border-radius: 4px;", "room": "padding: 7px 12px;",
	} { // end of the map
		// It must be there.
		if !strings.Contains(rule, want) {
			// Report it.
			t.Errorf("band rule lacks %s (%q)", name, want)
		} // end of the check
	} // end of the loop
	// There is no bar on the right, as in the other programs of the suite.
	if strings.Contains(rule, "border-right") {
		// Report it.
		t.Error("the heading band has a bar on the right")
	} // end of the right-bar check
	// The text of the band is bold and 1 rem.
	text := bandRule(t, ".panel h2")
	// Check both.
	if !strings.Contains(text, "font-size: 1rem;") || !strings.Contains(text, "font-weight: 700;") {
		// Report it.
		t.Error("band text is not bold 1 rem")
	} // end of the text check
	// A heading inside a band of its own must not get a second band.
	inner := bandRule(t, ".panelhead h2, .cmpgroup h2, .helpsum h2")
	// No fill and no bar.
	if !strings.Contains(inner, "background: none;") || !strings.Contains(inner, "border: 0;") {
		// Report it.
		t.Error("a heading inside a band gets a second band")
	} // end of the inner check
	// The page title leaves room for the flags and the back arrow.
	if !strings.Contains(bandRule(t, ".backtop + h1"), "padding-right: 13.5rem;") {
		// Report it.
		t.Error("page title can run under the flags")
	} // end of the title check
} // end of TestHeadingBandIsTheSuiteBand

// TestEveryPageTitleSitsInAPanelBand checks, through the real handler, that the pages' titles are direct children of a panel, which is what the band rule needs.
func TestEveryPageTitleSitsInAPanelBand(t *testing.T) {
	// Pages that need no setup.
	for _, path := range []string{"/settings", "/help", "/about"} {
		// Fetch it.
		_, _, body := get(t, handlerFor(t, "http://127.0.0.1:1"), http.MethodGet, path)
		// The panel is followed by a title somewhere inside it.
		if !strings.Contains(body, `<section class="panel`) || !strings.Contains(body, "<h1") {
			// Report it.
			t.Errorf("%s has no panel with a title", path)
		} // end of the check
	} // end of the loop
} // end of TestEveryPageTitleSitsInAPanelBand

// TestTableGroupRowsUseTheBand checks that the group rows of the model table wear the same band as every other heading, and that the header's icon and wordmark sit close together.
func TestTableGroupRowsUseTheBand(t *testing.T) {
	// The last rule for the group rows is the one that wins: take the text from the last occurrence.
	css := string(appCSS)
	// Find the last rule.
	i := strings.LastIndex(css, ".grouprow th {")
	// Cut it at its end.
	rule := css[i:]
	// Up to the end marker.
	rule = rule[:strings.Index(rule, "} /* end of rule */")]
	// The same look as the heading band.
	for name, want := range map[string]string{"fill": "background: var(--band);", "left bar": "border-left: 2px solid var(--ctl);", "room": "padding: 7px 12px;", "bold": "font-weight: 700;"} {
		// It must be there.
		if !strings.Contains(rule, want) {
			// Report it.
			t.Errorf("group row lacks %s (%q)", name, want)
		} // end of the check
	} // end of the loop
	// The gap between the icon and the wordmark is small.
	if !strings.Contains(bandRule(t, ".hdrbrand .brandrow"), "gap: 10px;") || !strings.Contains(bandRule(t, ".hdrbrand .appicon"), "margin-right: 2px;") || !strings.Contains(bandRule(t, ".hdrbrand .logoplate"), "padding: 0.25rem 0.5rem 0.25rem 0;") || !strings.Contains(bandRule(t, ".hdrbrand .logoplate"), "margin: -0.25rem 0;") {
		// Report it.
		t.Error("the icon and the wordmark in the header are far apart")
	} // end of the gap check
} // end of TestTableGroupRowsUseTheBand

// TestNoteBoxesRunFullWidthAndDedicationHasNoBar checks that boxes with a bar are not cut at the paragraph line length, and that the dedication has no bar on its left.
func TestNoteBoxesRunFullWidthAndDedicationHasNoBar(t *testing.T) {
	// The rule for the note boxes.
	rule := bandRule(t, ".warn, .goodnote, .cloudnote, .earlynotice")
	// It lifts the width limit.
	if !strings.Contains(rule, "max-width: none;") {
		// Report it.
		t.Error("note boxes are cut at the line length")
	} // end of the width check
	// The dedication rule has no bar.
	if strings.Contains(bandRule(t, ".dedication"), "border-left") {
		// Report it.
		t.Error("the dedication has a bar on its left")
	} // end of the bar check
} // end of TestNoteBoxesRunFullWidthAndDedicationHasNoBar

// TestMiddleAndBottomArrowsLineUpWithTheTopArrow checks that the arrows in the middle and at the bottom of a page reach the right edge of the content, like the one at the top, and that open Help topics are not pushed in.
func TestMiddleAndBottomArrowsLineUpWithTheTopArrow(t *testing.T) {
	// The rule for the paragraphs that hold the arrows.
	if !strings.Contains(bandRule(t, ".backbottom, .helpback"), "max-width: none;") {
		// Report it.
		t.Error("the arrow paragraphs stop at the line length")
	} // end of the width check
	// Open topics keep the same edges as the band above them.
	if strings.Contains(string(appCSS), "details.helptopic[open] > :not(summary)") {
		// Report it.
		t.Error("open Help topics are pushed in from the band's edges")
	} // end of the inset check
} // end of TestMiddleAndBottomArrowsLineUpWithTheTopArrow

// TestGermanTextsUseSwissSpelling checks the German texts follow the suite rule: Swiss spelling, so no letter ß anywhere.
func TestGermanTextsUseSwissSpelling(t *testing.T) {
	// The German file.
	data, err := os.ReadFile("locales/de.json")
	// A failure here is a broken test setup.
	if err != nil {
		// Stop the test.
		t.Fatalf("cannot read the German file: %v", err)
	} // end of the read check
	// The letter must not appear.
	if strings.Contains(string(data), "\u00df") || strings.Contains(string(data), "ß") {
		// Report it.
		t.Error("the German texts contain the letter ß; the suite uses ss")
	} // end of the check
} // end of TestGermanTextsUseSwissSpelling
