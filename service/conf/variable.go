package conf

import (
	"time"
)

var (
	Version             = "debug"
	Distribution        = "upstream"
	FoundNew            = false
	RemoteVersion       = ""
	TickerUpdateGFWList *time.Ticker
)

func IsDebug() bool {
	return Version == "debug"
}
