// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// embed stores the shared notice part inside the program.
	_ "embed"
	// net/http serves the route and sets the cookie.
	"net/http"
	// strconv checks that the event number is a plain number.
	"strconv"
	// time gives the moment for the age of an event.
	"time"
) // end of imports

// earlynoticeTemplateText holds the shared notice part, stored inside the executable at build time.
//
//go:embed web/earlynotice.html
var earlynoticeTemplateText string

// noticeFor returns the notice to draw on a page, and its number, or nil when there is none or the person dismissed that very event.
func (l *eventLog) noticeFor(r *http.Request, now time.Time) (*eventRow, string) {
	// A page without an event log has no notice.
	if l == nil {
		// Nothing to show.
		return nil, ""
	} // end of the log check
	// The newest early unload of the last hour.
	row, id, ok := l.latestEarly(now)
	// None, or already dismissed in this browser.
	if !ok || noticeDismissed(r, id) {
		// Nothing to show.
		return nil, ""
	} // end of the check
	// The row and its number.
	return &row, id
} // end of noticeFor

// noticeCookieName is the cookie that remembers which early-unload notice the person dismissed in this browser.
const noticeCookieName = "occ_early_seen"

// noticeCookieMaxAge is how long that memory lasts: a week, far longer than the hour a notice is shown.
const noticeCookieMaxAge = 7 * 24 * 60 * 60

// noticeDismissed says whether the request carries the cookie of the very event that the notice is about.
func noticeDismissed(r *http.Request, id string) bool {
	// Look for the cookie.
	c, err := r.Cookie(noticeCookieName)
	// No cookie: nothing was dismissed.
	if err != nil {
		// Show the notice.
		return false
	} // end of the cookie check
	// Only the same event counts; a newer event has another number and shows again.
	return c.Value == id
} // end of noticeDismissed

// noticeHandler dismisses the notice: it only sets a cookie with the event number and goes back to the page.
func noticeHandler(token string) http.HandlerFunc {
	// The handler.
	return func(w http.ResponseWriter, r *http.Request) {
		// Never read more than 1 KB of form data.
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		// Only a form on this very page may send this request.
		if !sameOrigin(r) {
			// Refuse.
			http.Error(w, "request did not come from this page", http.StatusForbidden)
			// Stop here.
			return
		} // end of the origin check
		// Read the form.
		if err := r.ParseForm(); err != nil {
			// Refuse.
			http.Error(w, "bad form", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the form check
		// The page token must match.
		if !tokenValid(token, r.PostFormValue("token")) {
			// Refuse.
			http.Error(w, "bad token", http.StatusForbidden)
			// Stop here.
			return
		} // end of the token check
		// The event number must be a plain whole number, so nothing else can be stored in the cookie.
		id := r.PostFormValue("id")
		// Check it.
		if _, err := strconv.ParseInt(id, 10, 64); err != nil || len(id) > 20 {
			// Refuse.
			http.Error(w, "bad notice", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the number check
		// Remember it in the browser.
		http.SetCookie(w, &http.Cookie{Name: noticeCookieName, Value: id, Path: "/", MaxAge: noticeCookieMaxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		// Back to the page.
		http.Redirect(w, r, "/", http.StatusSeeOther)
	} // end of the handler
} // end of noticeHandler
