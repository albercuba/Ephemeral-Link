package transport

import (
	"crypto/tls"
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
