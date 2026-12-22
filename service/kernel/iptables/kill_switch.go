package iptables

import (
	"fmt"
	"strings"

	"github.com/v2rayA/v2rayA/db/configure"
)

// TProxy delivers intercepted packets locally. A packet that reaches FORWARD
// instead must not escape when the listener or the policy route disappears.
// Keep this table independent of the core's setup and teardown transactions.
func SetForwardKillSwitch(enabled bool, groups configure.TproxyWhiteIpGroups) error {
	return setForwardGuard("v2raya_guard", enabled, groups)
}

// Keep the short-lived reload guard separate from the user's Kill Switch.
// A failed start must leave it in place through a rollback or a retry.
func SetReloadGuard(enabled bool) error {
	var groups configure.TproxyWhiteIpGroups
	if enabled {
		groups = configure.GetTproxyWhiteIpGroups()
	}
	return setForwardGuard("v2raya_reload", enabled, groups)
}

func setForwardGuard(table string, enabled bool, groups configure.TproxyWhiteIpGroups) error {
	var v4, v6 []string
	if enabled {
		if !IsNft() {
			return fmt.Errorf("the forwarding kill switch requires nftables")
		}
		var err error
		v4, v6, err = whiteListIPs(groups)
		if err != nil {
			return err
		}
	}
	return executeCommandWithInput("nft", []string{"-f", "-"}, forwardRules(table, enabled, v4, v6))
}

func forwardRules(table string, enabled bool, v4, v6 []string) string {
	// One atomic batch, including when the table does not yet exist.
	reset := fmt.Sprintf("add table inet %[1]s\ndelete table inet %[1]s\n", table)
	if !enabled {
		return reset
	}
	var b strings.Builder
	b.WriteString(reset + "table inet " + table + " {\n")
	for _, set := range []struct {
		name, typ string
		ips       []string
	}{{"direct4", "ipv4_addr", v4}, {"direct6", "ipv6_addr", v6}} {
		if len(set.ips) > 0 {
			fmt.Fprintf(&b, "set %s { type %s; flags interval; auto-merge; elements = { %s }; }\n", set.name, set.typ, strings.Join(set.ips, ", "))
		}
	}
	b.WriteString("chain guard {\ntype filter hook forward priority -10; policy accept;\nct direction reply return\n")
	if len(v4) > 0 {
		b.WriteString("ip daddr @direct4 return\n")
	}
	if len(v6) > 0 {
		b.WriteString("ip6 daddr @direct6 return\n")
	}
	b.WriteString("meta l4proto { tcp, udp } counter drop\n}\n}\n")
	return b.String()
}
