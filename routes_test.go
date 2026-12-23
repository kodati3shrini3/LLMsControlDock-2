package main

import (
	"net/http"          // The methods and status codes.
	"net/http/httptest" // A recorder instead of a real browser.
	"strings"           // Splitting a route into its method and path.
	"testing"           // The test framework.
	"time"              // The check timeout.
)

// expectedRoutes is every route the web interface must have: the method and the path, as they were written when the routes were still in one long function.
var expectedRoutes = []string{
	"GET /about",
	"GET /app.css",
	"GET /attention.js",
	"GET /compare/retest/status",
	"GET /copy.js",
	"GET /countdown.js",
	"GET /findllm",
	"GET /help",
	"GET /helpclose.js",
	"GET /icon.png",
	"GET /loading.js",
	"GET /logo.png",
	"GET /settings",
	"GET /sortpick.js",
	"GET /systemcheck",
	"GET /termgate-logo.png",
	// The picture of the main page header.
	// The full-size picture of the enlarged view.
	"GET /tombacat-large.png",
	"GET /tombacat.png",
	"GET /uninstall",
	"GET /{$}",
	"POST /about/estimate",
	"POST /compare",
	"POST /compare/csv",
	"POST /compare/pdf",
	"POST /compare/retest",
	"POST /compare/retest/run",
	"POST /compare/retest/stop",
	"POST /delete",
	"POST /delete/confirm",
	"POST /delete/force",
	"POST /desktopicon",
	"POST /details",
	"POST /earlynotice",
	"POST /findllm/reset",
	"POST /findllm/resort",
	"POST /findllm/search",
	"POST /gear",
	"POST /gear/review",
	"POST /gear/save",
	"POST /language",
	"POST /load",
	"POST /load/confirm",
	"POST /modelfile",
	"POST /performance",
	"POST /performance/clear",
	"POST /performance/clear/confirm",
	"POST /performance/clear/model",
	"POST /performance/clear/model/confirm",
	"POST /performance/run",
	"POST /restore",
	"POST /restore/forget",
	"POST /restore/history",
	"POST /settings",
	"POST /stop",
	"POST /stop/confirm",
	"POST /systemcheck/continue",
	"POST /textsize",
	"POST /theme",
	"POST /uninstall/confirm",
	"POST /unload",
	"POST /unload/confirm",
	"POST /watch",
}

// TestEveryRouteIsRegistered sends a method that no route uses to each path: a registered path answers 405 (known path, wrong method) and a missing one would answer 404.
func TestEveryRouteIsRegistered(t *testing.T) {
	// The handler, built the way the program builds it.
	addr, err := resolve("", "")
	// A bad address means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the address check
	// The monitor with a store in a throw-away folder.
	mon := newMonitorWith(openSettingsStore(t.TempDir(), ""))
	// The handler.
	h := newWebHandlerWith(addr, time.Second, mon)
	// Each route.
	for _, route := range expectedRoutes {
		// Split "METHOD /path".
		method, path, ok := strings.Cut(route, " ")
		// A broken table means the test is wrong.
		if !ok {
			// Stop.
			t.Fatalf("bad route %q", route)
		} // end of the split check
		// The path of a pattern like "/{$}" is the root.
		path = strings.ReplaceAll(path, "{$}", "")
		// A method that no route uses.
		req := httptest.NewRequest("PATCH", path, nil)
		// A recorder that keeps the answer.
		rec := httptest.NewRecorder()
		// Ask.
		h.ServeHTTP(rec, req)
		// A known path with the wrong method.
		if rec.Code != http.StatusMethodNotAllowed {
			// Report it.
			t.Errorf("%s %s is not registered: PATCH answered %d, want 405", method, path, rec.Code)
		} // end of the status check
		// The router names the methods that the path allows; the method of the route must be one of them.
		if allow := rec.Header().Get("Allow"); !strings.Contains(allow, method) {
			// Report it.
			t.Errorf("%s %s: the router allows %q, which lacks %s", method, path, allow, method)
		} // end of the allow check
	} // end of the route loop
} // end of TestEveryRouteIsRegistered

// TestUnknownPathIsNotFound checks that a path that is no route answers 404, so the test above can tell a missing route from a wrong method.
func TestUnknownPathIsNotFound(t *testing.T) {
	// The handler.
	addr, err := resolve("", "")
	// A bad address means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the address check
	// The monitor with a store in a throw-away folder.
	mon := newMonitorWith(openSettingsStore(t.TempDir(), ""))
	// The handler.
	h := newWebHandlerWith(addr, time.Second, mon)
	// A path that no route has.
	rec := httptest.NewRecorder()
	// Ask.
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/no-such-page", nil))
	// Not found.
	if rec.Code != http.StatusNotFound {
		// Report it.
		t.Errorf("unknown path answered %d, want 404", rec.Code)
	} // end of the status check
} // end of TestUnknownPathIsNotFound
