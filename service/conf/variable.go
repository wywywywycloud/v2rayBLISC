package conf

import (
	"time"
)

var (
	Version             = "debug"
	Distribution        = "upstream"
	TickerUpdateGFWList *time.Ticker
)

func IsDebug() bool {
	return Version == "debug"
}
