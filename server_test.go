// Package main tells Go that this test file belongs to the same program as server.go.
package main

import ( // import lists the packages this test file uses.
	// bufio reads the first line of a raw reply.
	"bufio"
	// context stops the test server at the end.
	"context"
	// net opens the listener and the raw connection.
	"net"
	// net/http provides the handler type and status codes.
	"net/http"
	// strings builds the oversized header and checks the reply line.
	"strings"
	// testing is Go's test framework.
	"testing"
	// time sets the deadline of the raw connection.
	"time"
) // end of imports

// TestNewServerLimits checks that every limit of the web server is set, and that the write timeout is left out on purpose.
func TestNewServerLimits(t *testing.T) {
	// A server with a handler that does nothing.
	s := newServer("127.0.0.1:0", http.NotFoundHandler())
	// The three time limits must be set and sensible.
	if s.ReadHeaderTimeout <= 0 || s.ReadHeaderTimeout > 10*time.Second {
		// Report it.
		t.Errorf("ReadHeaderTimeout = %v", s.ReadHeaderTimeout)
	} // end of the header-time check
	// The whole request limit.
	if s.ReadTimeout < s.ReadHeaderTimeout || s.ReadTimeout > time.Minute {
		// Report it.
		t.Errorf("ReadTimeout = %v", s.ReadTimeout)
	} // end of the read-time check
	// The idle limit.
	if s.IdleTimeout <= 0 || s.IdleTimeout > 5*time.Minute {
		// Report it.
		t.Errorf("IdleTimeout = %v", s.IdleTimeout)
	} // end of the idle check
	// The header size limit: above what a browser sends, far below Go's default of 1 MiB.
	if s.MaxHeaderBytes < 16<<10 || s.MaxHeaderBytes > 128<<10 {
		// Report it.
		t.Errorf("MaxHeaderBytes = %d", s.MaxHeaderBytes)
	} // end of the size check
	// A write timeout would cut off a long model load, so it stays off.
	if s.WriteTimeout != 0 {
		// Report it.
		t.Errorf("WriteTimeout = %v, want none", s.WriteTimeout)
	} // end of the write check
} // end of TestNewServerLimits

// rawStatus sends one raw request to the server and returns the first line of the reply.
func rawStatus(t *testing.T, addr, request string) string {
	// Mark this as a helper.
	t.Helper()
	// Connect.
	conn, err := net.Dial("tcp", addr)
	// No connection means the test is wrong.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the dial check
	// Close it at the end.
	defer conn.Close()
	// Never wait longer than a few seconds.
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	// Send the request; a refused oversized request may close the connection before everything is sent, which is fine.
	_, _ = conn.Write([]byte(request))
	// Read the first line of the reply.
	line, _ := bufio.NewReader(conn).ReadString('\n')
	// Hand it back.
	return line
} // end of rawStatus

// TestServerRefusesHugeHeaders checks with a real connection that a request with a 200 KiB header is refused and that a normal request still works.
func TestServerRefusesHugeHeaders(t *testing.T) {
	// A handler that answers 200 to anything that reaches it.
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	// Listen on a free port of this computer.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	// No port means the test cannot run.
	if err != nil {
		// Stop.
		t.Fatal(err)
	} // end of the listen check
	// The server with the real limits.
	srv := newServer(ln.Addr().String(), ok)
	// Serve in the background.
	go func() { _ = srv.Serve(ln) }()
	// Stop it at the end.
	defer func() { _ = srv.Shutdown(context.Background()) }()
	// A normal request works.
	if got := rawStatus(t, ln.Addr().String(), "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\n\r\n"); !strings.Contains(got, "200") {
		// Report it.
		t.Errorf("normal request: %q", got)
	} // end of the normal check
	// A request with a header of 200 KiB is refused with 431 (header fields too large).
	huge := "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\nX-Big: " + strings.Repeat("a", 200<<10) + "\r\nConnection: close\r\n\r\n"
	// Send it.
	if got := rawStatus(t, ln.Addr().String(), huge); !strings.Contains(got, "431") {
		// Report it.
		t.Errorf("huge header: %q", got)
	} // end of the huge check
} // end of TestServerRefusesHugeHeaders
