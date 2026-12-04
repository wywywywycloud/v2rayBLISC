package service

import (
	"testing"

	"github.com/v2rayA/v2rayA/conf"
)

func TestOpenWrtPackageVersion(t *testing.T) {
	for version, want := range map[string]string{
		"2026.11.28-r1.4a97ce6b02e0": "2026.11.28-r1",
		"2026.12.04-r12":             "2026.12.04-r12",
		"debug":                      "debug",
	} {
		if got := packageVersion(version); got != want {
			t.Errorf("packageVersion(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestOpenWrtNeverFallsBackToUpstream(t *testing.T) {
	old := conf.Distribution
	defer func() { conf.Distribution = old }()
	conf.Distribution = "blisc-openwrt"
	if OpenWrtUpdates() {
		t.Skip("a real OpenWrt helper is installed")
	}
	if found, remote, err := CheckUpdate(); err == nil || found || remote != "" {
		t.Fatal("missing updater must fail closed")
	}
}

func TestCheckUpdateBusy(t *testing.T) {
	checking.Store(true)
	defer checking.Store(false)
	if _, _, err := CheckUpdate(); err == nil {
		t.Fatal("concurrent check accepted")
	}
}
