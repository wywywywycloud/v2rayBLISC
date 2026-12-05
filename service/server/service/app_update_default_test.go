package service

import "testing"

func TestInitialAppUpdatePreference(t *testing.T) {
	dir := t.TempDir() + "/state/"
	if err := initAppUpdate(dir); err != nil || updateValue(dir+"enabled") != "1" {
		t.Fatal("missing fresh install default", err)
	}
	if err := setAppUpdate(dir, false); err != nil {
		t.Fatal(err)
	}
	if err := initAppUpdate(dir); err != nil || updateValue(dir+"enabled") != "0" {
		t.Fatal("overwrote disabled preference", err)
	}
}
