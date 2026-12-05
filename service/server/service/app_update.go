package service

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/db/configure"
)

const updateDir = "/etc/v2rayblisc-update/"
const updateTool = "/usr/libexec/v2rayblisc-update"

var checking atomic.Bool
var release struct {
	sync.RWMutex
	found  bool
	remote string
}

func OpenWrtUpdates() bool {
	info, err := os.Stat(updateTool)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func UpdateVersion() (bool, string) {
	release.RLock()
	defer release.RUnlock()
	return release.found, release.remote
}

func updateValue(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

var guardDrop = regexp.MustCompile(`meta l4proto \{ (tcp, udp|udp, tcp|6, 17|17, 6) \} counter( packets [0-9]+ bytes [0-9]+)? drop\b`)

func updateGuardStatus() string {
	if !configure.GetSettingNotNil().ForwardKillSwitch {
		return "off"
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	rules, err := exec.CommandContext(ctx, "nft", "list", "chain", "inet", "v2raya_guard", "guard").Output()
	if err != nil || !strings.Contains(string(rules), "hook forward") || !guardDrop.Match(rules) {
		return "unknown"
	}
	return "on"
}

func AppUpdateStatus() map[string]any {
	return map[string]any{
		"guard":   updateGuardStatus(),
		"enabled": updateValue(updateDir+"enabled") == "1",
		"current": packageVersion(conf.Version),
		"remote":  updateValue("/var/run/v2rayblisc-update/remote"),
		"checked": updateValue("/var/run/v2rayblisc-update/checked"),
		"status":  updateValue("/var/run/v2rayblisc-update/status"),
		"result":  updateValue(updateDir + "result"),
	}
}

func packageVersion(version string) string {
	date, r, ok := strings.Cut(version, "-r")
	if !ok {
		return version
	}
	n, _, _ := strings.Cut(r, ".")
	return date + "-r" + n
}

// InitAppUpdate preserves a separately restored preference on first boot.
func InitAppUpdate() error {
	return initAppUpdate(updateDir)
}

func initAppUpdate(dir string) error {
	if _, err := os.Lstat(dir + "enabled"); !os.IsNotExist(err) {
		return err
	}
	return setAppUpdate(dir, true)
}

func SetAppUpdate(enabled bool) error {
	return setAppUpdate(updateDir, enabled)
}

func setAppUpdate(dir string, enabled bool) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	value := "0"
	if enabled {
		value = "1"
	}
	return os.WriteFile(dir+"enabled", []byte(value), 0600)
}

func CheckUpdate() (bool, string, error) {
	return CheckAppUpdate(false)
}

func CheckAppUpdate(installOnce bool) (found bool, remote string, err error) {
	if !checking.CompareAndSwap(false, true) {
		return false, "", errors.New("update check in progress")
	}
	defer checking.Store(false)
	if !OpenWrtUpdates() {
		return false, "", errors.New("missing OpenWrt update helper")
	}
	action := "check"
	if configure.GetSettingNotNil().ForwardKillSwitch {
		action = "check-guarded"
	}
	cmd := exec.Command(updateTool, action)
	if installOnce {
		cmd.Args = append(cmd.Args, "once")
	}
	err = cmd.Run()
	remote = updateValue("/var/run/v2rayblisc-update/remote")
	found = updateValue("/var/run/v2rayblisc-update/available") == "1"
	if err == nil {
		release.Lock()
		release.found, release.remote = found, remote
		release.Unlock()
	}
	return
}
