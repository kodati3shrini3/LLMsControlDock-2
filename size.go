// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// net/http provides cookies, redirects and status codes.
	"net/http"
) // end of imports

// sizeCookieName is the name of the cookie that remembers the chosen text size in this browser (it holds only the word large; no cookie means Medium).
const sizeCookieName = "occ_size"

// sizeCookieMaxAge keeps the choice for one year, in seconds.
const sizeCookieMaxAge = 365 * 24 * 60 * 60

// sizeFromRequest reads the saved text size from the cookie: "large" when Large was chosen, otherwise "medium", which is the default (also for a missing, old or unknown value).
func sizeFromRequest(r *http.Request) string {
	// Look for the cookie.
	c, err := r.Cookie(sizeCookieName)
	// Only one saved value is known: Large.
	if err == nil && c.Value == "large" {
		// Large: the browser's own text size.
		return "large"
	} // end of the value check
	// Anything else is Medium, so a damaged cookie can never break the page.
	return "medium"
} // end of sizeFromRequest

// sizeHandler handles the POST that the text-size switch sends: it checks where the request came from, checks the page token, saves or clears the choice in a cookie and goes back to the page.
func sizeHandler(token string) http.HandlerFunc {
	// The handler itself.
	return func(w http.ResponseWriter, r *http.Request) {
		// A size form is tiny; refuse anything larger than 1 KB.
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		// The request must come from this monitor's own page.
		if !sameOrigin(r) {
			// Refuse without saying more.
			http.Error(w, "request did not come from this page", http.StatusForbidden)
			// Stop here.
			return
		} // end of the origin check
		// Read the form.
		if err := r.ParseForm(); err != nil {
			// A broken or too large form.
			http.Error(w, "bad form", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the form check
		// The page token proves the form came from a page this monitor made.
		if !tokenValid(token, r.PostFormValue("token")) {
			// Refuse.
			http.Error(w, "bad token", http.StatusForbidden)
			// Stop here.
			return
		} // end of the token check
		// Act on the choice.
		switch choice := r.PostFormValue("size"); choice {
		// Large is remembered.
		case "large":
			// Save the word large; the cookie is not readable by scripts and is never sent to other sites.
			http.SetCookie(w, &http.Cookie{Name: sizeCookieName, Value: "large", Path: "/", MaxAge: sizeCookieMaxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		// Medium is the default, so the saved choice is removed (Auto is the old word for the same).
		case "medium", "auto":
			// An empty value with a negative age deletes the cookie.
			http.SetCookie(w, &http.Cookie{Name: sizeCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		// Anything else is a mistake.
		default:
			// Refuse.
			http.Error(w, "unknown text size", http.StatusBadRequest)
			// Stop here.
			return
		} // end of the size choice
		// Go back to the main page; 303 makes the browser use GET, so a reload does not send the form again.
		http.Redirect(w, r, "/", http.StatusSeeOther)
	} // end of the handler
} // end of sizeHandler
