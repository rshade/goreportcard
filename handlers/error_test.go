package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNotFoundPageAnalytics(t *testing.T) {
	saved := *googleAnalyticsKey
	t.Cleanup(func() { *googleAnalyticsKey = saved })
	gh := GRCHandler{AssetsFS: http.Dir("../assets")}

	for _, key := range []string{"", "G-TEST"} {
		*googleAnalyticsKey = key
		w := httptest.NewRecorder()
		gh.errorHandler(w, httptest.NewRequest("GET", "/no-such-page", nil), http.StatusNotFound)

		body := w.Body.String()
		if !strings.Contains(body, "</html>") {
			t.Fatalf("key %q: the 404 page did not render: %s", key, body)
		}
		if got, want := strings.Contains(body, "googletagmanager"), key != ""; got != want {
			t.Errorf("key %q: analytics on the 404 page = %v, want %v", key, got, want)
		}
	}
}
