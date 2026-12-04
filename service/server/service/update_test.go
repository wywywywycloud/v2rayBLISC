package service

import (
	"net/http"
	"testing"

	"github.com/v2rayA/v2rayA/conf"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckUpdateWithoutDistributionFlag(t *testing.T) {
	if OpenWrtUpdates() {
		t.Skip("real package helper installed")
	}
	old, client := conf.Distribution, http.DefaultClient
	defer func() { conf.Distribution, http.DefaultClient = old, client }()
	conf.Distribution = "upstream"
	http.DefaultClient = &http.Client{Transport: updateTransport(func(r *http.Request) (*http.Response, error) {
		t.Fatalf("unexpected request to %s", r.URL.Host)
		return nil, nil
	})}
	if _, _, err := CheckUpdate(); err == nil {
		t.Fatal("missing helper must fail closed")
	}
}
