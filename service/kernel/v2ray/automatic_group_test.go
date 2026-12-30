package v2ray

import (
	"testing"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func TestEmptyAutomaticGroupDoesNotFallThrough(t *testing.T) {
	checkBlockedGroup(t, true, "")
}

func TestMissingPinDoesNotFallThrough(t *testing.T) {
	checkBlockedGroup(t, false, "socks5://gone:1080")
}

func checkBlockedGroup(t *testing.T, automatic bool, selected string) {
	t.Helper()
	previous := configure.GetOutboundSetting("proxy")
	t.Cleanup(func() { _ = configure.SetOutboundSetting("proxy", previous) })
	setting := configure.DefaultOutboundSetting()
	setting.AutoAdd = automatic
	setting.Selected = selected
	if err := configure.SetOutboundSetting("proxy", setting); err != nil {
		t.Fatal(err)
	}
	tmpl := NewEmptyTemplate(configure.GetSettingNotNil())
	defer tmpl.Close()
	data := NewServerData([]serverInfo{{Info: &serverObj.SOCKS{Server: "127.0.0.1", Port: 1080, Protocol: "socks5", Name: "other"}, OutboundName: "other"}})
	if _, _, err := tmpl.resolveOutbounds(data); err != nil {
		t.Fatal(err)
	}
	if tmpl.Outbounds[0].Tag != "proxy" || tmpl.Outbounds[0].Protocol != "blackhole" {
		t.Fatalf("empty automatic group falls through: %+v", tmpl.Outbounds)
	}
	for _, tag := range []string{"other", "direct"} {
		found := false
		for _, out := range tmpl.Outbounds {
			if out.Tag == tag && out.Protocol != "blackhole" {
				found = true
			}
		}
		if !found {
			t.Fatalf("unrelated outbound %s was blocked", tag)
		}
	}
}

func TestAutomaticPinUsesOriginalLink(t *testing.T) {
	previous := configure.GetOutboundSetting("proxy")
	t.Cleanup(func() { _ = configure.SetOutboundSetting("proxy", previous) })
	node := &serverObj.SOCKS{Server: "127.0.0.1", Port: 1080, Protocol: "socks5", Name: "shared"}
	setting := configure.DefaultOutboundSetting()
	setting.AutoAdd = true
	setting.Selected = node.ExportToURL()
	if err := configure.SetOutboundSetting("proxy", setting); err != nil {
		t.Fatal(err)
	}
	data := NewServerData([]serverInfo{{Info: node, OutboundName: "proxy"}})
	// NewServerData deduplicates display names after indexing the original links.
	node.SetName("shared(2)")
	tmpl := NewEmptyTemplate(configure.GetSettingNotNil())
	defer tmpl.Close()
	if _, _, err := tmpl.resolveOutbounds(data); err != nil {
		t.Fatal(err)
	}
	for _, out := range tmpl.Outbounds {
		if out.Tag == "proxy" {
			if out.Optional {
				t.Fatal("renaming a pinned node made it optional")
			}
			return
		}
	}
	t.Fatal("missing proxy")
}
