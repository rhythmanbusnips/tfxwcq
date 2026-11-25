// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package v6

// DefaultConfig is the default config used for the version 6 portfolio providers upgrade
var DefaultConfig = []byte(`[
	{
		"name": "Ethplorer",
		"enabled": true
	},
	{
		"name": "XRPScan",
		"enabled": true
	},
	{
		"name": "CryptoID",
		"enabled": false,
		"apiKey": "Key"
	}
]`)
