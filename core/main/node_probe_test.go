//go:build linux

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/outbound"
)

func TestProbeUsesOnlyRequestedOutbound(t *testing.T) {
	server, err := core.StartInstance("json", []byte(`{"outbounds":[{"protocol":"blackhole","tag":"blocked"},{"protocol":"freedom","tag":"chosen"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	socket := t.TempDir() + "/probe"
	listener, err := listenForProbes(server, socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	manager := server.GetFeature(outbound.ManagerType()).(outbound.Manager)
	chosen := manager.GetHandler("chosen")
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer target.Close()
	for _, tc := range []struct {
		name, tag, config string
		ready             bool
	}{
		{"active", "chosen", "", true},
		{"missing", "unknown", "", false},
		{"candidate", "", `{"outbounds":[{"protocol":"freedom","tag":"blocked"}]}`, true},
		{"invalid", "", `{"outbounds":[]}`, false},
		{"reused", "chosen", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := net.Dial("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			client.SetDeadline(time.Now().Add(5 * time.Second))
			header, err := json.Marshal(struct {
				Address, Tag string
				Config       json.RawMessage `json:",omitempty"`
			}{target.Listener.Addr().String(), tc.tag, json.RawMessage(tc.config)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.Write(header); err != nil {
				t.Fatal(err)
			}
			var ack [1]byte
			_, err = io.ReadFull(client, ack[:])
			if !tc.ready {
				if err != io.EOF {
					t.Fatalf("expected refusal, got %v, %v", ack, err)
				}
				return
			}
			if err != nil || ack[0] != 1 {
				t.Fatalf("ack: %v, %v", ack, err)
			}
			if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"); err != nil {
				t.Fatal(err)
			}
			res, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 204 {
				t.Fatal(res.Status)
			}
			if manager.GetHandler("chosen") != chosen || manager.GetDefaultHandler().Tag() != "blocked" || len(manager.ListHandlers(context.Background())) != 2 {
				t.Fatal("probe modified active handlers")
			}
		})
	}
}
