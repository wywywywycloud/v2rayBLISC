package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/kernel/v2ray"
	"golang.org/x/sys/unix"
)

func TestNodeProbeRunningCore(t *testing.T) {
	testNodeProbeRealCore(t, true)
}

func TestProbeCoreMemory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOST_PROC", dir)
	env := conf.GetEnvironmentConfig()
	oldBin, oldDistribution := env.V2rayBin, conf.Distribution
	t.Cleanup(func() { env.V2rayBin, conf.Distribution = oldBin, oldDistribution })
	env.V2rayBin = "/bin/true"
	for _, tc := range []struct {
		distribution string
		availableKiB int
		wantStart    bool
	}{
		{"blisc-openwrt", 21532, false},
		{"blisc-openwrt", 40*1024 - 1, false},
		{"blisc-openwrt", 40 * 1024, true},
		{"upstream", 21532, true},
	} {
		conf.Distribution = tc.distribution
		data := fmt.Sprintf("MemTotal: 239564 kB\nMemAvailable: %d kB\n", tc.availableKiB)
		if err := os.WriteFile(filepath.Join(dir, "meminfo"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		stop, err := startProbeCore(context.Background(), &v2ray.Template{}, nil)
		if err == nil {
			stop()
		}
		if (err == nil) != tc.wantStart || (err != nil && !strings.Contains(err.Error(), "40 MiB")) {
			t.Errorf("%s with %d KiB available: %v", tc.distribution, tc.availableKiB, err)
		}
	}
}

func TestProbeCoreDiesWithParent(t *testing.T) {
	if bin := os.Getenv("V2RAYA_TEST_PROBE_PARENT"); bin != "" {
		conf.GetEnvironmentConfig().V2rayBin = bin
		stop, err := startProbeCore(context.Background(), &v2ray.Template{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		time.Sleep(30 * time.Second)
		return
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "probe")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho $$ > \"$TMPDIR/ready\"\nexec sleep 30\n"), 0700); err != nil {
		t.Fatal(err)
	}
	parent := exec.Command(os.Args[0], "-test.run=^TestProbeCoreDiesWithParent$")
	parent.Env = append(os.Environ(), "TMPDIR="+dir, "V2RAYA_TEST_PROBE_PARENT="+bin)
	parent.Stdout, parent.Stderr = os.Stdout, os.Stderr
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = parent.Process.Kill(); _ = parent.Wait() }()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		data, _ := os.ReadFile(filepath.Join(dir, "ready"))
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			continue
		}
		fd, err := unix.PidfdOpen(pid, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer unix.Close(fd)
		defer unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
		if err := parent.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		for until := time.Now().Add(3 * time.Second); time.Now().Before(until); {
			n, err := unix.Poll(poll, 100)
			if err == unix.EINTR {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			if n == 1 && poll[0].Revents&unix.POLLIN != 0 {
				return
			}
		}
		t.Fatal("probe survived its parent")
	}
	t.Fatal("probe did not start")
}
