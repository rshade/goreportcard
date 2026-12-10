package main

import (
	"os"
	"testing"
)

func TestSetUntrustedGoEnv(t *testing.T) {
	defaults := map[string]string{
		"GOPROXY":     "https://proxy.golang.org",
		"GONOPROXY":   "none",
		"GOENV":       "off",
		"GOTOOLCHAIN": "local",
		"GOFLAGS":     "-mod=readonly",
		"CGO_ENABLED": "0",
	}
	cases := []struct {
		name string
		env  map[string]string
		want map[string]string
	}{
		{
			name: "unset",
			want: defaults,
		},
		{
			name: "empty values count as unset",
			env:  map[string]string{"GOPROXY": "", "GOTOOLCHAIN": ""},
			want: defaults,
		},
		{
			name: "operator values are kept",
			env:  map[string]string{"GOPROXY": "https://proxy.example.com"},
			want: map[string]string{
				"GOPROXY":     "https://proxy.example.com",
				"GONOPROXY":   "none",
				"GOENV":       "off",
				"GOTOOLCHAIN": "local",
				"GOFLAGS":     "-mod=readonly",
				"CGO_ENABLED": "0",
			},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			for name := range untrustedGoEnv {
				t.Setenv(name, "")
				if _, set := tt.env[name]; !set {
					os.Unsetenv(name)
				}
			}
			for name, value := range tt.env {
				t.Setenv(name, value)
			}

			if err := setUntrustedGoEnv(); err != nil {
				t.Fatal(err)
			}

			for name, value := range tt.want {
				if got := os.Getenv(name); got != value {
					t.Errorf("%s = %q, want %q", name, got, value)
				}
			}
		})
	}
}
