package main

import (
	"html/template"     // A tiny page template for the tests.
	"net/http"          // The status codes.
	"net/http/httptest" // A recorder instead of a real browser.
	"os"                // Reading the program's own source files.
	"path/filepath"     // Listing the source files.
	"strings"           // Searching the text.
	"testing"           // The test framework.
)

// TestRenderPageHeaders checks status, policy and no-store for each way of calling renderPage.
func TestRenderPageHeaders(t *testing.T) {
	// A page that prints one word.
	page := template.Must(template.New("t").Parse("hello {{.}}"))
	// Each case says what is asked and what must come back.
	cases := []struct {
		name       string      // What the case checks.
		opts       pageOptions // What the page asks for.
		wantStatus int         // The status that must be sent.
		wantPolicy string      // The policy header that must be sent (empty: none).
		wantStore  string      // The Cache-Control header that must be sent (empty: none).
	}{
		// The usual page.
		{"plain", pageOptions{}, http.StatusOK, "", ""},
		// A page with its own status.
		{"status", pageOptions{Status: http.StatusConflict}, http.StatusConflict, "", ""},
		// A page that needs the script policy.
		{"script policy", pageOptions{Policy: contentSecurityPolicyWithScript}, http.StatusOK, contentSecurityPolicyWithScript, ""},
		// The main page policy.
		{"main policy", pageOptions{Policy: contentSecurityPolicyMainPage}, http.StatusOK, contentSecurityPolicyMainPage, ""},
		// A page the browser must not keep.
		{"no store", pageOptions{NoStore: true}, http.StatusOK, "", "no-store"},
		// Everything together.
		{"all", pageOptions{Status: http.StatusBadRequest, Policy: contentSecurityPolicyWithScript, NoStore: true}, http.StatusBadRequest, contentSecurityPolicyWithScript, "no-store"},
	}
	// Each case.
	for _, c := range cases {
		// A sub-test, so a failure names the case.
		t.Run(c.name, func(t *testing.T) {
			// A recorder that keeps what is sent.
			rec := httptest.NewRecorder()
			// Draw the page.
			renderPage(rec, page, "test page", "world", c.opts)
			// The status.
			if rec.Code != c.wantStatus {
				// Report it.
				t.Errorf("status = %d, want %d", rec.Code, c.wantStatus)
			} // end of the status check
			// The body.
			if rec.Body.String() != "hello world" {
				// Report it.
				t.Errorf("body = %q", rec.Body.String())
			} // end of the body check
			// The content type.
			if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				// Report it.
				t.Errorf("Content-Type = %q", got)
			} // end of the type check
			// The policy.
			if got := rec.Header().Get("Content-Security-Policy"); got != c.wantPolicy {
				// Report it.
				t.Errorf("Content-Security-Policy = %q, want %q", got, c.wantPolicy)
			} // end of the policy check
			// The caching.
			if got := rec.Header().Get("Cache-Control"); got != c.wantStore {
				// Report it.
				t.Errorf("Cache-Control = %q, want %q", got, c.wantStore)
			} // end of the caching check
		}) // end of the sub-test
	} // end of the case loop
} // end of TestRenderPageHeaders

// TestRenderPageErrorGivesCleanFiveHundred checks that a template that fails half way sends nothing of the half page, no looser policy and a plain 500.
func TestRenderPageErrorGivesCleanFiveHundred(t *testing.T) {
	// A page that prints text and then fails: a field that the data does not have.
	page := template.Must(template.New("t").Parse("start of the page {{.Missing}}"))
	// A recorder that keeps what is sent.
	rec := httptest.NewRecorder()
	// Draw it with options that must NOT be applied to an error answer.
	renderPage(rec, page, "test page", struct{}{}, pageOptions{Status: http.StatusOK, Policy: contentSecurityPolicyWithScript, NoStore: true})
	// The status.
	if rec.Code != http.StatusInternalServerError {
		// Report it.
		t.Errorf("status = %d, want 500", rec.Code)
	} // end of the status check
	// No part of the page.
	if strings.Contains(rec.Body.String(), "start of the page") {
		// Report it.
		t.Errorf("half a page was sent: %q", rec.Body.String())
	} // end of the half-page check
	// The plain message.
	if !strings.Contains(rec.Body.String(), "internal error") {
		// Report it.
		t.Errorf("body = %q", rec.Body.String())
	} // end of the message check
	// No looser policy on an error answer.
	if got := rec.Header().Get("Content-Security-Policy"); got != "" {
		// Report it.
		t.Errorf("Content-Security-Policy = %q on an error", got)
	} // end of the policy check
} // end of TestRenderPageErrorGivesCleanFiveHundred

// TestPolicyIf checks the small helper both ways.
func TestPolicyIf(t *testing.T) {
	// Needed: the policy comes back.
	if got := policyIf(true, "x"); got != "x" {
		// Report it.
		t.Errorf("policyIf(true) = %q", got)
	} // end of the true case
	// Not needed: nothing comes back.
	if got := policyIf(false, "x"); got != "" {
		// Report it.
		t.Errorf("policyIf(false) = %q", got)
	} // end of the false case
} // end of TestPolicyIf

// TestPagesAreDrawnOnlyByRenderPage keeps the pattern from coming back: no page template may be run anywhere except in pagerender.go.
func TestPagesAreDrawnOnlyByRenderPage(t *testing.T) {
	// All Go files of this folder.
	files, err := filepath.Glob("*.go")
	// A bad pattern means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the glob check
	// Each file.
	for _, f := range files {
		// Test files may do what they like, and pagerender.go is the allowed place.
		if strings.HasSuffix(f, "_test.go") || f == "pagerender.go" {
			// Next one.
			continue
		} // end of the skip check
		// Read it.
		data, err := os.ReadFile(f)
		// A read failure means the test is wrong.
		if err != nil {
			// Stop.
			t.Fatal(err)
		} // end of the read check
		// A page template run by hand.
		if strings.Contains(string(data), "page.Execute(") {
			// Report it.
			t.Errorf("%s runs a page template itself; call renderPage instead", f)
		} // end of the search
	} // end of the file loop
} // end of TestPagesAreDrawnOnlyByRenderPage
