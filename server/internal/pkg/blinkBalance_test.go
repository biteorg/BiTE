package pkg

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetWalletBalance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"me":{"defaultAccount":{"wallets":[
			{"id":"usd-1","walletCurrency":"USD","balance":500},
			{"id":"btc-1","walletCurrency":"BTC","balance":123456}]}}}}`)
	}))
	defer srv.Close()
	c := &BlinkClient{apiURL: srv.URL, apiKey: "test", httpClient: &http.Client{Timeout: 5 * time.Second}}

	if b, err := c.GetWalletBalance("btc-1"); err != nil || b != 123456 {
		t.Fatalf("want 123456, got %d %v", b, err)
	}
	if _, err := c.GetWalletBalance("usd-1"); err == nil {
		t.Fatal("a USD wallet must not count as sats")
	}
	if _, err := c.GetWalletBalance("missing"); err == nil {
		t.Fatal("an unknown wallet must be an error")
	}
}
