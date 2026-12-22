package configure

type ObservatoryType string

func (t ObservatoryType) String() string {
	return string(t)
}

const (
	LeastPing  ObservatoryType = "leastping"
	LeastLoad  ObservatoryType = "leastload"
	RoundRobin ObservatoryType = "roundrobin"
	Random     ObservatoryType = "random"
)

type OutboundSetting struct {
	AutoAdd       bool            `json:"autoAdd"`
	ProbeURL      string          `json:"probeURL"`
	ProbeInterval string          `json:"probeInterval"`
	Type          ObservatoryType `json:"type"`
	// Selected is the share link of the member the group routes through
	// alone. Only an explicit empty selection enables balancing. A vanished
	// pin blocks the group until it returns or the user changes selection.
	Selected string `json:"selected,omitempty"`
}

// Keep an explicit route even when a group currently has no usable member.
func (s OutboundSetting) NeedsRoute() bool { return s.AutoAdd || s.Selected != "" }

func HasRequiredRoute() bool {
	for _, name := range GetOutbounds() {
		if GetOutboundSetting(name).NeedsRoute() {
			return true
		}
	}
	return false
}

func HasAutomaticGroup() bool {
	for _, name := range GetOutbounds() {
		if GetOutboundSetting(name).AutoAdd {
			return true
		}
	}
	return false
}

// DefaultOutboundSetting returns an OutboundSetting with default values.
func DefaultOutboundSetting() OutboundSetting {
	return OutboundSetting{
		ProbeURL:      DefaultProbeURL,
		ProbeInterval: DefaultProbeInterval,
		Type:          ObservatoryType(DefaultOutboundType),
	}
}
