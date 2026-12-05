package configure

import (
	_ "embed"

	"github.com/v2rayA/v2rayA/conf"
)

//go:embed routinga-ru.txt
var initialRussiaRules string

// InitializeDefaults is called only for a new database, after legacy migration checks.
func InitializeDefaults() error {
	cfg := New()
	if conf.Distribution != "blisc-openwrt" {
		return storeConfigure(cfg)
	}
	cfg.Setting.SendHWID = true
	cfg.Setting.NodeProbeMode = "proxy"
	cfg.Setting.RulePortMode = RoutingAMode
	cfg.Setting.Transparent = TransparentFollowRule
	cfg.Setting.TransparentType = TransparentTproxy
	cfg.Setting.TproxyExcludedInterfaces = defaultTproxyExcludedInterfaces(true)
	cfg.Setting.IpForward = true
	cfg.Setting.ForwardKillSwitch = true
	cfg.Setting.AutoRestartCore = true
	cfg.Setting.InboundSniffing = InboundSniffingHttpTLS
	cfg.Setting.RouteOnly = true
	cfg.RoutingA = &initialRussiaRules
	cfg.RoutingASource = RoutingASource{
		URL:           "https://raw.githubusercontent.com/wywywywycloud/routinga-russia/refs/heads/main/routinga-ru.txt",
		DirectUpdate:  true,
		IntervalHours: 24,
	}
	if err := storeConfigure(cfg); err != nil {
		return err
	}
	return SetOutboundSetting(DefaultOutboundName, OutboundSetting{
		AutoAdd:       true,
		ProbeURL:      DefaultProbeURL,
		ProbeInterval: "600s",
		Type:          RoundRobin,
	})
}
