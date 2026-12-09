package main

import (
	"os"
	"testing"
)

func TestSetUntrustedGoEnv(t *testing.T) {
	t.Setenv("GOPROXY", "https://proxy.example.com")
	for _, name := range []string{"GOTOOLCHAIN", "GOFLAGS"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}

	if err := setUntrustedGoEnv(); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"GOPROXY":     "https://proxy.example.com",
		"GOTOOLCHAIN": "local",
		"GOFLAGS":     "-mod=readonly",
	}
	for name, value := range want {
		if got := os.Getenv(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}
