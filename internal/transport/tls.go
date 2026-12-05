package transport

import (
	"crypto/tls"
	"net/http"
	"time"
)

const (
	ModePreferred = "preferred"
	ModeRequired  = "required"
)

// TLSConfig enables TLS 1.3 and prefers the standardized X25519+ML-KEM-768
// hybrid group. Preferred mode retains classical groups for interoperability;
// required mode refuses endpoints that do not support the hybrid group.
func TLSConfig(mode string) *tls.Config {
	curves := []tls.CurveID{tls.X25519MLKEM768}
	if mode != ModeRequired {
		curves = append(curves, tls.X25519, tls.CurveP256)
	}
	return &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: curves,
	}
}

func HTTPClient(timeout time.Duration, mode string) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: HTTPTransport(mode),
	}
}

func HTTPTransport(mode string) http.RoundTripper {
	return &http.Transport{
		Proxy:           http.ProxyFromEnvironment,
		TLSClientConfig: TLSConfig(mode),
	}
}
