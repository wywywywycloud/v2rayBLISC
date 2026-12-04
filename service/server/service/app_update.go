package service

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"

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
	if conf.Distribution != "blisc-openwrt" {
		return false
	}
	_, err := os.Stat(updateTool)
	return err == nil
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

func AppUpdateStatus() map[string]any {
	return map[string]any{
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

func SetAppUpdate(enabled bool) error {
	if err := os.MkdirAll(updateDir, 0700); err != nil {
		return err
	}
	value := "0"
	if enabled {
		value = "1"
	}
	return os.WriteFile(updateDir+"enabled", []byte(value), 0600)
}

func CheckUpdate() (found bool, remote string, err error) {
	if !checking.CompareAndSwap(false, true) {
		return false, "", errors.New("update check in progress")
	}
	defer checking.Store(false)
	if conf.Distribution == "blisc-openwrt" {
		if !OpenWrtUpdates() {
			return false, "", errors.New("missing OpenWrt update helper")
		}
		action := "check"
		if configure.GetSettingNotNil().ForwardKillSwitch {
			action = "check-guarded"
		}
		err = exec.Command(updateTool, action).Run()
		remote = updateValue("/var/run/v2rayblisc-update/remote")
		found = updateValue("/var/run/v2rayblisc-update/available") == "1"
	} else {
		found, remote, err = checkUpstream()
	}
	if err == nil {
		release.Lock()
		release.found, release.remote = found, remote
		release.Unlock()
	}
	return
}
