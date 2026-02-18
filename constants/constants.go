package constants

import "os"

// APIHost returns the API host and checks ENZONA_API_HOST at runtime to allow tests to override it.
func APIHost() string {
	if v := os.Getenv("ENZONA_API_HOST"); v != "" {
		return v
	}
	return "https://api.enzona.net"
}

const (
	PaymentPath = "/payment/v1.0.0/payments"
	TokenPath   = "/token"
	Scope       = "payment"
)
