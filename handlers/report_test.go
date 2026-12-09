package handlers

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
)

func TestBaseURL(t *testing.T) {
	saved := *domain
	t.Cleanup(func() { *domain = saved })

	cases := []struct {
		name   string
		domain string
		tls    bool
		want   string
	}{
		{"request host over http", "", false, "http://grc.example:8000"},
		{"request host over https", "", true, "https://grc.example:8000"},
		{"-domain overrides the request", "report.example.com", false, "https://report.example.com"},
	}
	for _, tt := range cases {
		*domain = tt.domain
		r := httptest.NewRequest("GET", "http://grc.example:8000/report/github.com/foo/bar", nil)
		if tt.tls {
			r.TLS = &tls.ConnectionState{}
		}
		if got := baseURL(r); got != tt.want {
			t.Errorf("%s: baseURL = %q, want %q", tt.name, got, tt.want)
		}
	}
}
