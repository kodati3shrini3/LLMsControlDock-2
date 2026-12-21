// Package main tells Go that this folder builds into a runnable program.
package main

import ( // import lists the standard-library packages this file uses.
	// net/http provides the web server type.
	"net/http"
	// time provides the durations of the limits below.
	"time"
) // end of imports

// serverReadHeaderTimeout is how long a client may take to send its request headers before the connection is dropped (a client that sends them one byte at a time would otherwise hold a connection open).
const serverReadHeaderTimeout = 5 * time.Second

// serverReadTimeout is how long a client may take to send the whole request, headers and body; the forms of this program are tiny, so 30 seconds is generous.
const serverReadTimeout = 30 * time.Second

// serverIdleTimeout is how long a kept-open connection may sit unused before it is closed, so idle clients cannot pile up.
const serverIdleTimeout = 2 * time.Minute

// serverMaxHeaderBytes is the largest request header the server reads (64 KiB, instead of Go's default of 1 MiB); it is above what browsers send for this page, even with other programs' cookies on the same host name.
const serverMaxHeaderBytes = 64 << 10

// newServer describes the web server: where it listens and which handler answers, with the limits above.
// There is deliberately no write timeout: loading a model, a speed test and a comparison can keep a reply open for minutes, and a write timeout would cut them off.
func newServer(addr string, h http.Handler) *http.Server {
	// Hand back the description; the caller starts it.
	return &http.Server{
		// Where to listen.
		Addr: addr,
		// Who answers.
		Handler: h,
		// The limit on the request headers' arrival.
		ReadHeaderTimeout: serverReadHeaderTimeout,
		// The limit on the whole request's arrival.
		ReadTimeout: serverReadTimeout,
		// The limit on an unused kept-open connection.
		IdleTimeout: serverIdleTimeout,
		// The limit on the size of the request headers.
		MaxHeaderBytes: serverMaxHeaderBytes,
	} // end of the description
} // end of newServer
