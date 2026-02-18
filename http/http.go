package httpclient

import (
	"crypto/tls"
	"net/http"
	"time"
)

// NewHTTPClient returns an *http.Client. If skipTLS is true, TLS verification is disabled.
func NewHTTPClient(skipTLS bool) *http.Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: skipTLS},
	}
	return &http.Client{Transport: tr, Timeout: 30 * time.Second}
}
