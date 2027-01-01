package router

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/v2rayA/v2rayA/conf"
)

func TestListenerQueuesRequestsUntilServe(t *testing.T) {
	app := conf.GetEnvironmentConfig()
	addr, socket, web := app.Address, app.Socket, app.WebDir
	t.Cleanup(func() { app.Address, app.Socket, app.WebDir = addr, socket, web })
	app.Address, app.Socket = "127.0.0.1:0", ""
	app.WebDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(app.WebDir, "index.html"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	l, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	app.Address = l.Addr().String()
	if other, err := Listen(); err == nil {
		other.Close()
		t.Fatal("API port was not reserved")
	}
	c, err := net.DialTimeout("tcp", app.Address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := io.WriteString(c, "GET / HTTP/1.0\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	if _, err := c.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("premature response or closed connection: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- Run(l) }()
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	res, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	l.Close()
	<-done
	if res.StatusCode != http.StatusOK {
		t.Fatalf("queued request returned %s", res.Status)
	}
}

func TestHTTPServerTimeouts(t *testing.T) {
	server := newHTTPServer(http.NotFoundHandler())
	if server.ReadHeaderTimeout != 10*time.Second || server.IdleTimeout != 120*time.Second {
		t.Fatalf("timeouts = read header %v, idle %v", server.ReadHeaderTimeout, server.IdleTimeout)
	}
	if server.ReadTimeout != 0 {
		t.Fatalf("read timeout = %v, want zero for streaming endpoints", server.ReadTimeout)
	}
}
