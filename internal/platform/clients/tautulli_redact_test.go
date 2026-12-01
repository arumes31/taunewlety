package clients

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const secretAPIKey = "s3cr3t-tautulli-api-key"

// TestTautulliClient_ErrorsRedactAPIKey verifies that a transport error, which
// wraps the full request URL, never carries the API key to a caller or a log.
func TestTautulliClient_ErrorsRedactAPIKey(t *testing.T) {
	// A host that cannot resolve forces a *url.Error wrapping the full URL.
	client := NewTautulliClient("http://taunewlety-invalid-host.invalid", secretAPIKey)

	calls := []struct {
		name string
		run  func() error
	}{
		{"GetRecentlyAdded", func() error { _, err := client.GetRecentlyAdded(1); return err }},
		{"GetWatchHistory", func() error { _, err := client.GetWatchHistory("1"); return err }},
		{"GetTopWatched", func() error { _, err := client.GetTopWatched(1); return err }},
		{"GetTopGenres", func() error { _, err := client.GetTopGenres(1); return err }},
		{"GetHomeStatsAll", func() error { _, err := client.GetHomeStatsAll(1); return err }},
	}

	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			err := c.run()
			if err == nil {
				t.Fatal("expected a transport error")
			}
			if strings.Contains(err.Error(), secretAPIKey) {
				t.Errorf("API key leaked in error: %v", err)
			}
			if !strings.Contains(err.Error(), "[REDACTED]") {
				t.Errorf("expected the key to be replaced with a redaction marker, got: %v", err)
			}
		})
	}
}

func TestTautulliClient_RedactErr(t *testing.T) {
	client := NewTautulliClient("http://example.com", secretAPIKey)

	t.Run("Nil error passes through", func(t *testing.T) {
		if got := client.redactErr(nil); got != nil {
			t.Errorf("expected nil, got %v", got)
		}
	})

	t.Run("Unrelated error is returned unchanged", func(t *testing.T) {
		original := errors.New("connection refused")
		if got := client.redactErr(original); got != original {
			t.Errorf("expected the original error instance, got %v", got)
		}
	})

	t.Run("Empty API key is a no-op", func(t *testing.T) {
		bare := NewTautulliClient("http://example.com", "")
		original := errors.New("some error")
		if got := bare.redactErr(original); got != original {
			t.Errorf("expected the original error instance, got %v", got)
		}
	})

	t.Run("Key is replaced", func(t *testing.T) {
		got := client.redactErr(errors.New("GET http://x/api/v2?apikey=" + secretAPIKey + " failed"))
		if strings.Contains(got.Error(), secretAPIKey) {
			t.Errorf("API key survived redaction: %v", got)
		}
		if !strings.Contains(got.Error(), "[REDACTED]") {
			t.Errorf("expected a redaction marker, got: %v", got)
		}
	})
}

func TestMediaTypeForStat(t *testing.T) {
	tests := map[string]string{
		"top_movies": "movie",
		"top_tv":     "show",
		"top_genres": "",
		"other":      "",
		"":           "",
	}
	for statID, want := range tests {
		if got := mediaTypeForStat(statID); got != want {
			t.Errorf("mediaTypeForStat(%q) = %q, want %q", statID, got, want)
		}
	}
}

// A non-2xx body is truncated and never carries the API key into the error.
func TestTautulliClient_ErrorBodyBoundedAndRedacted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad request for " + r.URL.String() + strings.Repeat("x", 1<<20)))
	}))
	defer srv.Close()

	_, err := NewTautulliClient(srv.URL, secretAPIKey).GetRecentlyAdded(1)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), secretAPIKey) {
		t.Errorf("API key leaked in error")
	}
	if len(err.Error()) > maxErrorBodyBytes+200 {
		t.Errorf("error body not bounded: %d bytes", len(err.Error()))
	}
}

// The key is redacted even when it straddles the truncation point or is
// query-encoded.
func TestTautulliClient_ErrorBodyRedactsAtBoundaryAndEncoded(t *testing.T) {
	const key = "k+y/with=chars-0123456789"
	for _, leak := range []string{key, url.QueryEscape(key)} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			// Full copies first (redaction shortens them), then one cut at the limit.
			pre := strings.Repeat(leak, 5)
			_, _ = w.Write([]byte(pre + strings.Repeat("x", maxErrorBodyBytes-len(pre)-15) + leak))
		}))
		_, err := NewTautulliClient(srv.URL, key).GetRecentlyAdded(1)
		srv.Close()
		if err == nil {
			t.Fatal("expected an error")
		}
		if strings.Contains(err.Error(), leak[:10]) {
			t.Errorf("key prefix leaked: %q", err.Error()[len(err.Error())-40:])
		}
	}
}

// A complete short body keeps text that merely resembles the key's start.
func TestTautulliClient_ShortErrorBodyNotOverTrimmed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("backend dead"))
	}))
	defer srv.Close()
	_, err := NewTautulliClient(srv.URL, "deadbeef1234").GetRecentlyAdded(1)
	if err == nil || !strings.HasSuffix(err.Error(), "backend dead") {
		t.Fatalf("short body altered: %v", err)
	}
}
