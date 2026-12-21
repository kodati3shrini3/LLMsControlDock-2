// Package main tells Go that this test belongs to the same program as main.go.
package main

import ( // import lists the packages this test uses.
	"net/http"          // The fake Ollama.
	"net/http/httptest" // A server for the fake Ollama.
	"net/url"           // The address of the fake.
	"testing"           // The test framework.
) // end of the import list

// TestModeCount checks that every one-shot mode is counted, so two of them are refused.
func TestModeCount(t *testing.T) {
	// Each case: the options and how many modes they hold.
	cases := []struct {
		// name says what the case is.
		name string
		// o is what was written.
		o options
		// want is the number of modes.
		want int
	}{
		{"none", options{}, 0},
		{"only the address options", options{listen: "127.0.0.1:1", ollama: "http://x"}, 0},
		{"check", options{check: true}, 1},
		{"models", options{models: true}, 1},
		{"links", options{links: true}, 1},
		{"launch", options{launch: true}, 1},
		{"install", options{install: true}, 1},
		{"two", options{check: true, models: true}, 2},
		{"all five", options{check: true, models: true, links: true, launch: true, install: true}, 5},
	}
	// Each case.
	for _, c := range cases {
		// Count.
		if got := c.o.modeCount(); got != c.want {
			// Report it.
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		} // end of the check
	} // end of the loop
} // end of TestModeCount

// fakeOllamaAddress starts a server that answers the version request, or fails it, and returns its address.
func fakeOllamaAddress(t *testing.T, ok bool) ollamaAddress {
	// Mark this as a helper.
	t.Helper()
	// The server.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A failing server.
		if !ok {
			// Say so.
			w.WriteHeader(http.StatusInternalServerError)
			// Stop.
			return
		} // end of the failure case
		// The version.
		w.Write([]byte(`{"version":"0.0.1"}`))
	}))
	// Stop it at the end.
	t.Cleanup(srv.Close)
	// Its address.
	u, err := url.Parse(srv.URL)
	// It must parse.
	if err != nil {
		// Stop the test.
		t.Fatal(err)
	} // end of the parse check
	// Hand it back.
	return ollamaAddress{URL: u}
} // end of fakeOllamaAddress

// TestRunCheckExitCode checks that an online Ollama gives 0 and a failing one gives 1.
func TestRunCheckExitCode(t *testing.T) {
	// Online.
	if got := runCheck(fakeOllamaAddress(t, true)); got != 0 {
		// Report it.
		t.Errorf("online: exit %d, want 0", got)
	} // end of the online check
	// Failing.
	if got := runCheck(fakeOllamaAddress(t, false)); got != 1 {
		// Report it.
		t.Errorf("failing: exit %d, want 1", got)
	} // end of the failing check
} // end of TestRunCheckExitCode

// TestRunOneShot checks that no mode means the page is served, and that a mode runs and gives its exit code.
func TestRunOneShot(t *testing.T) {
	// A fake Ollama that is online.
	addr := fakeOllamaAddress(t, true)
	// No mode: nothing runs and the page is served.
	if code, done := runOneShot(options{listen: defaultListen}, addr, nil); done || code != 0 {
		// Report it.
		t.Errorf("no mode: code %d done %v", code, done)
	} // end of the no-mode check
	// The check mode runs, and its exit code comes back.
	if code, done := runOneShot(options{check: true}, addr, nil); !done || code != 0 {
		// Report it.
		t.Errorf("check online: code %d done %v", code, done)
	} // end of the online check
	// A failing Ollama gives the failure code, and still counts as done.
	if code, done := runOneShot(options{check: true}, fakeOllamaAddress(t, false), nil); !done || code != 1 {
		// Report it.
		t.Errorf("check failing: code %d done %v", code, done)
	} // end of the failing check
	// The models mode reads the lists; the fake answers neither, so it is done with the failure code.
	if code, done := runOneShot(options{models: true}, fakeOllamaAddress(t, false), nil); !done || code != 1 {
		// Report it.
		t.Errorf("models failing: code %d done %v", code, done)
	} // end of the models check
} // end of TestRunOneShot
