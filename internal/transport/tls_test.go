package transport

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTLSConfigPrefersHybridWithFallback(t *testing.T) {
	cfg := TLSConfig(ModePreferred)
	if cfg.MinVersion != tls.VersionTLS13 {
		t.Fatalf("MinVersion = %d, want TLS 1.3", cfg.MinVersion)
	}
	if len(cfg.CurvePreferences) != 3 || cfg.CurvePreferences[0] != tls.X25519MLKEM768 {
		t.Fatalf("CurvePreferences = %#v, want hybrid first with fallback", cfg.CurvePreferences)
	}
}

func TestTLSConfigRequiredAllowsOnlyHybrid(t *testing.T) {
	cfg := TLSConfig(ModeRequired)
	if len(cfg.CurvePreferences) != 1 || cfg.CurvePreferences[0] != tls.X25519MLKEM768 {
		t.Fatalf("CurvePreferences = %#v, want only hybrid group", cfg.CurvePreferences)
	}
}

func TestRequiredTLSNegotiatesHybridLocally(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	config := TLSConfig(ModeRequired)
	config.RootCAs = roots
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: config}}
	defer client.CloseIdleConnections()

	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("required hybrid TLS request failed: %v", err)
	}
	defer response.Body.Close()
	if response.TLS == nil {
		t.Fatal("request did not expose TLS connection state")
	}
	if response.TLS.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("negotiated TLS group = %v, want X25519MLKEM768", response.TLS.CurveID)
	}
}
