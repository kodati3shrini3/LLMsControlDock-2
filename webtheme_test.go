// Package main tells Go that this test file belongs to the same program as web.go and theme.go.
package main

import ( // import lists the packages this test file uses.
	// io reads a whole reply body.
	"io"
	// net/http provides requests, cookies and status codes.
	"net/http"
	// net/http/httptest records replies without starting a real server.
	"net/http/httptest"
	// net/url builds form data.
	"net/url"
	// regexp finds the token in the page.
	"regexp"
	// strings searches and builds text.
	"strings"
	// testing is Go's built-in test framework.
	"testing"
) // end of imports

// themeRig is a handler plus the token that its page carries.
type themeRig struct {
	// h is the web handler under test.
	h http.Handler
	// token is the token found in the page the handler served.
	token string
} // end of themeRig

// newThemeRig builds a handler for an online fake Ollama and reads the token from its page.
func newThemeRig(t *testing.T) themeRig {
	// Mark this as a helper.
	t.Helper()
	// A fake Ollama that is online.
	srv := fakeOllama(t, replyWith(http.StatusOK, `{"version":"0.34.4"}`))
	// Build the handler once, because the token belongs to one handler.
	h := handlerFor(t, srv.URL)
	// Fetch the page.
	_, _, body := get(t, h, http.MethodGet, "/")
	// Find the hidden token field.
	m := regexp.MustCompile(`name="token" value="([0-9a-f]{32})"`).FindStringSubmatch(body)
	// The page must carry a token.
	if m == nil {
		// Stop the test.
		t.Fatalf("no token found in the page")
	} // end of the token check
	// Hand back the pair.
	return themeRig{h: h, token: m[1]}
} // end of newThemeRig

// post sends a form to the handler with the given headers and returns the recorded reply.
func post(t *testing.T, h http.Handler, path string, form url.Values, headers map[string]string) *http.Response {
	// Mark this as a helper.
	t.Helper()
	// Build the request with the form as its body.
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	// Tell the server the body is a form.
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Set the headers of the case.
	for k, v := range headers {
		// One header.
		req.Header.Set(k, v)
	} // end of the header loop
	// Run the handler.
	rec := httptest.NewRecorder()
	// Serve.
	h.ServeHTTP(rec, req)
	// Hand back the finished reply.
	return rec.Result()
} // end of post

// fromThisPage is the header a browser sends when a form on this page is submitted.
var fromThisPage = map[string]string{"Sec-Fetch-Site": "same-origin"}

// TestThemeToggleOnPage checks the switch, the token and that Auto is hidden by default.
func TestThemeToggleOnPage(t *testing.T) {
	// Build the rig and fetch the page again for its text.
	rig := newThemeRig(t)
	// Fetch the page.
	_, _, body := get(t, rig.h, http.MethodGet, "/")
	// The form posts to /theme.
	if !strings.Contains(body, `method="post" action="/theme"`) {
		// Report the problem.
		t.Errorf("the theme form is missing")
	} // end of the form check
	// The switch is two buttons: one to dark and one to light; the stylesheet shows one of them.
	for _, want := range []string{
		// The sun half goes to light, with its name for screen readers.
		`id="themeLight" name="theme" value="light" class="segbtn tlight" aria-label="Switch to light theme"`,
		// The moon half goes to dark.
		`id="themeDark" name="theme" value="dark" class="segbtn tdark" aria-label="Switch to dark theme"`,
		// The pictures are line drawings hidden from screen readers.
		`class="ico segico" viewBox="0 0 24 24" aria-hidden="true" focusable="false"`,
	} { // end of the list
		// Look for it.
		if !strings.Contains(body, want) {
			// Report the problem.
			t.Errorf("page does not contain %q", want)
		} // end of the check
	} // end of the loop
	// Without a saved theme the page is light, and there is no Auto button any more.
	if strings.Contains(body, "autobtn") || !strings.Contains(body, `data-theme="light"`) {
		// Report the problem.
		t.Errorf("without a saved choice the page must be light and have no Auto button")
	} // end of the default check
} // end of TestThemeToggleOnPage

// TestThemeCookieIsUsed checks the page follows the saved theme and falls back to light for unknown values.
func TestThemeCookieIsUsed(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// A table of cookie values and the expected result.
	for _, tc := range []struct {
		// value is the cookie value.
		value string
		// attr is the expected html attribute.
		attr string
	}{ // the cases follow
		// A saved dark choice.
		{"dark", `data-theme="dark"`},
		// A saved light choice.
		{"light", `data-theme="light"`},
		// A changed cookie must be ignored, must never reach the page, and gives the light default.
		{"<script>alert(1)</script>", `data-theme="light"`},
		// An unknown word is ignored too.
		{"purple", `data-theme="light"`},
	} { // end of the table
		// Build the request with the cookie.
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		// Attach it.
		req.AddCookie(&http.Cookie{Name: themeCookieName, Value: tc.value})
		// Run the handler.
		rec := httptest.NewRecorder()
		// Serve.
		rig.h.ServeHTTP(rec, req)
		// Read the page.
		b, _ := io.ReadAll(rec.Result().Body)
		// Convert to text.
		body := string(b)
		// The attribute must match.
		if !strings.Contains(body, tc.attr) {
			// Report the problem.
			t.Errorf("cookie %q: page lacks %s", tc.value, tc.attr)
		} // end of the attribute check
		// The Auto button is gone for good.
		if strings.Contains(body, "autobtn") {
			// Report the problem.
			t.Errorf("cookie %q: the Auto button is back", tc.value)
		} // end of the Auto check
		// No script may ever appear.
		if strings.Contains(body, "<script>") {
			// Report the problem.
			t.Errorf("cookie %q put a script into the page", tc.value)
		} // end of the script check
	} // end of the loop
} // end of TestThemeCookieIsUsed

// TestThemePostSetsCookie checks a valid post saves the theme and goes back to the page.
func TestThemePostSetsCookie(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// Post "dark" with the right token from this page.
	res := post(t, rig.h, "/theme", url.Values{"token": {rig.token}, "theme": {"dark"}}, fromThisPage)
	// It must redirect to the page.
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/" {
		// Report the problem.
		t.Fatalf("status %d, Location %q", res.StatusCode, res.Header.Get("Location"))
	} // end of the redirect check
	// Exactly one cookie must be set.
	cookies := res.Cookies()
	// Check the count.
	if len(cookies) != 1 {
		// Stop the test.
		t.Fatalf("%d cookies, want 1", len(cookies))
	} // end of the count check
	// A short name for it.
	c := cookies[0]
	// Check every property that matters for safety.
	if c.Name != themeCookieName || c.Value != "dark" || c.Path != "/" || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge <= 0 {
		// Report the problem.
		t.Errorf("unexpected cookie: %+v", c)
	} // end of the cookie check
} // end of TestThemePostSetsCookie

// TestThemePostSystemDeletesCookie checks that System removes the saved choice.
func TestThemePostSystemDeletesCookie(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// Post "system".
	res := post(t, rig.h, "/theme", url.Values{"token": {rig.token}, "theme": {"system"}}, fromThisPage)
	// It must redirect.
	if res.StatusCode != http.StatusSeeOther {
		// Stop the test.
		t.Fatalf("status %d, want 303", res.StatusCode)
	} // end of the status check
	// The cookie must be an expiring empty one.
	cookies := res.Cookies()
	// Check it.
	if len(cookies) != 1 || cookies[0].Value != "" || cookies[0].MaxAge >= 0 {
		// Report the problem.
		t.Errorf("unexpected cookies: %+v", cookies)
	} // end of the cookie check
} // end of TestThemePostSystemDeletesCookie

// TestThemePostRefusals checks every way a post can be refused, and that a refusal never sets a cookie.
func TestThemePostRefusals(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// A table of cases.
	for _, tc := range []struct {
		// name labels the case.
		name string
		// form is the posted form.
		form url.Values
		// headers are the request headers.
		headers map[string]string
		// want is the expected status.
		want int
	}{ // the cases follow
		// A page on another site posts the form (with a guessed token).
		{"cross-site", url.Values{"token": {rig.token}, "theme": {"dark"}}, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		// A script without any browser headers.
		{"no origin headers", url.Values{"token": {rig.token}, "theme": {"dark"}}, map[string]string{}, http.StatusForbidden},
		// The right origin but no token.
		{"missing token", url.Values{"theme": {"dark"}}, fromThisPage, http.StatusForbidden},
		// The right origin but a wrong token.
		{"wrong token", url.Values{"token": {strings.Repeat("0", 32)}, "theme": {"dark"}}, fromThisPage, http.StatusForbidden},
		// A theme name that does not exist.
		{"unknown theme", url.Values{"token": {rig.token}, "theme": {"purple"}}, fromThisPage, http.StatusBadRequest},
		// No theme at all.
		{"no theme", url.Values{"token": {rig.token}}, fromThisPage, http.StatusBadRequest},
		// A body larger than the 1 KB limit.
		{"too large", url.Values{"token": {rig.token}, "theme": {"dark"}, "junk": {strings.Repeat("x", 5000)}}, fromThisPage, http.StatusBadRequest},
	} { // end of the table
		// Run each case as a named subtest.
		t.Run(tc.name, func(t *testing.T) {
			// Send it.
			res := post(t, rig.h, "/theme", tc.form, tc.headers)
			// Compare the status.
			if res.StatusCode != tc.want {
				// Report the difference.
				t.Errorf("status %d, want %d", res.StatusCode, tc.want)
			} // end of the status check
			// A refusal must never set a cookie.
			if len(res.Cookies()) != 0 {
				// Report the problem.
				t.Errorf("a refused request set a cookie: %+v", res.Cookies())
			} // end of the cookie check
		}) // end of the subtest
	} // end of the loop
} // end of TestThemePostRefusals

// TestThemeRoutes checks that /theme accepts only POST.
func TestThemeRoutes(t *testing.T) {
	// Build the rig.
	rig := newThemeRig(t)
	// A GET must be refused with 405 (method not allowed).
	if status, _, _ := get(t, rig.h, http.MethodGet, "/theme"); status != http.StatusMethodNotAllowed {
		// Report the problem.
		t.Errorf("GET /theme = %d, want 405", status)
	} // end of the GET check
} // end of TestThemeRoutes

// TestTokenDiffersBetweenHandlers checks that each handler has its own token, so a token from one run is useless in another.
func TestTokenDiffersBetweenHandlers(t *testing.T) {
	// Two rigs.
	a, b := newThemeRig(t), newThemeRig(t)
	// The tokens must differ.
	if a.token == b.token {
		// Report the problem.
		t.Errorf("two handlers share a token")
	} // end of the check
	// A token from handler A must not work on handler B.
	res := post(t, b.h, "/theme", url.Values{"token": {a.token}, "theme": {"dark"}}, fromThisPage)
	// It must be refused.
	if res.StatusCode != http.StatusForbidden {
		// Report the problem.
		t.Errorf("a foreign token gave status %d, want 403", res.StatusCode)
	} // end of the status check
} // end of TestTokenDiffersBetweenHandlers

// TestPolicyAllowsOnlySameFormTarget checks the safety policy changed in exactly the intended way.
func TestPolicyAllowsOnlySameFormTarget(t *testing.T) {
	// Forms may send to this same address only.
	if !strings.Contains(contentSecurityPolicy, "form-action 'self'") {
		// Report the problem.
		t.Errorf("form-action should be 'self': %s", contentSecurityPolicy)
	} // end of the form check
	// Scripts must still be forbidden.
	if strings.Contains(contentSecurityPolicy, "script-src") || !strings.Contains(contentSecurityPolicy, "default-src 'none'") {
		// Report the problem.
		t.Errorf("scripts must stay forbidden: %s", contentSecurityPolicy)
	} // end of the script check
} // end of TestPolicyAllowsOnlySameFormTarget

// TestStylesheetHasThemeRules checks the rules the theme switch depends on.
func TestStylesheetHasThemeRules(t *testing.T) {
	// The stylesheet text is embedded in the program.
	css := string(appCSS)
	// Each of these protects one behaviour.
	for name, want := range map[string]string{
		// A chosen dark theme has its own colours.
		"chosen dark": `:root[data-theme="dark"]`,
		// The automatic dark theme steps aside when a theme was chosen.
		"automatic dark steps aside": `:root:not([data-theme="light"]):not([data-theme="dark"])`,
		// The switch is drawn as a framed two-part box.
		"switch frame": ".seg {",
		// A chosen light theme fills the sun.
		"sun filled in light": `:root[data-theme="light"] .seg .tlight`,
		// A chosen dark theme fills the moon.
		"moon filled in dark": `:root[data-theme="dark"] .seg .tdark`,
		// The switch also follows the computer's dark setting when no theme was chosen.
		"switch follows the computer": `:root:not([data-theme]) .seg .tdark`,
	} { // end of the map
		// Look for it.
		if !strings.Contains(css, want) {
			// Report the gap.
			t.Errorf("stylesheet lacks %s (%q)", name, want)
		} // end of the check
	} // end of the loop
} // end of TestStylesheetHasThemeRules
