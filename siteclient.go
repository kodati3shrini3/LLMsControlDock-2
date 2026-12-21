// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// errors makes the plain refusal reasons.
	"errors"
	// net decides whether an address in numbers is local or private.
	"net"
	// net/http provides the client and request types.
	"net/http"
	// strings compares host names in lower case.
	"strings"
	// time provides the limits below.
	"time"
) // end of imports

// siteMaxRedirects is how many redirects a reply of the public Ollama website or library may send us through; the real ones need none or one.
const siteMaxRedirects = 3

// siteClientTimeout is the backstop time limit of one request to the public website; every caller also sets a shorter limit of its own through its context.
const siteClientTimeout = 60 * time.Second

// siteClient is the one client for the public Ollama website and library (Find LLM and the check of a model name before a delete); it replaces Go's default client, which has no time limit and follows 10 redirects to any address, even from https to plain http.
var siteClient = &http.Client{Timeout: siteClientTimeout, CheckRedirect: siteRedirectPolicy}

// siteRedirectPolicy decides whether a redirect may be followed: at most siteMaxRedirects of them, never from https down to plain http, and never to this computer or a private network, so a reply from the internet cannot steer the program to a service on this side (such as Ollama itself).
func siteRedirectPolicy(req *http.Request, via []*http.Request) error {
	// Too many redirects.
	if len(via) > siteMaxRedirects {
		// Give up with a plain reason.
		return errors.New("more than 3 redirects")
	} // end of the count check
	// Only web addresses are followed.
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		// Refuse.
		return errors.New("redirect to something that is not a web address refused")
	} // end of the scheme check
	// A request that started on https must stay on https.
	if len(via) > 0 && via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
		// Refuse.
		return errors.New("redirect from https to http refused")
	} // end of the downgrade check
	// The name or number of the place it points to, in lower case.
	host := strings.ToLower(req.URL.Hostname())
	// This computer by name.
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		// Refuse.
		return errors.New("redirect to this computer refused")
	} // end of the name check
	// An address in numbers: this computer, a private network, a link-local or an unspecified address is refused.
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()) {
		// Refuse.
		return errors.New("redirect to a local or private address refused")
	} // end of the address check
	// Fine to follow.
	return nil
} // end of siteRedirectPolicy
