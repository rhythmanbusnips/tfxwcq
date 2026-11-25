// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !udecimal_on

package orderbook

import "github.com/thrasher-corp/gocryptotrader/types/decimal"

func scaleExecutionAmount(amount decimal.Decimal) decimal.Decimal {
	return amount
}

func unscaleExecutionAmount(amount decimal.Decimal) decimal.Decimal {
	return amount
}
