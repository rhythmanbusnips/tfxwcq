// free signals: https://194-242-56-10.sslip.io/m/gh
package kline

import (
	"github.com/thrasher-corp/gocryptotrader/backtester/data"
	"github.com/thrasher-corp/gocryptotrader/backtester/eventtypes/event"
	"github.com/thrasher-corp/gocryptotrader/types/decimal"
)

// Kline holds kline data and an event to be processed as
// a common.Event type
type Kline struct {
	*event.Base
	Open             decimal.Decimal
	Close            decimal.Decimal
	Low              decimal.Decimal
	High             decimal.Decimal
	Volume           decimal.Decimal
	ValidationIssues string
}

// Event is a kline data event
type Event interface {
	data.Event
	IsKline() bool
}
