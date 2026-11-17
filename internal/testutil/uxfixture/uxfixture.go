// Package uxfixture is the target the UX steward is tried on: the static
// site in testdata/ux-fixture and a file server for it that keeps the serve
// contract (docs/ux-steward.md). The site reproduces, with neutral content,
// two screens that overload a person (a reply with twelve actions under it,
// and a table buried under its own chrome) and one that does not.
//
// The server is the fixture's `steward.serve_command`: it listens on
// 127.0.0.1:$SC_UX_PORT, serves the directory it was started in, stays in
// the foreground and exits on SIGTERM. scripts/demo/uxfixture is the
// command; tests run [Serve] in a helper process.
package uxfixture

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// PortEnv is the variable the serve contract passes the port in.
const PortEnv = "SC_UX_PORT"

// Host is the only address the server listens on.
const Host = "127.0.0.1"

// Pages are the fixture's HTML pages, and FlowsFile the file that describes
// the journeys through them.
var (
	Pages     = []string{"index.html", "chat.html", "object.html", "clear.html"}
	FlowsFile = "flows.md"
)

// Dir returns the absolute path of testdata/ux-fixture in this checkout.
func Dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "ux-fixture")
}

// Handler serves the files under dir. "/" is index.html.
func Handler(dir string) http.Handler {
	return http.FileServer(http.Dir(dir))
}

// Addr is the address the serve contract asks for: Host and the port in
// PortEnv.
func Addr() (string, error) {
	port := os.Getenv(PortEnv)
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("%s is %q, not a port: start this through sc (sc demo), or set it yourself", PortEnv, port)
	}
	return net.JoinHostPort(Host, port), nil
}

// Serve serves dir on addr until ctx ends. ready, when not nil, is called
// with the base URL once the listener is open.
func Serve(ctx context.Context, addr, dir string, ready func(baseURL string)) error {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s is not a directory to serve", dir)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: Handler(dir), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if ready != nil {
		ready("http://" + ln.Addr().String())
	}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
