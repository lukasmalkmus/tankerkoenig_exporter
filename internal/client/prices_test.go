package client

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c := New("test-key")
	baseURL, err := url.Parse(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	c.BaseURL = baseURL

	return c
}

func TestGetPrices(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/json/prices.php"; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		if got, want := r.URL.Query().Get("ids"), "a,b"; got != want {
			t.Errorf("ids = %q, want %q", got, want)
		}
		if got, want := r.URL.Query().Get("apikey"), "test-key"; got != want {
			t.Errorf("apikey = %q, want %q", got, want)
		}

		_, _ = w.Write([]byte(`{"ok":true,"prices":{"a":{"status":"open","e5":1.839,"e10":1.769,"diesel":2.109},"b":{"status":"closed"}}}`))
	})

	prices, err := GetPrices(c, "a", "b")
	if err != nil {
		t.Fatal(err)
	}

	if got, want := len(prices), 2; got != want {
		t.Fatalf("len(prices) = %d, want %d", got, want)
	}
	if got, want := prices["a"].Status, "open"; got != want {
		t.Errorf(`prices["a"].Status = %q, want %q`, got, want)
	}
	if got, want := prices["a"].E10, 1.769; got != want {
		t.Errorf(`prices["a"].E10 = %v, want %v`, got, want)
	}
}

func TestGetPricesNotOk(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":false,"message":"parameter error"}`))
	})

	if _, err := GetPrices(c, "a"); err == nil {
		t.Fatal("expected error for ok=false response")
	}
}
