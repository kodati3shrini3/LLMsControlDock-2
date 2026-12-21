package main

import (
	"bytes"         // A buffer, so the page is complete before anything is sent.
	"html/template" // The page templates.
	"log"           // The real reason of a failure goes to the log.
	"net/http"      // The response writer and the status codes.
)

// pageOptions holds the few things that differ from page to page; the zero value means the usual: status 200, the strict policy and the browser's own caching.
type pageOptions struct {
	// Status is the HTTP status line to send; zero means 200.
	Status int
	// Policy replaces the strict Content-Security-Policy when it is not empty.
	Policy string
	// NoStore asks the browser not to keep the page.
	NoStore bool
} // end of pageOptions

// policyIf returns the policy when need is true and an empty text otherwise, so a page can ask for a looser policy only when it has something that needs it.
func policyIf(need bool, policy string) string {
	// The page needs it: hand the policy back.
	if need {
		// The looser policy.
		return policy
	} // end of the need check
	// Not needed: an empty text keeps the strict policy.
	return ""
} // end of policyIf

// renderPage is the one place where a page is drawn: it builds the page in memory first, so a template error gives a clean 500 and never a half page, then sends it with the right headers; name is only used in the log line.
func renderPage(w http.ResponseWriter, page *template.Template, name string, data any, o pageOptions) {
	// Build the page in memory.
	var buf bytes.Buffer
	// Run the template.
	if err := page.Execute(&buf, data); err != nil {
		// Log the real reason for the person running the program.
		log.Printf("%s error: %v", name, err)
		// Send a plain 500 without details.
		http.Error(w, "internal error", http.StatusInternalServerError)
		// Stop here.
		return
	} // end of the template check
	// A looser policy only when the page asked for one; otherwise the strict policy from the middleware stays.
	if o.Policy != "" {
		// Replace the strict policy.
		w.Header().Set("Content-Security-Policy", o.Policy)
	} // end of the policy check
	// Tell the browser this is an HTML page.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Some pages must never be kept by the browser.
	if o.NoStore {
		// Ask the browser not to keep it.
		w.Header().Set("Cache-Control", "no-store")
	} // end of the no-store check
	// The status to send; zero means the usual 200.
	status := o.Status
	// Nothing chosen: 200.
	if status == 0 {
		// The usual status.
		status = http.StatusOK
	} // end of the status check
	// Send the status line.
	w.WriteHeader(status)
	// Send the page; a browser that has gone away is not an error worth a log line.
	_, _ = w.Write(buf.Bytes())
} // end of renderPage
