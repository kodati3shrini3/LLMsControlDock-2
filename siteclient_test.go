// Package main tells Go that this test file belongs to the same program as siteclient.go.
package main

import ( // import lists the packages this test file uses.
	// fmt builds the redirect chain addresses.
	"fmt"
	// net/http provides the client types and status codes.
	"net/http"
	// net/http/httptest runs a fake website.
	"net/http/httptest"
	// net/url parses the addresses of the policy table.
	"net/url"
	// os reads the program's source files.
	"os"
	// path/filepath lists the program's source files.
	"path/filepath"
	// strings checks the error texts.
	"strings"
	// testing is Go's test framework.
	"testing"
) // end of imports

// mustURL parses an address or stops the test.
func mustURL(t *testing.T, s string) *url.URL {
	// Mark this as a helper.
	t.Helper()
	// Parse it.
	u, err := url.Parse(s)
	// A bad address means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the parse check
	// Hand it back.
	return u
} // end of mustURL

// TestSiteRedirectPolicy checks which redirects the client of the public website follows and which it refuses.
func TestSiteRedirectPolicy(t *testing.T) {
	// The request that started it all: https, like the real website.
	start := &http.Request{URL: mustURL(t, "https://example.org/start")}
	// Cases: the address redirected to, how many redirects came before, and whether it must be followed.
	for _, c := range []struct {
		// The address and the earlier redirects.
		to   string
		hops int
		ok   bool
	}{
		// Ordinary redirects stay on the web over https.
		{"https://cdn.example.org/file", 1, true},
		// The third redirect is still fine, the fourth is not.
		{"https://cdn.example.org/file", 3, true},
		{"https://cdn.example.org/file", 4, false},
		// Down to plain http.
		{"http://cdn.example.org/file", 1, false},
		// This computer, by name and in numbers.
		{"https://localhost/x", 1, false},
		{"https://app.localhost/x", 1, false},
		{"https://127.0.0.1/x", 1, false},
		{"https://[::1]/x", 1, false},
		{"https://0.0.0.0/x", 1, false},
		// Private and link-local networks.
		{"https://10.1.2.3/x", 1, false},
		{"https://192.168.0.9/x", 1, false},
		{"https://172.16.5.5/x", 1, false},
		{"https://169.254.169.254/x", 1, false},
		// Something that is not a web address.
		{"ftp://example.org/x", 1, false},
		// A public address in numbers is fine.
		{"https://93.184.216.34/x", 1, true},
	} {
		// The earlier requests of the chain, the first one being the https start.
		via := []*http.Request{start}
		// Add more as the case wants.
		for len(via) < c.hops {
			// One more step.
			via = append(via, &http.Request{URL: mustURL(t, "https://example.org/hop")})
		} // end of the chain loop
		// Ask the policy.
		err := siteRedirectPolicy(&http.Request{URL: mustURL(t, c.to)}, via)
		// Compare.
		if (err == nil) != c.ok {
			// Report it.
			t.Errorf("redirect to %q after %d hops: error = %v, want follow = %v", c.to, c.hops, err, c.ok)
		} // end of the compare
	} // end of the case loop
} // end of TestSiteRedirectPolicy

// TestSiteClientRefusesLocalRedirect checks with a real fake website that a reply which sends the client to this computer is not followed, and that a long chain stops.
func TestSiteClientRefusesLocalRedirect(t *testing.T) {
	// A fake website that redirects to a local service.
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Where the redirect points: the address of another test server on this computer.
		http.Redirect(w, r, "http://127.0.0.1:1/secret", http.StatusFound)
	}))
	// Close it at the end.
	defer local.Close()
	// Ask the way the program does.
	resp, err := siteClient.Get(local.URL)
	// The refusal must show up as an error.
	if err == nil {
		// Close the reply.
		resp.Body.Close()
		// Report it.
		t.Fatalf("the redirect to a local address was followed (status %d)", resp.StatusCode)
	} // end of the refusal check
	// The reason must say so.
	if !strings.Contains(err.Error(), "refused") {
		// Report it.
		t.Errorf("unexpected error: %v", err)
	} // end of the reason check
	// A fake website that redirects to itself forever; the address of the test server is a local one, so the first redirect is already refused, which is the safe outcome.
	var loop *httptest.Server
	// Build it.
	loop = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Point at itself again.
		http.Redirect(w, r, fmt.Sprintf("%s/again", loop.URL), http.StatusFound)
	}))
	// Close it at the end.
	defer loop.Close()
	// Ask.
	if resp, err := siteClient.Get(loop.URL); err == nil {
		// Close the reply.
		resp.Body.Close()
		// Report it.
		t.Errorf("an endless redirect loop was followed (status %d)", resp.StatusCode)
	} // end of the loop check
} // end of TestSiteClientRefusesLocalRedirect

// TestSiteClientHasLimits checks that the shared client has a time limit and the redirect policy, and that the code no longer uses Go's default client.
func TestSiteClientHasLimits(t *testing.T) {
	// A time limit must be set.
	if siteClient.Timeout <= 0 {
		// Report it.
		t.Error("the site client has no time limit")
	} // end of the time check
	// The redirect policy must be set.
	if siteClient.CheckRedirect == nil {
		// Report it.
		t.Error("the site client has no redirect policy")
	} // end of the policy check
} // end of TestSiteClientHasLimits

// TestNoDefaultHTTPClientInTheProgram checks that no program file uses Go's default client or its shortcut calls, which have no time limit and follow redirects anywhere; every request goes through a client that this program describes.
func TestNoDefaultHTTPClientInTheProgram(t *testing.T) {
	// All Go files of this folder.
	files, err := filepath.Glob("*.go")
	// A bad pattern means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the glob check
	// Each file.
	for _, f := range files {
		// Test files may do what they like.
		if strings.HasSuffix(f, "_test.go") {
			// Next one.
			continue
		} // end of the test-file check
		// Read it.
		data, err := os.ReadFile(f)
		// A read failure means the test is wrong.
		if err != nil {
			// Stop.
			t.Fatal(err)
		} // end of the read check
		// The forbidden spellings: the default client and the package-level shortcuts that use it.
		for _, bad := range []string{"http.DefaultClient", "http.Get(", "http.Post(", "http.PostForm(", "http.Head("} {
			// Found.
			if strings.Contains(string(data), bad) {
				// Report it.
				t.Errorf("%s uses %s; use siteClient or a client with a time limit", f, bad)
			} // end of the search
		} // end of the spelling loop
	} // end of the file loop
} // end of TestNoDefaultHTTPClientInTheProgram
