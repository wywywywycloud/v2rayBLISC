package configure

import (
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/conf"
	"github.com/v2rayA/v2rayA/db"
)

func TestOpenWrtInitialProfileAndRestart(t *testing.T) {
	env := conf.GetEnvironmentConfig()
	oldDir, distribution := env.Config, conf.Distribution
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	env.Config, conf.Distribution = t.TempDir(), "blisc-openwrt"
	t.Cleanup(func() {
		_ = db.Close()
		env.Config, conf.Distribution = oldDir, distribution
	})
	if err := db.Open(); err != nil || !db.IsNewDB {
		t.Fatal("open fresh database", err)
	}
	if err := InitializeDefaults(); err != nil {
		t.Fatal(err)
	}
	s := GetSettingNotNil()
	if !s.ForwardKillSwitch || !s.AutoRestartCore || !s.SendHWID || !s.RouteOnly || s.NodeProbeMode != "proxy" || s.NodeProbeURL != "" ||
		s.Transparent != TransparentFollowRule || s.TransparentType != TransparentTproxy || s.RulePortMode != RoutingAMode ||
		s.TproxyExcludedInterfaces != "docker*,veth*,wg*,ppp*" || !s.IpForward || s.PortSharing || s.InboundSniffing != InboundSniffingHttpTLS {
		t.Fatalf("unexpected OpenWrt settings: %+v", s)
	}
	group, source := GetOutboundSetting(DefaultOutboundName), GetRoutingASource()
	if !group.AutoAdd || group.Type != RoundRobin || group.ProbeInterval != "600s" || group.ProbeURL != "https://www.gstatic.com/generate_204" {
		t.Fatalf("unexpected group: %+v", group)
	}
	if source.IntervalHours != 24 || !source.DirectUpdate || source.URL != "https://raw.githubusercontent.com/wywywywycloud/routinga-russia/refs/heads/main/routinga-ru.txt" ||
		!strings.Contains(GetRoutingA(), "ip(geoip:ru) -> direct") {
		t.Fatalf("missing Russia preset or update source: %+v", source)
	}
	s.AutoRestartCore = false
	s.ForwardKillSwitch = false
	s.SendHWID = false
	s.RouteOnly = false
	if err := SetSetting(s); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Open(); err != nil || db.IsNewDB || GetSettingNotNil().AutoRestartCore || GetSettingNotNil().ForwardKillSwitch || GetSettingNotNil().SendHWID || GetSettingNotNil().RouteOnly {
		t.Fatal("saved OpenWrt settings did not survive restart", err)
	}
	if err := db.Set("system", "setting", map[string]string{"transparentType": "redirect"}); err != nil {
		t.Fatal(err)
	}
	if s = GetSettingNotNil(); s.ForwardKillSwitch || s.AutoRestartCore || !s.SendHWID || !s.RouteOnly || s.TransparentType != TransparentRedirect {
		t.Fatal("upgrade from settings without an HWID preference")
	}
}
