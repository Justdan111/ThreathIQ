package config

import (
	"bytes"
	"testing"
)

func TestLoadIsSafeByDefault(t *testing.T) {
	for _, k := range []string{"APP_ENV", "JWT_SECRET", "PROXY_HOPS"} {
		t.Setenv(k, "")
	}
	a, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Load()
	if len(a.JWTSecret) < 32 || bytes.Equal(a.JWTSecret, b.JWTSecret) {
		t.Error("without a setting, the signing secret must be random")
	}
	if a.ProxyHops != 0 {
		t.Error("forwarded addresses must not be trusted unless asked for")
	}
	for _, mode := range []string{"production", "prod"} {
		t.Setenv("APP_ENV", mode)
		if _, err := Load(); err == nil {
			t.Errorf("APP_ENV=%s must not start without its settings", mode)
		}
	}
}
