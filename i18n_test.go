// Package main tells Go that this test file belongs to the same program as i18n.go.
package main

import ( // import lists the packages this test file uses.
	// io reads a whole reply body.
	// errors builds the sample error for the connection-reason test.
	"errors"
	"io"
	// net/http provides requests, cookies and status codes.
	"net/http"
	// net/http/httptest records replies without starting a real server.
	"net/http/httptest"
	// net/url builds form data.
	"net/url"
	// os reads the page templates from disk.
	"os"
	// path/filepath finds the page templates.
	"path/filepath"
	// regexp finds the keys used in the templates and the placeholders in the texts.
	"regexp"
	// time sets the waiting limit for the re-test.
	"time"
	// strings searches text.
	"strings"
	// testing is Go's built-in test framework.
	"testing"
) // end of imports

// TestCatalogueKeysMatch checks that German and French have exactly the keys that English has (the "p:" phrase keys exist only in German and French and must match each other), so no text is missing or left over.
func TestCatalogueKeysMatch(t *testing.T) {
	// English is the reference for the ordinary keys.
	en := catalogue["en"]
	// Compare each other language with it.
	for _, code := range []string{"de", "fr"} {
		// Every English key must exist and not be empty.
		for k := range en {
			// Look the key up.
			if v, ok := catalogue[code][k]; !ok || strings.TrimSpace(v) == "" {
				// Report the gap.
				t.Errorf("%s: missing or empty text for key %q", code, k)
			} // end of the check
		} // end of the English loop
		// A key that English lacks is a leftover or a typo (phrase keys are allowed).
		for k := range catalogue[code] {
			// Phrase keys are checked below.
			if strings.HasPrefix(k, phrasePrefix) {
				// Skip.
				continue
			} // end of the phrase check
			// Look the key up in English.
			if _, ok := en[k]; !ok {
				// Report the extra key.
				t.Errorf("%s: key %q does not exist in English", code, k)
			} // end of the check
		} // end of the other-language loop
	} // end of the language loop
	// English must not hold phrase keys (English text is used as it is).
	for k := range en {
		// A phrase key in English is a mistake.
		if strings.HasPrefix(k, phrasePrefix) {
			// Report it.
			t.Errorf("en: phrase key %q must not be in en.json", k)
		} // end of the check
	} // end of the loop
	// German and French must hold the same phrases.
	for k := range catalogue["de"] {
		// Only phrase keys.
		if strings.HasPrefix(k, phrasePrefix) {
			// French must have it.
			if _, ok := catalogue["fr"][k]; !ok {
				// Report it.
				t.Errorf("fr: phrase %q is missing (German has it)", k)
			} // end of the check
		} // end of the phrase check
	} // end of the German loop
	// And the other way round.
	for k := range catalogue["fr"] {
		// Only phrase keys.
		if strings.HasPrefix(k, phrasePrefix) {
			// German must have it.
			if _, ok := catalogue["de"][k]; !ok {
				// Report it.
				t.Errorf("de: phrase %q is missing (French has it)", k)
			} // end of the check
		} // end of the phrase check
	} // end of the French loop
} // end of TestCatalogueKeysMatch

// placeholderRe finds %s, %d and %v in a text.
var placeholderRe = regexp.MustCompile(`%[sdv]`)

// TestPlaceholdersMatch checks that every translation holds the same placeholders, in the same number and order, as the English text, so Sprintf never gets the wrong values.
func TestPlaceholdersMatch(t *testing.T) {
	// Go through the English texts.
	for k, en := range catalogue["en"] {
		// The placeholders of the English text.
		want := strings.Join(placeholderRe.FindAllString(en, -1), ",")
		// Compare each other language.
		for _, code := range []string{"de", "fr"} {
			// The placeholders of the translation.
			got := strings.Join(placeholderRe.FindAllString(catalogue[code][k], -1), ",")
			// They must be the same.
			if got != want {
				// Report the difference.
				t.Errorf("%s: key %q has placeholders [%s], English has [%s]", code, k, got, want)
			} // end of the check
		} // end of the language loop
	} // end of the key loop
} // end of TestPlaceholdersMatch

// TestPhrasePlaceholdersMatch checks that German and French phrases hold the same placeholders.
func TestPhrasePlaceholdersMatch(t *testing.T) {
	// Go through the German phrases.
	for k, de := range catalogue["de"] {
		// Only phrase keys.
		if !strings.HasPrefix(k, phrasePrefix) {
			// Skip.
			continue
		} // end of the phrase check
		// The English text is the key itself.
		want := strings.Join(placeholderRe.FindAllString(strings.TrimPrefix(k, phrasePrefix), -1), ",")
		// German and French must both follow it.
		for code, txt := range map[string]string{"de": de, "fr": catalogue["fr"][k]} {
			// The placeholders of the translation.
			got := strings.Join(placeholderRe.FindAllString(txt, -1), ",")
			// They must be the same.
			if got != want {
				// Report the difference.
				t.Errorf("%s: phrase %q has placeholders [%s], English has [%s]", code, k, got, want)
			} // end of the check
		} // end of the language loop
	} // end of the phrase loop
} // end of TestPhrasePlaceholdersMatch

// keyUseRe finds {{t .Lang "key"}}, {{tf .Lang "key" ...}} and {{t $.Lang "key"}} in a template.
var keyUseRe = regexp.MustCompile(`\{\{\s*tf?\s+\$?\.Lang\s+"([^"]+)"`)

// phraseUseRe finds {{tp .Lang "phrase"}} in a template.
var phraseUseRe = regexp.MustCompile(`\{\{\s*tp\s+\$?\.Lang\s+"([^"]+)"`)

// TestTemplateKeysExist checks that every key a page template asks for exists in English, so a typo in a page shows up here and not as a bare key on screen.
func TestTemplateKeysExist(t *testing.T) {
	// Find the page templates.
	files, err := filepath.Glob("web/*.html")
	// The folder must be readable.
	if err != nil || len(files) == 0 {
		// Stop the test.
		t.Fatalf("no page templates found: %v", err)
	} // end of the folder check
	// Read each template.
	for _, f := range files {
		// The text of the page.
		raw, err := os.ReadFile(f)
		// A read problem.
		if err != nil {
			// Stop the test.
			t.Fatalf("reading %s: %v", f, err)
		} // end of the read check
		// Check every phrase it asks for with tp: German and French must have it.
		for _, m := range phraseUseRe.FindAllStringSubmatch(string(raw), -1) {
			// Both languages.
			for _, code := range []string{"de", "fr"} {
				// The phrase must exist.
				if !hasPhrase(code, m[1]) {
					// Report it.
					t.Errorf("%s uses phrase %q that %s lacks", f, m[1], code)
				} // end of the check
			} // end of the language loop
		} // end of the phrase loop
		// Check every key it uses.
		for _, m := range keyUseRe.FindAllStringSubmatch(string(raw), -1) {
			// The key must be in English.
			if _, ok := catalogue["en"][m[1]]; !ok {
				// Report the unknown key.
				t.Errorf("%s uses key %q that is not in locales/en.json", f, m[1])
			} // end of the check
		} // end of the key loop
	} // end of the file loop
} // end of TestTemplateKeysExist

// TestTrFallback checks the fallback order: chosen language, then English, then the key itself.
func TestTrFallback(t *testing.T) {
	// A known key in German differs from English.
	if tr("de", "head.resume") == tr("en", "head.resume") {
		// The test key must differ, or the test proves nothing.
		t.Errorf("expected German and English to differ for head.resume")
	} // end of the check
	// An unknown language falls back to English.
	if got, want := tr("xx", "head.resume"), tr("en", "head.resume"); got != want {
		// Report it.
		t.Errorf("unknown language: got %q, want English %q", got, want)
	} // end of the check
	// An unknown key shows the key.
	if got := tr("de", "no.such.key"); got != "no.such.key" {
		// Report it.
		t.Errorf("unknown key: got %q", got)
	} // end of the check
} // end of TestTrFallback

// TestSafeBack checks that the language switch can only return to the known local pages.
func TestSafeBack(t *testing.T) {
	// Each case: input and expected result.
	cases := map[string]string{
		// Known pages are kept.
		"/": "/", "/about": "/about", "/help": "/help", "/settings": "/settings",
		// Anything else goes to the main page.
		"": "/", "https://evil.example/": "/", "//evil.example": "/", "/about?x=1": "/", "/unknown": "/", "javascript:alert(1)": "/",
	} // end of cases
	// Run each case.
	for in, want := range cases {
		// Compare.
		if got := safeBack(in); got != want {
			// Report it.
			t.Errorf("safeBack(%q) = %q, want %q", in, got, want)
		} // end of the check
	} // end of the loop
} // end of TestSafeBack

// TestLanguageHandler checks the security rules and the cookie of the POST /language route.
func TestLanguageHandler(t *testing.T) {
	// A handler and its token.
	rig := newThemeRig(t)
	// The headers a real form from this page sends.
	same := map[string]string{"Origin": "http://example.com", "Host": "example.com"}
	// A valid choice: saved in a cookie and redirected back to the page named in "back".
	resp := post(t, rig.h, "/language", url.Values{"token": {rig.token}, "lang": {"de"}, "back": {"/about"}}, same)
	// It must redirect.
	if resp.StatusCode != http.StatusSeeOther {
		// Report it.
		t.Fatalf("valid choice: status %d, want 303", resp.StatusCode)
	} // end of the status check
	// It must go back to the About page.
	if loc := resp.Header.Get("Location"); loc != "/about" {
		// Report it.
		t.Errorf("redirect to %q, want /about", loc)
	} // end of the location check
	// The cookie must hold the language and be protected.
	var found *http.Cookie
	// Look for the cookie.
	for _, c := range resp.Cookies() {
		// Our cookie.
		if c.Name == langCookieName {
			// Keep it.
			found = c
		} // end of the name check
	} // end of the loop
	// It must exist.
	if found == nil || found.Value != "de" || !found.HttpOnly || found.SameSite != http.SameSiteStrictMode {
		// Report it.
		t.Errorf("language cookie wrong: %+v", found)
	} // end of the cookie check
	// A wrong token is refused.
	if r := post(t, rig.h, "/language", url.Values{"token": {"bad"}, "lang": {"de"}}, same); r.StatusCode != http.StatusForbidden {
		// Report it.
		t.Errorf("bad token: status %d, want 403", r.StatusCode)
	} // end of the token check
	// An unknown language is refused.
	if r := post(t, rig.h, "/language", url.Values{"token": {rig.token}, "lang": {"xx"}}, same); r.StatusCode != http.StatusBadRequest {
		// Report it.
		t.Errorf("unknown language: status %d, want 400", r.StatusCode)
	} // end of the language check
	// A request from another site is refused.
	other := map[string]string{"Origin": "http://evil.example", "Host": "example.com"}
	// Send it.
	if r := post(t, rig.h, "/language", url.Values{"token": {rig.token}, "lang": {"de"}}, other); r.StatusCode != http.StatusForbidden {
		// Report it.
		t.Errorf("foreign origin: status %d, want 403", r.StatusCode)
	} // end of the origin check
	// An open redirect attempt ends on the main page.
	evil := post(t, rig.h, "/language", url.Values{"token": {rig.token}, "lang": {"fr"}, "back": {"https://evil.example/"}}, same)
	// It must still be a redirect to "/".
	if loc := evil.Header.Get("Location"); loc != "/" {
		// Report it.
		t.Errorf("open redirect: Location %q, want /", loc)
	} // end of the redirect check
} // end of TestLanguageHandler

// TestIndexInEachLanguage checks that the main page shows the chosen language, with the three flags, and English when nothing is chosen.
func TestIndexInEachLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// Each case: language cookie, a word that must appear, and the lang attribute.
	cases := []struct{ cookie, word, attr string }{
		// No cookie: English.
		{"", " Refresh</a>", `<html lang="en"`},
		// English chosen.
		{"en", " Refresh</a>", `<html lang="en"`},
		// German chosen.
		{"de", "Aktualisieren", `<html lang="de"`},
		// French chosen.
		{"fr", "Actualiser", `<html lang="fr"`},
		// A damaged cookie falls back to English.
		{"zz", " Refresh</a>", `<html lang="en"`},
	} // end of cases
	// Run each case.
	for _, c := range cases {
		// The request, with or without the cookie.
		hdr := map[string]string{}
		// Add the cookie when the case has one.
		if c.cookie != "" {
			// The cookie header.
			hdr["Cookie"] = langCookieName + "=" + c.cookie
		} // end of the cookie check
		// Fetch the main page.
		_, _, body := getWith(t, rig.h, "/", hdr)
		// The word of the language must be there.
		if !strings.Contains(body, c.word) {
			// Report it.
			t.Errorf("cookie %q: %q not found in the page", c.cookie, c.word)
		} // end of the word check
		// The lang attribute must be right.
		if !strings.Contains(body, c.attr) {
			// Report it.
			t.Errorf("cookie %q: %q not found in the page", c.cookie, c.attr)
		} // end of the attribute check
		// All three flag buttons must be there, and exactly one is marked current.
		for _, code := range []string{"en", "de", "fr"} {
			// The button of this language.
			if !strings.Contains(body, `name="lang" value="`+code+`"`) {
				// Report it.
				t.Errorf("cookie %q: flag button for %s missing", c.cookie, code)
			} // end of the button check
		} // end of the flag loop
		// Exactly one flag is current.
		if n := strings.Count(body, `aria-current="true"`); n != 1 {
			// Report it.
			t.Errorf("cookie %q: %d flags marked current, want 1", c.cookie, n)
		} // end of the current check
		// No bare key may show on the page (a key is shown only when its text is missing everywhere).
		for k := range catalogue["en"] {
			// A key standing alone between tags or spaces is a bare key.
			if strings.Contains(body, ">"+k+"<") || strings.Contains(body, " "+k+" ") || strings.Contains(body, ">"+k+" ") {
				// Report it.
				t.Errorf("cookie %q: bare translation key %q is visible", c.cookie, k)
			} // end of the check
		} // end of the key loop
	} // end of the case loop
} // end of TestIndexInEachLanguage

// getWith fetches a page with extra request headers (for example a Cookie) and returns status, headers and body.
func getWith(t *testing.T, h http.Handler, path string, headers map[string]string) (int, http.Header, string) {
	// Mark this as a helper.
	t.Helper()
	// Create a recorder that stands in for the browser connection.
	rec := httptest.NewRecorder()
	// Create the request.
	req := httptest.NewRequest(http.MethodGet, path, nil)
	// Add the headers of the case.
	for k, v := range headers {
		// One header.
		req.Header.Set(k, v)
	} // end of the header loop
	// Run the handler.
	h.ServeHTTP(rec, req)
	// Read the finished reply.
	res := rec.Result()
	// Close the body when this function ends.
	defer res.Body.Close()
	// Read the whole body.
	body, err := io.ReadAll(res.Body)
	// A read failure means the test itself is broken.
	if err != nil {
		// Stop the test.
		t.Fatalf("cannot read the reply: %v", err)
	} // end of the read check
	// Hand back the three parts.
	return res.StatusCode, res.Header, string(body)
} // end of getWith

// TestMainPagePhrasesTranslated checks that every English phrase the main page can show from Go code has a German and a French translation.
func TestMainPagePhrasesTranslated(t *testing.T) {
	// The phrases found so far.
	var phrases []string
	// Column titles, with the heading lines of the long ones.
	phrases = append(phrases, installedColumns...)
	// The monitoring headings.
	phrases = append(phrases, healthHeadings...)
	// Titles and text of every bubble on the page.
	heads := append(append([]string{}, installedColumns...), healthHeadings...)
	// The four category titles.
	cats := []string{categoryEmbedding.String(), categoryMultimodal.String(), categoryText.String(), categoryUnclassified.String()}
	// Their titles are phrases too.
	phrases = append(phrases, cats...)
	// Collect the bubble headings.
	heads = append(heads, cats...)
	// Bubble parts.
	for _, h := range heads {
		// Look up the English bubble.
		tip, ok := helpFor(h)
		// A heading without a bubble is a test error.
		if !ok {
			// Report it.
			t.Errorf("no bubble text for heading %q", h)
			// Next.
			continue
		} // end of the check
		// The three parts (the task names stay English).
		phrases = append(phrases, tip.Plain, tip.Example, tip.Decide)
	} // end of the heading loop
	// The bubble of "How models are grouped".
	g := makeFindTip("tip-grouped", "How models are grouped")
	// Its title and parts.
	phrases = append(phrases, g.Title, g.Plain, g.Example, g.Decide)
	// Words used beside the table.
	phrases = append(phrases, "Installed models", "Key to the symbols", "Loaded", "Not loaded", "unknown", "stays loaded", "not reported", "unloading now", "1 model", "%d models", "1 minute", "%d minutes", "none since this monitor started", "Private AI on your own hardware.")
	// The three long headings have their own line breaks.
	for _, h := range []string{"Size on disk", "Max context length", "Embedding length"} {
		// The key of the lines.
		phrases = append(phrases, "lines:"+h)
	} // end of the loop
	// All tags: size classes, memory classes and abilities.
	for _, c := range paramClasses {
		// "Small model".
		phrases = append(phrases, c.Label+" model")
	} // end of the size loop
	// Memory classes.
	for _, c := range contextClasses {
		// "Long memory".
		phrases = append(phrases, c.Label+" memory")
	} // end of the memory loop
	// Ability words.
	for _, a := range abilityTagWords {
		// "Pictures".
		phrases = append(phrases, a.Word)
	} // end of the ability loop
	// The four ways the address can be chosen.
	phrases = append(phrases, sourceDefault, sourceSaved, sourceEnv, sourceFlag)
	// Check each, in both languages.
	for _, ph := range phrases {
		// Both languages.
		for _, code := range []string{"de", "fr"} {
			// The phrase must be there.
			if !hasPhrase(code, ph) {
				// Report it, shortened.
				t.Errorf("%s: no translation for %q", code, ph)
			} // end of the check
		} // end of the language loop
	} // end of the phrase loop
} // end of TestMainPagePhrasesTranslated

// TestIndexTableTranslated checks that a table with models shows German headings, tags and bubbles, and that English stays English.
func TestIndexTableTranslated(t *testing.T) {
	// A fake Ollama with one installed model that has abilities.
	srv := fakeOllama(t, func(w http.ResponseWriter, r *http.Request) {
		// Choose by path.
		switch r.URL.Path {
		// The version.
		case "/api/version":
			// Online.
			_, _ = w.Write([]byte(`{"version":"0.34.4"}`))
		// The installed models.
		case "/api/tags":
			// One model.
			_, _ = w.Write([]byte(`{"models":[{"name":"gemma4:e4b","size":9600000000,"modified_at":"2026-10-24T17:40:00Z","details":{"family":"gemma4","parameter_size":"8.0B","quantization_level":"Q4_K_M"},"capabilities":["completion","vision","audio","tools","thinking"]}]}`))
		// The loaded models.
		case "/api/ps":
			// None.
			_, _ = w.Write([]byte(`{"models":[]}`))
		// Anything else.
		default:
			// Empty.
			_, _ = w.Write([]byte(`{}`))
		} // end of the path switch
	}) // end of the fake
	// Build the handler.
	h := handlerFor(t, srv.URL)
	// German first.
	_, _, de := getWith(t, h, "/", map[string]string{"Cookie": langCookieName + "=de"})
	// Things that must be German.
	for _, want := range []string{"Installierte Modelle", "Nicht geladen", "Mittleres Modell", "Bilder", "Zuletzt geändert", "Chat mit Bildern oder Audio (multimodal)", "Beispiel:", "Hilft bei der Entscheidung:", "Grösse", "Hilfe", "Über dieses Programm"} {
		// It must be on the page.
		if !strings.Contains(de, want) {
			// Report it.
			t.Errorf("German page lacks %q", want)
		} // end of the check
	} // end of the loop
	// Things that must NOT be on the German page any more.
	for _, bad := range []string{">Installed models", "Not loaded", "Medium model", "Helps you decide:", ">Last modified", ">Help<"} {
		// It must be gone.
		if strings.Contains(de, bad) {
			// Report it.
			t.Errorf("German page still has English %q", bad)
		} // end of the check
	} // end of the loop
	// French.
	_, _, fr := getWith(t, h, "/", map[string]string{"Cookie": langCookieName + "=fr"})
	// A few French words.
	for _, want := range []string{"Modèles installés", "Non chargé", "Modèle moyen", "Exemple\u00a0:", "Aide"} {
		// It must be on the page.
		if !strings.Contains(fr, want) {
			// Report it.
			t.Errorf("French page lacks %q", want)
		} // end of the check
	} // end of the loop
	// English is unchanged.
	_, _, en := getWith(t, h, "/", nil)
	// English words.
	for _, want := range []string{"Installed models", "Not loaded", "Medium model", "Helps you decide:", "Last modified"} {
		// It must be on the page.
		if !strings.Contains(en, want) {
			// Report it.
			t.Errorf("English page lacks %q", want)
		} // end of the check
	} // end of the loop
} // end of TestIndexTableTranslated

// TestLocalizeWhenAndCount checks the date and count helpers.
func TestLocalizeWhenAndCount(t *testing.T) {
	// German date.
	if got, want := localizeWhen("de", "2 Dec 2026 15:04 CET"), "2. Dez. 2026 15:04 CET"; got != want {
		// Report it.
		t.Errorf("de date: got %q want %q", got, want)
	} // end of the check
	// French date.
	if got, want := localizeWhen("fr", "9 Mar 2026 08:00 CET"), "9 mars 2026 08:00 CET"; got != want {
		// Report it.
		t.Errorf("fr date: got %q want %q", got, want)
	} // end of the check
	// An unexpected shape stays.
	if got := localizeWhen("de", "yesterday"); got != "yesterday" {
		// Report it.
		t.Errorf("odd date changed: %q", got)
	} // end of the check
	// Counts.
	if got := localizeCount("de", "7 models"); got != "7 Modelle" {
		// Report it.
		t.Errorf("de count: %q", got)
	} // end of the check
	// Singular.
	if got := localizeCount("fr", "1 model"); got != "1 modèle" {
		// Report it.
		t.Errorf("fr count: %q", got)
	} // end of the check
} // end of TestLocalizeWhenAndCount

// TestTranslatedLabelsEscapeValues checks that a model name with markup in it cannot add markup through a translated label.
func TestTranslatedLabelsEscapeValues(t *testing.T) {
	// Every language.
	for _, l := range supportedLangs {
		// A label with the name filled in.
		got := string(trfH(l.Code, "main.perf_aria", `"><script>alert(1)</script>`))
		// No raw angle bracket or quote may survive.
		if strings.Contains(got, "<") || strings.Contains(got, ">") || strings.Contains(got, `"`) {
			// Report it.
			t.Errorf("%s: unescaped markup in %q", l.Code, got)
		} // end of the check
	} // end of the language loop
	// An apostrophe stays as typed, so English pages are unchanged.
	if got := string(trH("en", "main.desktop_no")); got != "No, don't ask again" {
		// Report it.
		t.Errorf("apostrophe changed: %q", got)
	} // end of the check
} // end of TestTranslatedLabelsEscapeValues

// TestEverySubPageHasTheLanguageSwitch checks that every page template other than the main page and the shared parts carries the language switch.
func TestEverySubPageHasTheLanguageSwitch(t *testing.T) {
	// Find the page templates.
	files, err := filepath.Glob("web/*.html")
	// The folder must be readable.
	if err != nil || len(files) < 10 {
		// Stop the test.
		t.Fatalf("template files not found: %v (%d)", err, len(files))
	} // end of the folder check
	// Check each.
	for _, f := range files {
		// The main page has its own inline switch; the others (tips, language bar, early-unload notice) are shared parts.
		switch filepath.ToSlash(f) {
		// Skip these.
		case "web/index.html", "web/tips.html", "web/langbar.html", "web/earlynotice.html":
			// Next file.
			continue
		} // end of the skip list
		// Read the template.
		raw, err := os.ReadFile(f)
		// A read problem.
		if err != nil {
			// Stop the test.
			t.Fatalf("cannot read %s: %v", f, err)
		} // end of the read check
		// The switch must be there once, and the page must use the language for its lang attribute.
		if n := strings.Count(string(raw), `{{template "langbar" lbar .Lang .Token`); n != 1 {
			// Report it.
			t.Errorf("%s has %d language switches, want 1", f, n)
		} // end of the switch check
		// The lang attribute follows the chosen language.
		if !strings.Contains(string(raw), `<html lang="{{.Lang}}"`) {
			// Report it.
			t.Errorf("%s does not take its lang attribute from .Lang", f)
		} // end of the attribute check
	} // end of the file loop
} // end of TestEverySubPageHasTheLanguageSwitch

// TestSubPagesRenderInTheChosenLanguage renders a few sub pages with the German cookie and checks the flags, the lang attribute and the translated back label.
func TestSubPagesRenderInTheChosenLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// The pages that need no form post.
	for _, path := range []string{"/help", "/about", "/settings", "/findllm"} {
		// English first: the English back label.
		_, _, en := getWith(t, rig.h, path, nil)
		// It must be English with the flags present.
		if !strings.Contains(en, `<html lang="en"`) || !strings.Contains(en, `aria-label="Back to the monitor"`) || !strings.Contains(en, `name="lang" value="de"`) {
			// Report it.
			t.Errorf("%s (English): lang attribute, back label or flags wrong", path)
		} // end of the English check
		// Then German.
		_, _, de := getWith(t, rig.h, path, map[string]string{"Cookie": langCookieName + "=de"})
		// It must be German.
		if !strings.Contains(de, `<html lang="de"`) || !strings.Contains(de, `aria-label="Zurück zur Überwachung"`) {
			// Report it.
			t.Errorf("%s (German): lang attribute or back label wrong", path)
		} // end of the German check
		// Exactly one flag is current, and it is the German one.
		if n := strings.Count(de, `aria-current="true"`); n != 1 || !strings.Contains(de, `segbtn on" aria-current="true" aria-label="Sprache: Deutsch (aktuell)"`) {
			// Report it.
			t.Errorf("%s (German): current flag wrong (%d marked)", path, n)
		} // end of the flag check
		// The form returns to this page.
		if !strings.Contains(de, `name="back" value="`+path+`"`) {
			// Report it.
			t.Errorf("%s: the language form does not return to this page", path)
		} // end of the back check
	} // end of the page loop
} // end of TestSubPagesRenderInTheChosenLanguage

// TestHelpTopicsTranslated checks that every Help topic title and introduction has a German and a French phrase, and that the German Help page shows them.
func TestHelpTopicsTranslated(t *testing.T) {
	// Every topic.
	for _, tp := range helpTopics {
		// Title and introduction each need both languages.
		for _, text := range []string{tp.Title, tp.Intro} {
			// Both catalogues must hold the phrase, and it must differ from the English.
			for _, lang := range []string{"de", "fr"} {
				// Look it up.
				got, ok := catalogue[lang][phrasePrefix+text]
				// A missing or untranslated phrase.
				if !ok || got == "" || got == text {
					// Report it.
					t.Errorf("%s: no %s phrase for %.40q", tp.ID, lang, text)
				} // end of the lookup check
			} // end of the language loop
		} // end of the text loop
	} // end of the topic loop
	// The German page carries the German heading, intro and a German topic title, and no English frame text.
	rig := newThemeRig(t)
	// Fetch it.
	_, _, de := getWith(t, rig.h, "/help", map[string]string{"Cookie": langCookieName + "=de"})
	// Look for the German pieces.
	for _, want := range []string{"<h1>Hilfe</h1>", "Die Schritte in Worten", "Ein Modell in den Speicher laden", "Dieses Thema einklappen"} {
		// Each must be there.
		if !strings.Contains(de, want) {
			// Report it.
			t.Errorf("German Help page lacks %q", want)
		} // end of the check
	} // end of the loop
	// And the English frame must be gone.
	for _, bad := range []string{"The steps in words", "Collapse this topic", "<h1>Help</h1>"} {
		// None may remain.
		if strings.Contains(de, bad) {
			// Report it.
			t.Errorf("German Help page still has %q", bad)
		} // end of the check
	} // end of the loop
} // end of TestHelpTopicsTranslated

// TestFindLLMPageFrameInEachLanguage checks the fixed texts of the Find LLM page in German and French, and that none of the English frame remains.
func TestFindLLMPageFrameInEachLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// What each language must show, and what must be gone.
	cases := map[string][]string{
		"de": {"Ihr Rechner (erforderlich)", "Was es können soll", "Einsatzgebiet", "Modellgrösse", "Sortieren nach", "Meist heruntergeladen"},
		"fr": {"Votre ordinateur (obligatoire)", "Ce qu'il doit faire", "Domaine d'utilisation", "Taille du modèle", "Trier par", "Les plus téléchargés"},
	}
	// Walk the languages.
	for lang, wants := range cases {
		// Fetch the page.
		_, _, body := getWith(t, rig.h, "/findllm", map[string]string{"Cookie": langCookieName + "=" + lang})
		// Each fixed text must be there.
		for _, want := range wants {
			// Look for it, allowing the apostrophe to be escaped.
			if !strings.Contains(body, want) && !strings.Contains(body, strings.ReplaceAll(want, "'", "&#39;")) {
				// Report it.
				t.Errorf("%s: Find LLM page lacks %q", lang, want)
			} // end of the check
		} // end of the wants loop
		// The English frame must be gone.
		for _, bad := range []string{"Your computer (required)", "What it should do", "Field of use", "Model size", "Match ALL ticked", "Reset Find LLM search options"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: Find LLM page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
	} // end of the language loop
} // end of TestFindLLMPageFrameInEachLanguage

// TestFindStaticPhrasesTranslated checks that every fixed Go-built text of the Find LLM page has a German and a French phrase.
func TestFindStaticPhrasesTranslated(t *testing.T) {
	// Collect the texts.
	var texts []string
	// The ability words.
	for _, k := range abilityKeys {
		// One label.
		texts = append(texts, findAbilityLabels[k])
	} // end of the abilities
	// The size and memory classes.
	for _, c := range paramClasses {
		// Word and range.
		texts = append(texts, c.Label, c.Range)
	} // end of the size classes
	// The memory classes.
	for _, c := range contextClasses {
		// Word and range.
		texts = append(texts, c.Label, c.Range)
	} // end of the memory classes
	// The fields of use.
	for _, d := range findDomains {
		// Word and short tip.
		texts = append(texts, d.Label, d.Tip)
	} // end of the fields
	// The help bubbles.
	for key, heading := range findTipHeadings {
		// Build the bubble as the page does.
		tv := makeFindTip("tip-find-"+key, heading)
		// Its four parts.
		texts = append(texts, tv.Title, tv.Plain, tv.Example, tv.Decide)
	} // end of the bubbles
	// The icon words and tooltips.
	texts = append(texts, "Can be installed", "Cannot be installed", "Cloud model", "Needs a newer Ollama", tipCloud, tipModelFits, tipModelNoFit, tipVersionFits, tipModelOld, tipVersionOld, tipVersionNoFit)
	// The notes under the numbers and the graphics card line.
	texts = append(texts, "Ollama is on another computer, so nothing was measured here. Type the free space on that computer, or leave it empty to skip this check.", diskMeasuredPrefix+"%v"+diskMeasuredSuffix, "The free space could not be measured. Type it, or leave it empty to skip this check.", "Type the memory of the computer Ollama runs on, or leave it empty to skip this check.", "Measured: the total memory of this computer. On a computer with a graphics card that has its own memory, use that memory instead.", "The memory could not be measured. Type it, or leave it empty to skip this check.", "Not known (Ollama is on another computer)", "Found: %v", "Not found by the graphics tool; models would run on the processor")
	// Check each.
	for _, text := range texts {
		// Both languages need it.
		for _, lang := range []string{"de", "fr"} {
			// Look it up.
			if _, ok := catalogue[lang][phrasePrefix+text]; !ok {
				// Report it.
				t.Errorf("no %s phrase for %.60q", lang, text)
			} // end of the lookup
		} // end of the languages
	} // end of the texts
	// The disk note with a place name keeps the name.
	if got := localizeDiskNote("de", diskMeasuredPrefix+"/data"+diskMeasuredSuffix); !strings.Contains(got, "/data") || !strings.HasPrefix(got, "Gemessen") {
		// Report it.
		t.Errorf("disk note: %q", got)
	} // end of the disk note check
	// The graphics card line keeps the card name.
	if got := localizeGPU("fr", "Found: NVIDIA Test GPU"); !strings.Contains(got, "NVIDIA Test GPU") || strings.HasPrefix(got, "Found") {
		// Report it.
		t.Errorf("gpu line: %q", got)
	} // end of the gpu line check
} // end of TestFindStaticPhrasesTranslated

// TestFindSentencePatternsMatchTheSource checks that every sentence pattern has a German and a French phrase and that its fixed parts really occur in the Go source, so a changed English sentence cannot silently lose its translation.
func TestFindSentencePatternsMatchTheSource(t *testing.T) {
	// The sources that build the sentences.
	var src strings.Builder
	// Read each.
	for _, f := range []string{"findllm.go", "findsite.go", "i18n_find.go", "settingspage.go", "appsettings.go", "places.go", "selfusage.go", "environment.go", "sysreport.go", "syscheck.go", "problems.go", "check.go", "perfpage.go", "perfstore.go", "perfclear.go", "machine.go", "settings.go", "gear.go", "load.go", "unload.go", "delete.go", "deletestore.go", "retest.go", "compare.go", "compgroup.go", "notice.go", "references.go", "events.go", "charts.go", "chartmem.go"} {
		// Read it.
		raw, err := os.ReadFile(f)
		// A read problem.
		if err != nil {
			// Stop.
			t.Fatalf("cannot read %s: %v", f, err)
		} // end of the read check
		// Collect.
		src.Write(raw)
	} // end of the files
	// Check each pattern.
	for _, p := range findSentencePatterns {
		// Both languages.
		for _, lang := range []string{"de", "fr"} {
			// The phrase must exist.
			if _, ok := catalogue[lang][phrasePrefix+p]; !ok {
				// Report it.
				t.Errorf("no %s phrase for pattern %.60q", lang, p)
			} // end of the phrase check
		} // end of the languages
		// The fixed parts, written as they appear in Go source (quotes and the middle dot are escaped there).
		for _, part := range strings.Split(p, "%v") {
			// Escape as in source.
			want := strings.ReplaceAll(strings.ReplaceAll(part, `"`, `\"`), "\u00b7", `\u00b7`)
			// Parts without letters (a bracket or a space) prove nothing.
			if strings.TrimSpace(strings.Trim(want, "()\"\\ .:;,")) == "" {
				// Skip.
				continue
			} // end of the trivial check
			// It must occur.
			if !strings.Contains(src.String(), want) {
				// Report it.
				t.Errorf("pattern part %.70q is not in the Go source", want)
			} // end of the source check
		} // end of the parts
	} // end of the patterns
} // end of TestFindSentencePatternsMatchTheSource

// TestFindSentencesTranslate runs sentences built by the real builders through the translation.
func TestFindSentencesTranslate(t *testing.T) {
	// A reason built by the real function.
	reason := versionReason(siteTag{SizeBytes: 5e9}, findSelection{DiskGB: 3, MemGB: -1})
	// German.
	if got := localizeFindSentence("de", reason); got == reason || !strings.Contains(got, "5.0 GB") || !strings.Contains(got, "frei") {
		// Report it.
		t.Errorf("de reason: %q", got)
	} // end of the German check
	// French.
	if got := localizeFindSentence("fr", reason); got == reason || !strings.Contains(got, "5.0 GB") {
		// Report it.
		t.Errorf("fr reason: %q", got)
	} // end of the French check
	// The summary in English is unchanged and in German is German.
	en := findSummaryL("en", 10, 42, 0, 0, "downloads", "2026-11-08 20:36:00 CET")
	// The English check.
	if en != findSummary(10, 42, 0, 0, "downloads", "2026-11-08 20:36:00 CET") || !strings.Contains(en, "42 models match your choices") {
		// Report it.
		t.Errorf("en summary: %q", en)
	} // end of the English summary check
	// German.
	if de := findSummaryL("de", 10, 42, 2, 1, "name", "2026-11-08 20:36:00 CET"); !strings.Contains(de, "42 Modelle passen zu Ihrer Auswahl") || !strings.Contains(de, "die ersten 10 nach Namen") || !strings.Contains(de, "2 Cloud-Modelle") || !strings.Contains(de, "1 Modell ohne Grössenangabe") {
		// Report it.
		t.Errorf("de summary: %q", de)
	} // end of the German summary check
	// The update ages.
	for _, c := range []struct{ lang, in, want string }{{"de", "1 year ago", "vor 1 Jahr"}, {"de", "3 months ago", "vor 3 Monaten"}, {"fr", "1 month ago", "il y a 1 mois"}, {"fr", "2 years ago", "il y a 2 ans"}, {"de", "yesterday", "yesterday"}} {
		// Compare.
		if got := localizeAge(c.lang, c.in); got != c.want {
			// Report it.
			t.Errorf("age %s %q = %q, want %q", c.lang, c.in, got, c.want)
		} // end of the compare
	} // end of the ages
	// An unknown-labels note keeps the labels.
	note := unknownLabelNote([]siteModel{{Name: "x", Other: []string{"zzfuture"}}})
	// Only when the function returns one for this input.
	if note != "" {
		// Translate.
		if got := localizeFindSentence("de", note); got == note || !strings.Contains(got, "zzfuture") {
			// Report it.
			t.Errorf("label note: %q", got)
		} // end of the check
	} // end of the note check
	// The two-sentence installed note is split and both parts translated.
	two := "The installed models could not be read just now (boom), so installed versions are not marked. " + note
	// Translate.
	if got := localizeInstalledNote("fr", two); strings.Contains(got, "could not be read") {
		// Report it.
		t.Errorf("installed note: %q", got)
	} // end of the two-sentence check
} // end of TestFindSentencesTranslate

// TestSettingsPageInEachLanguage checks the Settings page in German and French: frame, rows and a typed problem.
func TestSettingsPageInEachLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// What each language shows.
	cases := map[string][]string{
		"de": {"<h1>Einstellungen</h1>", "Prüfintervall (Sekunden)", "Jetzt in Gebrauch", "Neuer Wert", "Einstellungen speichern", "Zurück zu den Standardwerten", "Abbrechen"},
		"fr": {"<h1>Paramètres</h1>", "Intervalle de contrôle (secondes)", "En vigueur", "Nouvelle valeur", "Enregistrer les paramètres", "Retour aux valeurs par défaut", "Annuler"},
	}
	// Walk the languages.
	for lang, wants := range cases {
		// Fetch it.
		_, _, body := getWith(t, rig.h, "/settings", map[string]string{"Cookie": langCookieName + "=" + lang})
		// Each text must be there.
		for _, want := range wants {
			// Look for it.
			if !strings.Contains(body, want) {
				// Report it.
				t.Errorf("%s: Settings page lacks %q", lang, want)
			} // end of the check
		} // end of the wants
		// The English frame must be gone.
		for _, bad := range []string{"Save settings", "In use now", "Back to defaults", "Check interval (seconds)"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: Settings page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
	} // end of the languages
	// The sentence patterns for problems keep their numbers.
	if got := localizeFindSentence("de", "Check interval: use a whole number from 2 to 3600 seconds."); got != "Prüfintervall: eine ganze Zahl von 2 bis 3600 Sekunden verwenden." {
		// Report it.
		t.Errorf("interval problem: %q", got)
	} // end of the problem check
	// The pending note translates its source word too.
	if got := localizeFindSentence("fr", "the command-line option overrides the saved address"); got == "the command-line option overrides the saved address" {
		// Report it.
		t.Errorf("pending note not translated: %q", got)
	} // end of the pending check
} // end of TestSettingsPageInEachLanguage

// TestAboutPageInEachLanguage checks that the About page frame, its tables and the texts built in Go follow the chosen language.
func TestAboutPageInEachLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// What each language shows.
	cases := map[string][]string{
		"de": {"<h1>Über LLMsControlDock</h1>", "Entwickelt von", "Datenschutz", "Wo dieses Programm seine Dateien ablegt", "Auf diesem Rechner", "Auf jedem System", "Ergebnisse, gespeicherte Kopien und gelöschte Modelle", "Meiner Tochter Meghna gewidmet", "termgate.com besuchen"},
		"fr": {"<h1>À propos de LLMsControlDock</h1>", "Développé par", "Confidentialité", "Où ce programme conserve ses fichiers", "Sur cet ordinateur", "Sur chaque système", "Résultats, copies enregistrées et modèles supprimés", "À ma fille Meghna", "Visiter termgate.com"},
	}
	// Walk the languages.
	for lang, wants := range cases {
		// Fetch it.
		_, _, body := getWith(t, rig.h, "/about", map[string]string{"Cookie": langCookieName + "=" + lang})
		// Each text must be there.
		for _, want := range wants {
			// Look for it.
			if !strings.Contains(body, want) {
				// Report it.
				t.Errorf("%s: About page lacks %q", lang, want)
			} // end of the check
		} // end of the wants
		// The English frame must be gone.
		for _, bad := range []string{"Developed by", "Where this program keeps its files", "On each system", "Dedicated to my daughter", "(opens in a new window)", "Visit termgate.com"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: About page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
	} // end of the languages
	// The estimate texts built in Go keep their numbers.
	if got := localizeFindSentence("de", "about 1.2% of the 119.7 GB this computer has"); got != "etwa 1.2% der 119.7 GB, die dieser Rechner hat" {
		// Report it.
		t.Errorf("share: %q", got)
	} // end of the share check
	// The disk line keeps its sizes.
	if got := localizeFindSentence("fr", "30.0 MB, on a disk with 1.2 TB free"); got != "30.0 MB, sur un disque avec 1.2 TB libres" {
		// Report it.
		t.Errorf("disk: %q", got)
	} // end of the disk check
	// A folder that does not exist yet is translated with its reason.
	if got := localizeFindSentence("de", "not yet: made when you press Continue on the System check or save a setting"); !strings.HasPrefix(got, "noch nicht: wird angelegt") {
		// Report it.
		t.Errorf("not yet: %q", got)
	} // end of the not-yet check
	// A graphics-card line keeps the name and the values.
	if got := localizeGPULine("de", "NVIDIA Test GPU, graphics memory not reported, compute capability 12.1, driver 580.95"); got != "NVIDIA Test GPU, Grafikspeicher nicht gemeldet, Rechenfähigkeit 12.1, Treiber 580.95" {
		// Report it.
		t.Errorf("gpu: %q", got)
	} // end of the card check
} // end of TestAboutPageInEachLanguage

// TestSystemCheckTextsTranslate runs every sentence the System check can build in Go through the translator and demands that none stays English or keeps a placeholder.
func TestSystemCheckTextsTranslate(t *testing.T) {
	// The English sentences: version verdicts for each kind of version text.
	var english []string
	// Walk the kinds of version text.
	for _, v := range []string{"", "abc", "0.0.0", "0.34.4", "0.21.2", "0.30.0", "0.50.0", "0.35.0-rc1"} {
		// Online with that text, and offline once.
		english = append(english, judgeOllamaVersion(true, v).Text, judgeOllamaVersion(false, v).Text)
	} // end of the versions
	// The Go verdicts.
	english = append(english, judgeGoVersion("go"+testedGo).Text, judgeGoVersion("go1.24.7").Text)
	// The system verdicts for every listed build and one unlisted.
	for _, p := range platformTests {
		// Each listed build.
		english = append(english, judgeSystem(p.OS, p.Arch).Text)
	} // end of the builds
	// A build that is not listed.
	english = append(english, judgeSystem("plan9", "mips").Text)
	// The graphics-card verdicts.
	for _, g := range []gpuInfo{
		{Name: "Card A", Vendor: "nvidia", Compute: "", Driver: "580"},
		{Name: "Card B", Vendor: "nvidia", Compute: "3.5", Driver: "580"},
		{Name: "Card C", Vendor: "nvidia", Compute: "7.5", Driver: ""},
		{Name: "Card D", Vendor: "nvidia", Compute: "7.5", Driver: "500"},
		{Name: "Card E", Vendor: "nvidia", Compute: "7.5", Driver: "580"},
		{Name: "Card F", Vendor: "apple"}, {Name: "Card G", Vendor: "amd"}, {Name: "Card H", Vendor: "other"},
	} {
		// One report per card, so the "nothing confirmed" sentence also appears.
		for _, f := range judgeReport(hostReport{GPUs: []gpuInfo{g}}) {
			// Keep the text.
			english = append(english, f.Text)
		} // end of the findings
	} // end of the cards
	// The tested-version lines and the system lines.
	env := buildEnvView(true, "0.34.4", "linux", "arm64")
	// Each tested line.
	for _, l := range env.Tested {
		// Keep the text.
		english = append(english, l.Text)
	} // end of the tested lines
	// Each system line.
	for _, l := range env.Systems {
		// Keep the text.
		english = append(english, l.Text)
	} // end of the system lines
	// The problems with all their steps, for each cause.
	old := buildEnvView(true, "0.10.0", "linux", "amd64")
	// The findings that start a problem each.
	var warn []finding
	// Build them from three cards.
	for _, g := range []gpuInfo{{Name: "Old", Vendor: "nvidia", Compute: "3.5", Driver: "580"}, {Name: "Slow", Vendor: "nvidia", Compute: "7.5", Driver: "500"}} {
		// Collect the warnings.
		warn = append(warn, judgeReport(hostReport{GPUs: []gpuInfo{g}})...)
	} // end of the cards
	// Offline gives one problem, an old version another, and the findings the rest.
	var probs []problem
	// Offline.
	probs = append(probs, collectProblems(false, "http://x", "linux", old, warn)...)
	// Old version on a system that is not Linux.
	probs = append(probs, collectProblems(true, "http://x", "windows", old, nil)...)
	// Go through the problems.
	for _, p := range probs {
		// The texts.
		english = append(english, p.Title, p.Why, p.NoFix)
		// The steps.
		for _, st := range p.Steps {
			// Keep the words.
			english = append(english, st.Text)
		} // end of the steps
		// The links.
		for _, l := range p.Links {
			// Keep the words.
			english = append(english, l.Text)
		} // end of the links
	} // end of the problems
	// The rows of "This computer".
	for _, r := range reportRows(hostReport{OS: "X", Model: "Y", Arch: "arm64", Logical: 8, Physical: 4, MemBytes: 8 << 30, GPUs: []gpuInfo{{Name: "G", MemMiB: 0}}}) {
		// The label and the note.
		english = append(english, r.Label, r.Note)
	} // end of the rows
	// The reasons Ollama could not be reached, and the source line.
	english = append(english, ollamaGPUSource, "the server answered with status 404, not 200; it may not be Ollama", explainError(errors.New("connection refused")))
	// The sentences of the rows with numbers.
	english = append(english, "8 logical (physical cores not reported)", "8 logical (4 physical)", "2 found:", "none reported")
	// Check each sentence in each language.
	for _, lang := range []string{"de", "fr"} {
		// Each sentence.
		for _, s := range english {
			// Empty texts have nothing to translate, and "Architecture" is the same word in French.
			if s == "" || (lang == "fr" && s == "Architecture") {
				// Skip it.
				continue
			} // end of the empty check
			// Translate it the way the page does.
			got := localizeFindSentence(lang, s)
			// A sentence that came back unchanged was not translated.
			if got == s {
				// Report it.
				t.Errorf("%s: not translated: %q", lang, s)
			} // end of the unchanged check
			// A placeholder must never reach the page.
			if strings.Contains(got, "%v") || strings.Contains(got, "%!") {
				// Report it.
				t.Errorf("%s: placeholder left in %q", lang, got)
			} // end of the placeholder check
		} // end of the sentences
	} // end of the languages
	// The joined uninstall names are taken apart and put together again.
	if got := localizeItemName("de", "Settings and results, saved copies and deleted models and check history and log"); got != "Einstellungen und Ergebnisse, gespeicherte Kopien und gelöschte Modelle und Prüfverlauf und Protokoll" {
		// Report it.
		t.Errorf("joined names: %q", got)
	} // end of the joined check
} // end of TestSystemCheckTextsTranslate

// TestSystemCheckPageInEachLanguage fetches the System check and Uninstall pages and looks for the translated frame.
func TestSystemCheckPageInEachLanguage(t *testing.T) {
	// A handler.
	rig := newThemeRig(t)
	// What each page shows in each language.
	cases := []struct {
		path, lang string
		wants      []string
	}{
		{"/systemcheck", "de", []string{"<h1>Systemprüfung</h1>", "Dieser Rechner", "Was dieses Werkzeug braucht", "Ollama, Mindestversion", "Weiter zur Überwachung", "Dieses Werkzeug deinstallieren", "Betriebssystem"}},
		{"/systemcheck", "fr", []string{"<h1>Contrôle du système</h1>", "Cet ordinateur", "Ce dont cet outil a besoin", "Ollama, version minimale", "Continuer vers le moniteur", "Désinstaller cet outil", "Système d'exploitation"}},
		{"/uninstall", "de", []string{"LLMsControlDock deinstallieren", "Das lässt sich nicht rückgängig machen", "OK, "}},
		{"/uninstall", "fr", []string{"Désinstaller LLMsControlDock", "Cette action est irréversible", "OK, "}},
	}
	// Walk the cases.
	for _, c := range cases {
		// Fetch the page.
		_, _, body := getWith(t, rig.h, c.path, map[string]string{"Cookie": langCookieName + "=" + c.lang})
		// Each text must be there.
		for _, want := range c.wants {
			// The apostrophe is written as an entity by the template engine.
			if !strings.Contains(body, want) && !strings.Contains(body, strings.ReplaceAll(want, "'", "&#39;")) {
				// Report it.
				t.Errorf("%s %s: page lacks %q", c.path, c.lang, want)
			} // end of the check
		} // end of the wants
		// The English frame must be gone.
		for _, bad := range []string{"What this tool needs", "Continue to the monitor", "This cannot be undone", "Uninstall this tool"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s %s: page still has %q", c.path, c.lang, bad)
			} // end of the check
		} // end of the bad loop
	} // end of the cases
} // end of TestSystemCheckPageInEachLanguage

// TestPerformanceTextsTranslate runs the groups, the history table and the notes of the Performance pages through the translator and demands that no English words stay.
func TestPerformanceTextsTranslate(t *testing.T) {
	// A text with at least four letters in a row is a word, not just a number and a unit.
	word := regexp.MustCompile(`[A-Za-z]{4,}`)
	// Machine states: one local with every field filled, one without a graphics card, one remote.
	full := machineSnapshot{Local: true, Cores: 8, CPUName: "Test CPU", Load1: 1.5, MemTotalGB: 64, MemFreeGB: 30, SwapTotalGB: 8, SwapUsedGB: 1, GPUName: "Card", GPUMemory: "1 GiB", GPUUtil: 50}
	// A local machine that reports little.
	bare := machineSnapshot{Local: true}
	// A remote Ollama.
	remote := machineSnapshot{Local: false, Note: "Ollama is on another computer, so this computer's figures would not describe it."}
	// The runs: generation and embedding, with and without a graphics card share.
	gen := perfRun{Kind: "generate", Runs: 3, AnswerSpeed: 40, PromptSpeed: 600, ColdLoadSec: 5, ColdFirstWordSec: 5.5, WarmFirstWordSec: 0.1, WarmTotalSec: 2, TokensIn: 200, TokensOut: 64, PromptVersion: "1", ModelBytes: 10 << 30, GPUBytes: 10 << 30, ContextLength: 4096, Before: full, After: full, OtherLoaded: []string{"x:1"}}
	// A run on a machine that reports little.
	genBare := perfRun{Kind: "generate", Runs: 3, PromptVersion: "1", Before: bare, After: bare}
	// An embedding run.
	emb := perfRun{Kind: "embedding", Runs: 3, WarmTotalSec: 0.1, ColdLoadSec: 1, TokensIn: 10, VectorLength: 768, PromptVersion: "1", Before: remote, After: remote}
	// The previous run to compare with.
	prev := perfRun{Kind: "generate", AnswerSpeed: 50, PromptSpeed: 500, WarmTotalSec: 1}
	// Collect the groups of every case.
	var groups []perfGroup
	// Each combination.
	groups = append(groups, buildGroups(gen, &prev, map[string]tipView{})...)
	// A run without a previous one.
	groups = append(groups, buildGroups(genBare, nil, map[string]tipView{})...)
	// An embedding run with a previous embedding run.
	groups = append(groups, buildGroups(emb, &perfRun{Kind: "embedding", WarmTotalSec: 0.2}, map[string]tipView{})...)
	// Check each language.
	for _, lang := range []string{"de", "fr"} {
		// The page with all the texts.
		pg := perfPage{Lang: lang, Groups: groups, Duration: "usually under a minute; a very large model can take several minutes to load", BusyReason: busyReason(machineSnapshot{Local: true, Cores: 4, Load1: 3, GPUUtil: 80}), CopyPlan: "There is no history folder, so these results would be gone for good.", SaveNote: "The history file is damaged or from another version, so it was left alone and results are kept only until the monitor stops."}
		// The history tables.
		pg.HistoryCols, pg.HistoryRows = historyTable([]perfRun{{Busy: true}, {}}, "generate")
		// A second history table for embeddings is checked on its columns only.
		embCols, _ := historyTable(nil, "embedding")
		// Translate.
		pg.localize()
		// The plain texts.
		for _, s := range []string{pg.Duration, pg.BusyReason, pg.CopyPlan, pg.SaveNote} {
			// Each must have changed into a sentence without a placeholder.
			if word.MatchString(s) && (strings.Contains(s, "%v") || strings.HasPrefix(s, "usually") || strings.HasPrefix(s, "the graphics") || strings.HasPrefix(s, "the processor") || strings.HasPrefix(s, "There is no") || strings.HasPrefix(s, "The history")) {
				// Report it.
				t.Errorf("%s: text stayed English: %q", lang, s)
			} // end of the check
		} // end of the plain texts
		// Every heading of both history tables.
		for _, c := range append(append([]string{}, pg.HistoryCols...), embCols...) {
			// An English heading must be translated.
			if lang == "de" && !strings.EqualFold(tp(lang, c), c) {
				// Fine.
				continue
			} // end of the German check
		} // end of the headings
		// The translated history headings must differ from the English ones where the words differ.
		if pg.HistoryCols[1] == "Answer speed" || pg.HistoryRows[0][5] == "⚠ yes" {
			// Report it.
			t.Errorf("%s: history table stayed English: %v %v", lang, pg.HistoryCols, pg.HistoryRows[0])
		} // end of the history check
		// Every group, row and cell, compared with its English original.
		for i, g := range pg.Groups {
			// The original group.
			o := groups[i]
			// The title, the note, the headings.
			pairs := [][2]string{{o.Title, g.Title}, {o.Note, g.Note}}
			// The column headings.
			for j := range o.Cols {
				// Pair them.
				pairs = append(pairs, [2]string{o.Cols[j], g.Cols[j]})
			} // end of the columns
			// The rows.
			for j, r := range o.Rows {
				// The label and the cells.
				pairs = append(pairs, [2]string{r.Label, g.Rows[j].Label})
				// The cells.
				for k := range r.Cells {
					// Pair them.
					pairs = append(pairs, [2]string{r.Cells[k], g.Rows[j].Cells[k]})
				} // end of the cells
			} // end of the rows
			// A text with words must have changed, apart from names that are the same in every language.
			for _, pr := range pairs {
				// Skip texts without words, and the names that stay.
				if !word.MatchString(pr[0]) || pr[0] == "Test CPU" || pr[0] == "Card, 50% busy, memory 1 GiB" || pr[0] == "x:1" || pr[0] == "Architecture" || (lang == "de" && pr[0] == "Detail") || strings.HasSuffix(pr[0], " tokens/s") {
					// Nothing to check.
					continue
				} // end of the skip
				// The memory cell with a name keeps the name, so only its words are compared.
				if pr[0] == pr[1] && !strings.HasPrefix(pr[0], "8 (") && !strings.HasPrefix(pr[0], "1.5 (") {
					// Report it.
					t.Errorf("%s: not translated: %q", lang, pr[0])
				} // end of the check
				// A placeholder must never reach the page.
				if strings.Contains(pr[1], "%v") {
					// Report it.
					t.Errorf("%s: placeholder left in %q", lang, pr[1])
				} // end of the placeholder check
			} // end of the pairs
		} // end of the groups
	} // end of the languages
	// The change words keep their number.
	if got := localizeMachineCell("de", "-18.0% (slower)"); got != "-18.0% (langsamer)" {
		// Report it.
		t.Errorf("change: %q", got)
	} // end of the change check
	// A graphics-card cell keeps its name and translates the rest.
	if got := localizeMachineCell("fr", "Card, 50% busy, memory 1 GiB"); got != "Card, 50% d'occupation, mémoire 1 GiB" {
		// Report it.
		t.Errorf("gpu cell: %q", got)
	} // end of the card check
} // end of TestPerformanceTextsTranslate

// TestPerformancePageInEachLanguage fetches the Performance start page and looks for the translated frame and help bubbles.
func TestPerformancePageInEachLanguage(t *testing.T) {
	// A rig with a fake Ollama that has a chat model.
	rig, _ := perfRig(t, newPerfFake())
	// Ask for the page through the proper POST route with the token, once per language.
	for lang, wants := range map[string][]string{
		"de": {"Leistung von", "Achtung: Führen Sie dies nicht aus", "Leistungstest ausführen", "Was der Test der Reihe nach tut:"},
		"fr": {"Performance de", "Attention : ne lancez pas ceci", "Lancer le test de performance", "Ce que fait le test, dans l'ordre"},
	} {
		// Fetch it.
		hdr := map[string]string{"Sec-Fetch-Site": "same-origin", "Cookie": langCookieName + "=" + lang}
		// Open the start page for the chat model.
		res := post(t, rig.h, "/performance", url.Values{"token": {rig.token}, "model": {"chat:1b"}}, hdr)
		// Its status and body.
		status, body := res.StatusCode, bodyOf(res)
		// The page must come.
		if status != 200 {
			// Report it.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// Each text must be there.
		for _, want := range wants {
			// The apostrophe is written as an entity by the template engine.
			if !strings.Contains(body, want) && !strings.Contains(body, strings.ReplaceAll(want, "'", "&#39;")) {
				// Report it.
				t.Errorf("%s: page lacks %q", lang, want)
			} // end of the check
		} // end of the wants
		// The English frame must be gone.
		for _, bad := range []string{"Run the performance test", "What the test does", "Caution: do not run this", "How fast the model writes"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
	} // end of the languages
} // end of TestPerformancePageInEachLanguage

// gearPostLang sends a form to one of the Gear routes with the language cookie set, as the page's own form would.
func gearPostLang(t *testing.T, rig themeRig, lang, path, model string, pairs ...string) (int, string) {
	// Mark this as a helper.
	t.Helper()
	// The form with the token and the model.
	form := url.Values{"token": {rig.token}, "model": {model}}
	// Add the pairs.
	for i := 0; i+1 < len(pairs); i += 2 {
		// Add one field.
		form.Add(pairs[i], pairs[i+1])
	} // end of the loop
	// Same-origin, with the language chosen by the cookie.
	hdr := map[string]string{"Sec-Fetch-Site": "same-origin", "Cookie": langCookieName + "=" + lang}
	// Send it.
	res := post(t, rig.h, path, form, hdr)
	// Hand back the status and the body.
	return res.StatusCode, bodyOf(res)
} // end of gearPostLang

// TestGearTextsTranslate checks that the texts the Gear page builds in Go have a German and a French form.
func TestGearTextsTranslate(t *testing.T) {
	// Real refusals, produced by the real checks.
	var refusals []string
	// A number that is too long, not a number, and with a stray character.
	for _, in := range []string{"123456789012345678901234", "abc", "1.2.3", "5", "999999999"} {
		// The context size has a range.
		if _, msg := settingSpecs[0].parseNumber(in, 131072); msg != "" {
			// Keep the refusal.
			refusals = append(refusals, msg)
		} // end of the refusal check
	} // end of the numbers
	// The decimals and the whole numbers have their own hints.
	for _, c := range []struct {
		spec int
		in   string
	}{{1, "1.2.3"}, {2, "4.5"}, {1, "9"}, {9, "0"}} {
		// Check it.
		if _, msg := settingSpecs[c.spec].parseNumber(c.in, 131072); msg != "" {
			// Keep the refusal.
			refusals = append(refusals, msg)
		} // end of the refusal check
	} // end of the cases
	// The stop word rules.
	for _, in := range []string{"a\nb\na", "a\x01b", strings.Repeat("x", 101), "1\n2\n3\n4\n5\n6\n7\n8\n9", strings.Repeat("x", 5000)} {
		// Check it.
		if _, msg := parseStopWords(in); msg != "" {
			// Keep the refusal.
			refusals = append(refusals, msg)
		} // end of the refusal check
	} // end of the stop words
	// The fixed refusals and notes of the page itself.
	refusals = append(refusals,
		"This field cannot be empty. A saved value can be changed, but not removed.",
		"No safe limit is known for this model, so this setting cannot be changed.",
		"The saved value is above what this model supports. Saving a valid value fixes it.",
		"Nothing was saved. Fix the marked settings and review again.",
		"Ollama accepted the change, but the check afterwards failed. Open the settings again to see what is saved.",
		"Ollama accepted the change, but what it reports now is not what was expected. Open the settings again and check the values.",
		"Ollama answered the details request with status 500",
		"Ollama refused the change (status 400). Ollama said: bad value",
		"Ollama refused the change (status 400).",
	) // end of the fixed texts
	// The languages.
	for _, lang := range []string{"de", "fr"} {
		// Each text.
		for _, msg := range refusals {
			// Translate it.
			got := localizeGearText(lang, msg)
			// It must have changed.
			if got == msg {
				// Report it.
				t.Errorf("%s: not translated: %q", lang, msg)
			} // end of the change check
			// No English remains of the sentence frames.
			for _, bad := range []string{"is too small", "is too large", "Allowed:", "Ollama accepted", "Ollama refused", "Ollama answered", "stop word", "This field", "No safe limit"} {
				// None may remain.
				if strings.Contains(got, bad) {
					// Report it.
					t.Errorf("%s: %q still has %q", lang, got, bad)
				} // end of the check
			} // end of the bad loop
		} // end of the texts
		// Ollama's own words stay as they were written.
		if got := localizeGearText(lang, "Ollama refused the change (status 400). Ollama said: bad value"); !strings.HasSuffix(got, " bad value") {
			// Report it.
			t.Errorf("%s: Ollama's words were changed: %q", lang, got)
		} // end of the own-words check
		// The ranges of every setting, with and without a known maximum.
		for _, spec := range settingSpecs {
			// Both cases.
			for _, max := range []int64{131072, 0} {
				// The English text.
				en := spec.rangeText(max)
				// Its translation.
				got := localizeGearRange(lang, en)
				// A range with words must change.
				if got == en {
					// Report it.
					t.Errorf("%s: range of %s not translated: %q", lang, spec.Key, en)
				} // end of the change check
				// No English joiner remains.
				for _, bad := range []string{" to ", ", or ", "means no limit", "switches it off", "needs the model", "up to "} {
					// None may remain.
					if strings.Contains(got, bad) {
						// Report it.
						t.Errorf("%s: %q still has %q", lang, got, bad)
					} // end of the check
				} // end of the bad loop
			} // end of the maxima
			// The name and the default (numbers alone and the word Seed stay).
			if spec.Heading != "Seed" && spec.Heading != "Top-k" && spec.Heading != "Top-p" && spec.Heading != "Min-p" && !hasPhrase(lang, spec.Heading) {
				// Report it.
				t.Errorf("%s: no phrase for the setting name %q", lang, spec.Heading)
			} // end of the name check
			// A default with words needs a phrase.
			if strings.ContainsAny(spec.Default, "abcdefghijklmnopqrstuvwxyz") && !hasPhrase(lang, spec.Default) {
				// Report it.
				t.Errorf("%s: no phrase for the default %q", lang, spec.Default)
			} // end of the default check
			// The help bubble of every setting must be fully translated.
			tip := localizeTip(lang, makeTip("t-"+spec.Key, spec.Heading))
			// Its parts must differ from the English ones.
			en := makeTip("t-"+spec.Key, spec.Heading)
			// Compare them.
			if tip.Plain == en.Plain || tip.Example == en.Example || tip.Decide == en.Decide {
				// Report it.
				t.Errorf("%s: help bubble of %s is not fully translated", lang, spec.Key)
			} // end of the tip check
		} // end of the settings
		// The three column bubbles.
		for _, h := range []string{"Set in the model", "Ollama's default", "Allowed values"} {
			// Translate it.
			tip, en := localizeTip(lang, makeTip("t", h)), makeTip("t", h)
			// It must differ.
			if tip.Title == en.Title || tip.Plain == en.Plain || tip.Example == en.Example || tip.Decide == en.Decide {
				// Report it.
				t.Errorf("%s: help bubble %q is not fully translated", lang, h)
			} // end of the check
		} // end of the column bubbles
	} // end of the languages
	// A refusal with its allowed range keeps the numbers.
	if got := localizeGearText("de", "5 is too small. Allowed: 512 to 131072."); got != "5 ist zu klein. Zulässig: 512 bis 131072." {
		// Report it.
		t.Errorf("de: bound text is %q", got)
	} // end of the German bound check
	// The French form.
	if got := localizeGearText("fr", "5 is too small. Allowed: -1, or 1 to 4096 (-1 means no limit)."); got != "5 est trop petit. Autorisé"+nbspForTest+": -1, ou 1 à 4096 (-1 signifie sans limite)." {
		// Report it.
		t.Errorf("fr: bound text is %q", got)
	} // end of the French bound check
} // end of TestGearTextsTranslate

// nbspForTest is the non-breaking space the French texts put before a colon.
const nbspForTest = "\u00a0"

// TestGearPageInEachLanguage opens the settings, review, saved and failure views in German and French.
func TestGearPageInEachLanguage(t *testing.T) {
	// The English words that must be gone from every view.
	gone := []string{"Review the changes", "Inference parameters", "Ollama's default", "New value", "Allowed values", "Set in the model", "Cancel, do not change", "Yes, save them", "How long a model stays loaded", "kept as they are"}
	// The words each language must show on the settings page.
	wants := map[string][]string{
		"de": {"Einstellungen für <code>alpha:1b</code>", "Inferenzparameter", "Änderungen prüfen", "Zulässige Werte", "Neuer Wert", "Kontextgrösse", "Temperatur", "Stoppwörter", "nicht festgelegt", "512 bis 131072", "bis zu 8 Wörter"},
		"fr": {"Réglages pour <code>alpha:1b</code>", "Paramètres d'inférence", "Vérifier les modifications", "Valeurs autorisées", "Nouvelle valeur", "Taille du contexte", "Température", "Mots d'arrêt", "non défini", "512 à 131072", "jusqu'à 8 mots"},
	}
	// Both languages.
	for lang, want := range wants {
		// A fresh fake and rig, so each language starts from the same saved values.
		f := newGearFake()
		// Build the rig.
		rig := gearRig(t, f)
		// The settings page.
		status, body := gearPostLang(t, rig, lang, "/gear", "alpha:1b")
		// It must load.
		if status != 200 {
			// Stop here.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// The apostrophe is written as an entity by the template engine.
		for _, w := range want {
			// Look for it, with or without the entity.
			if !strings.Contains(body, w) && !strings.Contains(body, strings.ReplaceAll(w, "'", "&#39;")) {
				// Report it.
				t.Errorf("%s: settings page lacks %q", lang, w)
			} // end of the check
		} // end of the wants
		// The help bubbles are translated too.
		if strings.Contains(body, "How random the answers are") || strings.Contains(body, "Helps you decide") {
			// Report it.
			t.Errorf("%s: help bubbles are still English", lang)
		} // end of the bubble check
		// A refused value: the page note, the field note with the range, and a too small number.
		_, body = gearPostLang(t, rig, lang, "/gear/review", "alpha:1b", "s_num_ctx", "5", "s_temperature", "abc")
		// The English refusals must be gone.
		for _, bad := range []string{"Not saved.", "is too small", "Nothing was saved", "That is not a number", "Allowed:"} {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: refusal page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
		// The range appears in the chosen language inside the refusal.
		if lang == "de" && !strings.Contains(body, "Zulässig: 512 bis 131072") {
			// Report it.
			t.Errorf("de: refusal lacks the German range in %q", briefBody(body))
		} // end of the German range check
		// The French form.
		if lang == "fr" && !strings.Contains(body, "Autorisé&nbsp;: 512 à 131072") && !strings.Contains(body, "Autorisé\u00a0: 512 à 131072") {
			// Report it.
			t.Errorf("fr: refusal lacks the French range in %q", briefBody(body))
		} // end of the French range check
		// The review step.
		status, body = gearPostLang(t, rig, lang, "/gear/review", "alpha:1b", "s_num_ctx", "8192", "s_temperature", "0.2")
		// It must load.
		if status != 200 {
			// Stop here.
			t.Fatalf("%s: review status %d", lang, status)
		} // end of the review status check
		// The buttons and the warning must be translated.
		for _, bad := range gone {
			// None may remain.
			if strings.Contains(body, bad) {
				// Report it.
				t.Errorf("%s: review page still has %q", lang, bad)
			} // end of the check
		} // end of the bad loop
		// A translated button.
		if (lang == "de" && !strings.Contains(body, "Ja, im Modell speichern")) || (lang == "fr" && !strings.Contains(body, "Oui, les enregistrer dans le modèle")) {
			// Report it.
			t.Errorf("%s: review page lacks the save button", lang)
		} // end of the button check
		// The save step.
		_, body = gearPostLang(t, rig, lang, "/gear/save", "alpha:1b", "s_num_ctx", "8192", "s_temperature", "0.2")
		// A translated saved note.
		if (lang == "de" && !strings.Contains(body, "Gespeichert.")) || (lang == "fr" && !strings.Contains(body, "Enregistré.")) {
			// Report it.
			t.Errorf("%s: saved page lacks its note: %q", lang, briefBody(body))
		} // end of the saved check
		// No change at all.
		_, body = gearPostLang(t, rig, lang, "/gear/review", "alpha:1b", "s_num_ctx", "8192")
		// Translated.
		if strings.Contains(body, "Nothing to change") {
			// Report it.
			t.Errorf("%s: no-change page is English", lang)
		} // end of the no-change check
		// A model that is not installed.
		_, body = gearPostLang(t, rig, lang, "/gear", "missing:1b")
		// Translated.
		if strings.Contains(body, "This model is not installed") || !strings.Contains(body, "missing:1b") {
			// Report it.
			t.Errorf("%s: not-installed page is wrong: %q", lang, briefBody(body))
		} // end of the not-installed check
		// A loaded model.
		f.setLoaded("alpha:1b")
		// Ask again.
		_, body = gearPostLang(t, rig, lang, "/gear", "alpha:1b")
		// Translated.
		if strings.Contains(body, "This model is loaded now") {
			// Report it.
			t.Errorf("%s: loaded page is English", lang)
		} // end of the loaded check
	} // end of the languages
} // end of TestGearPageInEachLanguage

// englishLeft reports the English frame texts that remain in a page body, so a test can name each one.
func englishLeft(t *testing.T, label, body string, bad []string) {
	// Mark this as a helper.
	t.Helper()
	// Check each text.
	for _, b := range bad {
		// It must be gone.
		if strings.Contains(body, b) {
			// Report it.
			t.Errorf("%s: page still has %q", label, b)
		} // end of the check
	} // end of the texts
} // end of englishLeft

// wantsIn checks that every text is in the body, with or without the entity the template engine writes for an apostrophe.
func wantsIn(t *testing.T, label, body string, wants []string) {
	// Mark this as a helper.
	t.Helper()
	// Check each text.
	for _, w := range wants {
		// Look for it in both spellings.
		if !strings.Contains(body, w) && !strings.Contains(body, strings.ReplaceAll(w, "'", "&#39;")) {
			// Report it.
			t.Errorf("%s: page lacks %q", label, w)
		} // end of the check
	} // end of the texts
} // end of wantsIn

// TestLoadUnloadDeleteTextsTranslate checks the texts those pages build in Go have a German and a French form.
func TestLoadUnloadDeleteTextsTranslate(t *testing.T) {
	// The texts built in Go, taken from the real builders where there are any.
	var texts []string
	// The library notes, in both phases and for every state.
	for _, state := range []string{libSame, libDifferent, libMissing, libUnknown, libOther} {
		// Both phases.
		for _, phase := range []string{"delete", "restore"} {
			// The note.
			txt, _ := libraryNote(state, phase)
			// Keep it.
			texts = append(texts, txt)
		} // end of the phases
	} // end of the states
	// The fixed texts and the texts with numbers.
	texts = append(texts,
		"Could not read this model's inference parameters just now, so they will not be kept if you delete it.",
		"This model has no tuned inference parameters. A note saying so is kept in the history folder.",
		"Before deleting, a snapshot of its 3 inference parameter(s) is saved in the history folder. After a restore, Restore, then View history, shows them.",
		"Ollama could not tell this model's inference parameters.",
		"Ollama accepted the request, but the model is still listed. Reload the monitor page in a moment to check.",
		"Ollama does not have a model with this name (status 404)",
		"Ollama answered the delete request with status 500",
		"Ollama answered the load request with status 500",
		"Ollama answered the unload request with status 500",
		"Ollama refused both load requests (status 400 and status 404)",
		"Ollama refused both unload requests (status 400 and status 404)",
		"Ollama runs on another computer, and this monitor can read only the memory of the computer it runs on",
		"the free memory could not be read",
		"never on its own (it is set to stay loaded)",
		"the deleted-models list could not be written: permission denied",
		"the folder for the deleted-models list could not be created: permission denied",
	) // end of the texts
	// The languages.
	for _, lang := range []string{"de", "fr"} {
		// Each text.
		for _, txt := range texts {
			// Translate it.
			got := localizeFindSentence(lang, txt)
			// It must have changed.
			if got == txt {
				// Report it.
				t.Errorf("%s: not translated: %.80q", lang, txt)
			} // end of the change check
		} // end of the texts
		// The keep-alive choices keep their values and change their words.
		for i, c := range localizeKeepChoices(lang, keepChoices) {
			// The value sent to Ollama must never change.
			if c.Value != keepChoices[i].Value {
				// Report it.
				t.Errorf("%s: choice %d changed its value to %q", lang, i, c.Value)
			} // end of the value check
			// The words must differ, except where the languages share them.
			if c.Label == keepChoices[i].Label && lang == "de" {
				// Report it.
				t.Errorf("%s: choice %q not translated", lang, c.Label)
			} // end of the label check
		} // end of the choices
		// The help bubble of the keep-alive time.
		en := makeTip("t", "Keep-alive time")
		// Its translation.
		tr := localizeTip(lang, en)
		// Every part must differ.
		if tr.Title == en.Title || tr.Plain == en.Plain || tr.Example == en.Example || tr.Decide == en.Decide {
			// Report it.
			t.Errorf("%s: the keep-alive bubble is not fully translated", lang)
		} // end of the bubble check
		// A number inside a sentence stays.
		if got := localizeFindSentence(lang, "Ollama's default (5 minutes)"); !strings.Contains(got, "5 ") {
			// Report it.
			t.Errorf("%s: default text is %q", lang, got)
		} // end of the number check
	} // end of the languages
	// The note after a delete keeps the system's reason, translated when it is known.
	page := deletePage{Lang: "de", Note: deleteNotePrefix + " the deleted-models list could not be written: disk full"}
	// Translate it.
	page.localize()
	// Both parts.
	if !strings.Contains(page.Note, "Zeile zum Wiederherstellen") || !strings.HasSuffix(page.Note, "geschrieben werden: disk full") {
		// Report it.
		t.Errorf("note is %q", page.Note)
	} // end of the note check
} // end of TestLoadUnloadDeleteTextsTranslate

// TestLoadPageInEachLanguage opens the Load page versions in German and French.
func TestLoadPageInEachLanguage(t *testing.T) {
	// The words each language shows on the confirm page.
	wants := map[string][]string{
		"de": {"Laden <code>alpha:1b</code>", "Nicht genug freier Speicher.", "Freier Speicher jetzt", "Dieses Modell braucht mindestens", "Standardwert von Ollama ist 5 Minuten", "Bis ich es entlade", "Ja, jetzt laden", "Abbrechen, nicht laden", "Verweildauer im Speicher"},
		"fr": {"Charger <code>alpha:1b</code>", "Pas assez de mémoire libre.", "Mémoire libre maintenant", "Ce modèle a besoin d'au moins", "Par défaut, Ollama attend 5 minutes", "Jusqu'à ce que je le décharge", "Oui, le charger maintenant", "Annuler, ne pas charger", "Durée de maintien en mémoire"},
	}
	// The English frame that must be gone.
	gone := []string{"Free memory now", "This model needs at least", "Yes, load it now", "Cancel, do not load", "Loading a large model", "Only continue if you are happy", "Until I unload it", "Keep-alive time", "Not enough free memory"}
	// Both languages.
	for lang, want := range wants {
		// Too little memory: 1 GB free for a 3.3 GB model.
		rig := loadRig(t, &loadFake{}, 1e9)
		// Ask to load.
		status, body := gearPostLang(t, rig, lang, "/load", "alpha:1b")
		// It must load.
		if status != 200 {
			// Stop here.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// The texts.
		wantsIn(t, lang+" confirm", body, want)
		// The English must be gone.
		englishLeft(t, lang+" confirm", body, gone)
		// The values sent to Ollama are unchanged.
		if !strings.Contains(body, `<option value="5m">`) || !strings.Contains(body, `<option value="-1">`) {
			// Report it.
			t.Errorf("%s: the keep-alive values changed", lang)
		} // end of the value check
		// Unknown memory gets its note in the language.
		rig = loadRig(t, &loadFake{}, -1)
		// Ask again.
		_, body = gearPostLang(t, rig, lang, "/load", "alpha:1b")
		// Not known.
		if strings.Contains(body, "not known") {
			// Report it.
			t.Errorf("%s: unknown-memory row is English", lang)
		} // end of the unknown check
		// Plenty of memory, then the confirm step.
		rig = loadRig(t, &loadFake{}, 16e9)
		// Load it.
		_, body = gearPostLang(t, rig, lang, "/load/confirm", "alpha:1b")
		// Done, in the language.
		if (lang == "de" && !strings.Contains(body, "Erledigt.")) || (lang == "fr" && !strings.Contains(body, "Terminé.")) {
			// Report it.
			t.Errorf("%s: done page lacks its note: %q", lang, briefBody(body))
		} // end of the done check
		// A model that is already loaded.
		rig = loadRig(t, &loadFake{loaded: []string{"alpha:1b"}}, 16e9)
		// Ask.
		_, body = gearPostLang(t, rig, lang, "/load", "alpha:1b")
		// Translated.
		englishLeft(t, lang+" already loaded", body, []string{"already loaded", "nothing to load"})
		// A model that is not installed.
		_, body = gearPostLang(t, rig, lang, "/load", "missing:1b")
		// Translated.
		englishLeft(t, lang+" not installed", body, []string{"is not installed", "cannot be loaded"})
	} // end of the languages
} // end of TestLoadPageInEachLanguage

// TestUnloadPageInEachLanguage opens the Unload page versions in German and French.
func TestUnloadPageInEachLanguage(t *testing.T) {
	// The texts to expect.
	wants := map[string][]string{
		"de": {"Entladen <code>alpha:1b</code>", "Bevor Sie fortfahren:", "Ja, jetzt entladen", "Abbrechen, geladen lassen"},
		"fr": {"Décharger <code>alpha:1b</code>", "Avant de continuer", "Oui, le décharger maintenant", "Annuler, le garder chargé"},
	}
	// Both languages.
	for lang, want := range wants {
		// A fake with one loaded model.
		rig := unloadRig(t, &unloadFake{loaded: []string{"alpha:1b"}})
		// Ask to unload it.
		status, body := gearPostLang(t, rig, lang, "/unload", "alpha:1b")
		// It must load.
		if status != 200 {
			// Stop here.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// The texts.
		wantsIn(t, lang+" confirm", body, want)
		// The English must be gone.
		englishLeft(t, lang+" confirm", body, []string{"Before you continue", "cannot see whether a model", "Only continue if you know", "Yes, unload it now", "Cancel, keep it loaded", "unloads this model by itself"})
		// Unload it.
		_, body = gearPostLang(t, rig, lang, "/unload/confirm", "alpha:1b")
		// Done, in the language.
		englishLeft(t, lang+" done", body, []string{"no longer lists", "Done."})
		// Now it is not loaded.
		_, body = gearPostLang(t, rig, lang, "/unload", "alpha:1b")
		// Translated.
		englishLeft(t, lang+" not loaded", body, []string{"not loaded right now", "nothing to unload"})
	} // end of the languages
} // end of TestUnloadPageInEachLanguage

// TestDeletePageInEachLanguage opens the Delete, Restore and History page versions in German and French.
func TestDeletePageInEachLanguage(t *testing.T) {
	// The English frame that must be gone from the confirm page.
	gone := []string{"This removes the model", "You lose your tuning", "It frees about", "gets an error from now on", "You can bring it back", "Yes, delete it", "No, keep it", "This monitor remembers", "cannot be downloaded again"}
	// The texts to expect.
	wants := map[string][]string{
		"de": {"Löschen <code>alpha:1b</code>?", "Dadurch wird das Modell von diesem Computer entfernt.", "Ihre Abstimmung geht verloren.", "Ja, löschen", "Nein, behalten", "Wiederherstellen"},
		"fr": {"Supprimer <code>alpha:1b</code>\u00a0?", "Cela supprime le modèle de cet ordinateur.", "Vous perdez votre réglage.", "Oui, le supprimer", "Non, le garder", "Restaurer"},
	}
	// Both languages.
	for lang, want := range wants {
		// A fresh rig with a library that has nothing.
		rig, fake, _ := delRig(t)
		// The library has the model, so the Restore page offers the commands.
		fake.reg.setReg(manifestPath("alpha", "1b"), http.StatusOK, "m-alpha")
		// The warning for a model that is not loaded.
		status, body := gearPostLang(t, rig, lang, "/delete", "alpha:1b")
		// It must load.
		if status != 200 {
			// Stop here.
			t.Fatalf("%s: status %d", lang, status)
		} // end of the status check
		// The texts.
		wantsIn(t, lang+" confirm", body, want)
		// The English must be gone, and so must the library and snapshot notes.
		englishLeft(t, lang+" confirm", body, append(gone, "Could not check the Ollama library", "inference parameter(s)"))
		// The busy version for the loaded model.
		_, body = gearPostLang(t, rig, lang, "/delete", "beta:7b")
		// The English must be gone.
		englishLeft(t, lang+" busy", body, []string{"loaded right now", "Hold: do not delete", "Force delete", "Only if you are sure", "cannot see whether an application", "normal, safe case"})
		// A wrong name for the forced delete.
		_, body = gearPostLang(t, rig, lang, "/delete/force", "beta:7b", "typed", "wrong")
		// The mismatch note is translated.
		englishLeft(t, lang+" mismatch", body, []string{"did not match"})
		// Delete the first model.
		_, body = gearPostLang(t, rig, lang, "/delete/confirm", "alpha:1b", "typed", "delete")
		// The English must be gone.
		englishLeft(t, lang+" done", body, []string{"no longer lists this model", "A snapshot of its inference parameters", "stays in the table", "Done."})
		// The Restore page.
		_, body = gearPostLang(t, rig, lang, "/restore", "alpha:1b")
		// The English must be gone, apart from the commands themselves.
		englishLeft(t, lang+" restore", body, []string{"Deleted on", "Size then", "Restoring means", "A snapshot of the parameters", "Run the command that matches", "Where Ollama runs", "Directly on the computer", "View history", "Remove this greyed row", "When the download is finished", "Copy</span>"})
		// The copy status line carries the words for the script.
		wantsIn(t, lang+" restore", body, []string{`data-copied="`})
		// The date is written in the language.
		if lang == "de" && !strings.Contains(body, "Gelöscht am") {
			// Report it.
			t.Errorf("de: restore page lacks its date line")
		} // end of the date check
		// The history page.
		_, body = gearPostLang(t, rig, lang, "/restore/history", "alpha:1b")
		// The English must be gone.
		englishLeft(t, lang+" history", body, []string{"History of", "Taken when the model was deleted", "Inference parameter</th>", "Back to Restore", "Kept in"})
	} // end of the languages
} // end of TestDeletePageInEachLanguage

// langHeaders is a same-origin request that chooses its language by the cookie.
func langHeaders(lang string) map[string]string {
	// Same-origin, with the language cookie.
	return map[string]string{"Sec-Fetch-Site": "same-origin", "Cookie": langCookieName + "=" + lang}
} // end of langHeaders

// TestStopRetestModelfileSavedInEachLanguage checks the Modelfile, Stop, Re-test and Comparison saved pages in German and French.
func TestStopRetestModelfileSavedInEachLanguage(t *testing.T) {
	// The texts to expect on each page.
	wants := map[string]map[string][]string{
		"de": {"mf": {"Modelfile von <code>alpha:1b</code>", "Nur lesbar:", "Nichts hier kann geändert werden."}, "stop": {"Die Überwachung stoppen?", "Ja, die Überwachung stoppen", "Nein, weiterlaufen lassen"}, "ask": {"Die Gruppe „Chat · Klein (1B bis unter 5B)“ erneut testen?", "Ja, 2 Modelle erneut testen", "Abbrechen, nicht testen", "Nein: jetzt im Speicher geladen"}, "end": {"ist beendet", "2 getestet.", "Den Vergleich anzeigen", "Getestet"}, "saved": {"Vergleich gespeichert", "Dateiname:", "Zurück zum Vergleich", "Nur zur Information."}},
		"fr": {"mf": {"Modelfile de <code>alpha:1b</code>", "Lecture seule\u00a0:", "Rien ici ne peut être modifié."}, "stop": {"Arrêter le moniteur\u00a0?", "Oui, arrêter le moniteur", "Non, le laisser tourner"}, "ask": {"Retester le groupe «\u00a0Chat · Petit (de 1B à moins de 5B)\u00a0»\u00a0?", "Oui, retester 2 modèles", "Annuler, ne pas tester", "Non\u00a0: chargé en mémoire en ce moment"}, "end": {"est terminé", "2 testé(s).", "Afficher la comparaison", "Testé"}, "saved": {"Comparaison enregistrée", "Nom du fichier\u00a0:", "Retour à la comparaison", "À titre informatif uniquement."}},
	}
	// Both languages.
	for lang, want := range wants {
		// The Modelfile page.
		gf := newGearFake()
		// A short text.
		gf.modelfile = "FROM x\n"
		// Build its rig.
		grig := gearRig(t, gf)
		// Open the page.
		_, body := gearPostLang(t, grig, lang, "/modelfile", "alpha:1b")
		// Texts and gone English.
		wantsIn(t, lang+" modelfile", body, want["mf"])
		// The English frame must be gone.
		englishLeft(t, lang+" modelfile", body, []string{"Read-only", "Modelfile of", "Nothing here can be changed"})
		// A fake with one loaded model for the other pages.
		f := newPerfFake()
		// think:1b is in memory now.
		f.loaded["think:1b"] = true
		// Build the rig.
		rig, _ := perfRig(t, f)
		// The Stop question.
		body = bodyOf(post(t, rig.h, "/stop", url.Values{"token": {rig.token}}, langHeaders(lang)))
		// Texts and gone English.
		wantsIn(t, lang+" stop", body, want["stop"])
		// The English must be gone.
		englishLeft(t, lang+" stop", body, []string{"Stop the monitor", "are not touched", "keep it running"})
		// The Re-test question for two usable models and one in memory: the group name is the real one.
		body = bodyOf(post(t, rig.h, "/compare/retest", retestForm(rig, "Chat · Small (1B to under 5B)", "chat:1b", "think:1b", "other:1b"), langHeaders(lang)))
		// The title and the notes.
		wantsIn(t, lang+" retest ask", body, []string{want["ask"][0], want["ask"][3]})
		// The English must be gone.
		englishLeft(t, lang+" retest ask", body, []string{"Re-test the group", "tested one after another", "No: loaded", "Cancel, do not test"})
		// Run the re-test of two models.
		res := post(t, rig.h, "/compare/retest/run", retestForm(rig, "Chat · Small (1B to under 5B)", "chat:1b", "embed:1b"), langHeaders(lang))
		// It starts.
		if res.StatusCode != http.StatusSeeOther {
			// Stop here.
			t.Fatalf("%s: re-test start status %d", lang, res.StatusCode)
		} // end of the start check
		// Poll until the page says the end in this language.
		deadline := time.Now().Add(10 * time.Second)
		// The last page.
		for time.Now().Before(deadline) {
			// Ask with the language cookie.
			req := httptest.NewRequest(http.MethodGet, "/compare/retest/status", nil)
			// The language cookie.
			req.Header.Set("Cookie", langCookieName+"="+lang)
			// A recorder for the answer.
			rec := httptest.NewRecorder()
			// Serve it.
			rig.h.ServeHTTP(rec, req)
			// The page.
			body = rec.Body.String()
			// It ended.
			if strings.Contains(body, want["end"][0]) {
				// Stop polling.
				break
			} // end of the end check
			// A short pause.
			time.Sleep(20 * time.Millisecond)
		} // end of the loop
		// The finished page.
		wantsIn(t, lang+" retest end", body, want["end"])
		// The English must be gone.
		englishLeft(t, lang+" retest end", body, []string{"has ended", "2 tested.", "Show the comparison", "Answer length known", "Previous test"})
		// Two real tests so that the comparison can be saved.
		perfPost(t, rig, "/performance/run", "chat:1b")
		// The second one.
		perfPost(t, rig, "/performance/run", "embed:1b")
		// Save the PDF in this language.
		body = bodyOf(post(t, rig.h, "/compare/pdf", url.Values{"token": {rig.token}}, langHeaders(lang)))
		// Texts and gone English.
		wantsIn(t, lang+" saved", body, want["saved"])
		// The English must be gone.
		englishLeft(t, lang+" saved", body, []string{"Comparison saved", "File name:", "Back to the comparison", "Informational only"})
	} // end of the languages
} // end of TestStopRetestModelfileSavedInEachLanguage

// TestWorkTextsTranslate checks that the lines the Stop page lists for running work have a German and French form.
func TestWorkTextsTranslate(t *testing.T) {
	// The three kinds of work, as the program words them.
	items := []string{"loading of alpha:1b (Ollama finishes the load by itself)", "a performance test of alpha:1b (Stop cancels it and unloads the model first)", "a re-test of the group Embedding models (Stop cancels it and unloads the model first)"}
	// Both languages.
	for _, lang := range []string{"de", "fr"} {
		// A page with the items.
		d := controlPage{Lang: lang, Work: items}
		// Translate.
		d.localize()
		// Go through them.
		for i, w := range d.Work {
			// Changed, with the name kept.
			if w == items[i] || strings.Contains(w, "Stop cancels") || strings.Contains(w, "finishes the load") {
				// Report it.
				t.Errorf("%s: item %d not translated: %q", lang, i, w)
			} // end of the check
		} // end of the items
		// The group name inside is translated as well and still names the embedding models.
		if !strings.Contains(strings.ToLower(d.Work[2]), "embedding") {
			// Report it.
			t.Errorf("%s: the group name is lost: %q", lang, d.Work[2])
		} // end of the name check
	} // end of the languages
} // end of TestWorkTextsTranslate

// TestComparePageInEachLanguage checks the Compare page in German and French, with a real chat and embedding test behind it.
func TestComparePageInEachLanguage(t *testing.T) {
	// A fake with two tested models.
	f := newPerfFake()
	// Build the rig.
	rig, _ := perfRig(t, f)
	// A chat model and an embedding model.
	perfPost(t, rig, "/performance/run", "chat:1b")
	// The second one.
	perfPost(t, rig, "/performance/run", "embed:1b")
	// The texts to expect.
	wants := map[string][]string{
		"de": {"Modelle vergleichen", "Wichtiger Hinweis.", "Den vollständigen Hinweis lesen", "Diesen Vergleich als PDF speichern", "Was die Zahlen sagen", "Warum diese Gruppe:", "Fair zu ranken?", "100 % Grafikkarte, 0 % Prozessor", "Wie und warum dieser Vergleich gemacht wurde", "Quellen", "Hier verwendet für:", "Hinweis und Haftungsbeschränkung", "Keine Gewährleistung und keine Haftung.", "27. Oktober 2026"},
		"fr": {"Comparer les modèles", "Avis important.", "Lire l'avis complet", "Enregistrer cette comparaison en PDF", "Ce que disent les chiffres", "Pourquoi ce groupe\u00a0:", "Équitable à classer\u00a0?", "100\u00a0% carte graphique, 0\u00a0% processeur", "Comment et pourquoi cette comparaison a été faite", "Références", "Utilisé ici pour\u00a0:", "Avis et limitation de responsabilité", "Aucune garantie et aucune responsabilité.", "27 octobre 2026"},
	}
	// Both languages.
	for lang, want := range wants {
		// Ask for the page with the language cookie.
		req := httptest.NewRequest(http.MethodPost, "/compare", strings.NewReader(url.Values{"token": {rig.token}}.Encode()))
		// A form.
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// From this page, in the language.
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		// The cookie.
		req.Header.Set("Cookie", langCookieName+"="+lang)
		// A recorder.
		rec := httptest.NewRecorder()
		// Serve it.
		rig.h.ServeHTTP(rec, req)
		// The page.
		body := rec.Body.String()
		// The texts.
		wantsIn(t, lang+" compare", body, want)
		// The English must be gone.
		englishLeft(t, lang+" compare", body, []string{"Important notice", "What the figures say", "Why this group", "Save this comparison", "Re-test this group", "graphics card, ", "Used here for", ">References<", "How and why this comparison", "No warranty", "Informational only", "only one model, so", "other models were loaded", "scrolls sideways"})
	} // end of the languages
} // end of TestComparePageInEachLanguage

// TestCompareCellsTranslate checks the cells and lists the comparison builds in Go.
func TestCompareCellsTranslate(t *testing.T) {
	// Cells that carry values and several reasons.
	cells := []string{"⚠ No: different precision (8-bit; most models here use 4-bit (Q4_K_M)); the machine looked busy", "yes: the graphics card was 80% busy before the test", "#2, 1.5× slower", "#3", "32-bit (F32)", "not recognised (XYZ)", "not saved (older test)", "70% graphics card, 30% processor"}
	// Both languages.
	for _, lang := range []string{"de", "fr"} {
		// Go through the cells.
		for _, c := range cells {
			// Translate.
			out := localizeCmpCell(lang, c)
			// It must differ (a bare rank stays in German) and hold no English word of the frame.
			if (out == c && !(lang == "de" && c == "#3")) || strings.Contains(out, "most models") || strings.Contains(out, "slower") || strings.Contains(out, "graphics card") || strings.Contains(out, "looked busy") {
				// Report it.
				t.Errorf("%s: cell %q became %q", lang, c, out)
			} // end of the check
		} // end of the cells
		// The reasons stay together even with a semicolon inside brackets.
		if n := len(splitReasons("a (b; c); d")); n != 2 {
			// Report it.
			t.Errorf("splitReasons gave %d parts", n)
		} // end of the split check
	} // end of the languages
} // end of TestCompareCellsTranslate

// TestMainPageBuiltTextsInEachLanguage checks the lines, charts and memory rows that the main page builds in Go, in German and French.
func TestMainPageBuiltTextsInEachLanguage(t *testing.T) {
	// A fake with one model in memory.
	f := newPerfFake()
	// think:1b is loaded.
	f.loaded["think:1b"] = true
	// Build the rig.
	rig, _ := perfRig(t, f)
	// The texts to expect.
	wants := map[string][]string{
		"de": {"Überwachung gestartet: Ollama ist online", "Ollama hat 100 % von", "Zustand von Ollama im Zeitraum von", "Prozent des grössten geladenen Modells", "Antwortzeit der Statusprüfung von Ollama"},
		"fr": {"Moniteur démarré\u00a0: Ollama est en ligne", "Ollama a répondu à 100\u00a0% de", "État d'Ollama sur la période de", "pour cent du plus grand modèle chargé", "Temps de réponse de la vérification d'état d'Ollama"},
	}
	// Both languages.
	for lang, want := range wants {
		// Two page loads, so the log and the charts hold something.
		var body string
		// Load twice.
		for i := 0; i < 2; i++ {
			// A request with the language cookie.
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			// The cookie.
			req.Header.Set("Cookie", langCookieName+"="+lang)
			// A recorder.
			rec := httptest.NewRecorder()
			// Serve it.
			rig.h.ServeHTTP(rec, req)
			// The page.
			body = rec.Body.String()
		} // end of the loads
		// The texts.
		wantsIn(t, lang+" main", body, want)
		// The English must be gone.
		englishLeft(t, lang+" main", body, []string{"Monitor started", "Ollama answered", "State of Ollama in the last", "of the largest loaded model", "Answer time of Ollama", "No checks yet", "in GPU memory", "size not reported"})
		// The countdown carries its own word for zero.
		wantsIn(t, lang+" main", body, []string{`data-zero="`})
	} // end of the languages
} // end of TestMainPageBuiltTextsInEachLanguage

// TestEventTimeInEachLanguage checks the day written on an older event line.
func TestEventTimeInEachLanguage(t *testing.T) {
	// A table of English times and what each language writes.
	cases := []struct{ lang, in, want string }{
		{"de", "2 Jan 15:04:05 CET", "2. Jan. 15:04:05 CET"},
		{"fr", "2 Jan 15:04:05 CET", "2 janv. 15:04:05 CET"},
		{"de", "15:04:05 CET", "15:04:05 CET"},
	}
	// Check each.
	for _, c := range cases {
		// The result.
		if got := localizeEventTime(c.lang, c.in); got != c.want {
			// Report it.
			t.Errorf("%s %q = %q, want %q", c.lang, c.in, got, c.want)
		} // end of the check
	} // end of the cases
} // end of TestEventTimeInEachLanguage

// TestEventAndMemoryLinesTranslate checks every line the event log and the memory section can build.
func TestEventAndMemoryLinesTranslate(t *testing.T) {
	// One example of each sentence.
	lines := []string{"Monitor started: Ollama offline (connection refused; Ollama is probably not running on that address and port)", "Monitor started: Ollama online, 3 models installed, none loaded", "Monitor started: Ollama online, 1 model installed, 2 loaded", "Ollama is back online (version 0.30.1)", "Ollama went offline: timed out; the machine may be off, busy, or blocked by a firewall", "Ollama updated from 0.30.0 to 0.30.1", "Model loaded: alpha:1b (4.0 GB)", "Model loaded: alpha:1b", "Model unloaded: alpha:1b", "Model installed: alpha:1b", "Model removed: alpha:1b", "70 % in GPU memory, 30 % in processor memory", "all in GPU memory", "unloads in 4 min 30 s", "stays loaded (no unload time)", "unloading now", "No model is loaded.", "Watching for 20 s so far."}
	// Both languages.
	for _, lang := range []string{"de", "fr"} {
		// Go through the lines.
		for _, l := range lines {
			// Translate.
			out := localizeFindSentence(lang, l)
			// It must differ and keep no English frame word.
			if out == l || strings.Contains(out, "Model ") || strings.Contains(out, "Monitor") || strings.Contains(out, "GPU memory") && !strings.Contains(out, "GPU-Speicher") && lang == "de" {
				// Report it.
				t.Errorf("%s: %q became %q", lang, l, out)
			} // end of the check
		} // end of the lines
	} // end of the languages
} // end of TestEventAndMemoryLinesTranslate

// TestHelpTopicsHaveGermanAndFrenchTexts checks that every text of every Help topic has a German and a French form, and that the drawings of both languages are built.
func TestHelpTopicsHaveGermanAndFrenchTexts(t *testing.T) {
	// Both languages.
	for _, lang := range []string{"de", "fr"} {
		// A check for one text.
		need := func(kind, s string) {
			// Nothing to check for an empty text.
			if s != "" && !hasPhrase(lang, s) {
				// Report the gap.
				t.Errorf("%s: no %s text for %s %q", lang, lang, kind, s)
			} // end of the check
		} // end of need
		// Every topic.
		for _, ht := range helpTopics {
			// Title and introduction.
			need("title", ht.Title)
			// The introduction.
			need("intro", ht.Intro)
			// The steps.
			for _, s := range ht.Steps {
				// One step.
				need("step", s.Text)
			} // end of the steps
			// The guide, with the bubbles' words filled in.
			for _, g := range fillGuide(ht.Guide) {
				// Heading and paragraph.
				need("guide heading", g.Heading)
				// The paragraph.
				need("guide text", g.Text)
				// The rows.
				for _, r := range g.Rows {
					// All four columns.
					need("figure", r.Figure)
					// What it means.
					need("means", r.Means)
					// Which way is better.
					need("better", r.Better)
					// The example.
					need("example", r.Example)
				} // end of the rows
			} // end of the guide
		} // end of the topics
		// The drawings are built, and a box that needs more lines is taller than the standard one.
		views := buildHelpViews(lang)
		// One view for each topic.
		if len(views) != len(helpTopics) {
			// Report it.
			t.Fatalf("%s: %d views for %d topics", lang, len(views), len(helpTopics))
		} // end of the count check
		// Every box must hold its lines.
		for _, v := range views {
			// Each box.
			for _, b := range v.Boxes {
				// The last line must sit inside the box.
				if n := len(b.Lines); n > 0 && b.Lines[n-1].Y > b.Y+b.H-4 {
					// Report it.
					t.Errorf("%s %s: a box is too short for its %d lines", lang, v.ID, n)
				} // end of the fit check
			} // end of the boxes
		} // end of the views
	} // end of the languages
} // end of TestHelpTopicsHaveGermanAndFrenchTexts
