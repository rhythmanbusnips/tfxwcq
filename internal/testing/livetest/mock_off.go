// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build mock_test_off

package livetest

// Mock is false under the mock_test_off tag, so tests call the live APIs they otherwise stand in for
const Mock = false
