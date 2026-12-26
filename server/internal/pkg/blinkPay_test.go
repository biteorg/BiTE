package pkg

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeBlink answers like Blink's GraphQL API and records which mutations ran.
func fakeBlink(t *testing.T, intraStatus, lnStatus, lnError string, knownUser bool) (*BlinkClient, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(req.Query, "accountDefaultWallet"):
			calls = append(calls, "lookup:"+req.Variables["username"].(string))
			if !knownUser {
				io.WriteString(w, `{"data":{"accountDefaultWallet":null}}`)
				return
			}
			io.WriteString(w, `{"data":{"accountDefaultWallet":{"id":"recipient-wallet","walletCurrency":"BTC"}}}`)
		case strings.Contains(req.Query, "intraLedgerPaymentSend"):
			in := req.Variables["input"].(map[string]interface{})
			calls = append(calls, "intraledger:"+in["recipientWalletId"].(string))
			io.WriteString(w, `{"data":{"intraLedgerPaymentSend":{"status":"`+intraStatus+`","errors":[],"transaction":{"id":"tx1","status":"SUCCESS","settlementAmount":-5}}}}`)
		case strings.Contains(req.Query, "lnAddressPaymentSend"):
			in := req.Variables["input"].(map[string]interface{})
			calls = append(calls, "lnaddress:"+in["lnAddress"].(string))
			errs := `[]`
			if lnError != "" {
				errs = `[{"message":"` + lnError + `"}]`
			}
			io.WriteString(w, `{"data":{"lnAddressPaymentSend":{"status":"`+lnStatus+`","errors":`+errs+`,"transaction":null}}}`)
		default:
			t.Errorf("unexpected query: %s", req.Query)
		}
	}))
	t.Cleanup(srv.Close)
	return &BlinkClient{apiURL: srv.URL, apiKey: "test", httpClient: &http.Client{Timeout: 5 * time.Second}}, &calls
}

func TestBlinkUserIsPaidIntraLedger(t *testing.T) {
	c, calls := fakeBlink(t, "SUCCESS", "FAILURE", "LNURL service unreachable or not allowed", true)
	res, err := c.PayLightningAddress("bite-wallet", " MMak3n@Blink.sv ", 5, "test")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Paid() || res.Method != "INTRALEDGER" || res.Transaction == nil || res.Transaction.ID != "tx1" {
		t.Fatalf("want paid intraledger, got %+v", res)
	}
	if got := strings.Join(*calls, " "); got != "lookup:MMak3n intraledger:recipient-wallet" {
		t.Fatalf("wrong Blink calls: %s", got)
	}
}

func TestUnknownBlinkUserIsNotPaid(t *testing.T) {
	c, calls := fakeBlink(t, "SUCCESS", "SUCCESS", "", false)
	res, err := c.PayLightningAddress("bite-wallet", "ghost@blink.sv", 5, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Paid() || res.Status != "FAILURE" {
		t.Fatalf("unknown user must not count as paid: %+v", res)
	}
	for _, call := range *calls {
		if strings.HasPrefix(call, "intraledger") {
			t.Fatal("must not send money when the recipient wallet is unknown")
		}
	}
}

func TestOtherProvidersUseLnAddressAndFailureIsNotPaid(t *testing.T) {
	c, calls := fakeBlink(t, "SUCCESS", "FAILURE", "no route", true)
	res, err := c.PayLightningAddress("bite-wallet", "kid@walletofsatoshi.com", 5, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Paid() || res.Method != "LN_ADDRESS" || res.ErrorMessage != "no route" {
		t.Fatalf("want unpaid ln-address result, got %+v", res)
	}
	if got := strings.Join(*calls, " "); got != "lnaddress:kid@walletofsatoshi.com" {
		t.Fatalf("wrong Blink calls: %s", got)
	}
	if !strings.Contains(res.Describe(), "FAILURE") {
		t.Fatalf("Describe should mention the status: %s", res.Describe())
	}
}

func TestPendingAndAlreadyPaid(t *testing.T) {
	c, _ := fakeBlink(t, "PENDING", "", "", true)
	res, _ := c.PayLightningAddress("w", "a@blink.sv", 5, "")
	if res.Paid() || !res.Pending() {
		t.Fatalf("PENDING must be pending, not paid: %+v", res)
	}
	c2, _ := fakeBlink(t, "ALREADY_PAID", "", "", true)
	res2, _ := c2.PayLightningAddress("w", "a@blink.sv", 5, "")
	if !res2.Paid() {
		t.Fatalf("ALREADY_PAID counts as paid: %+v", res2)
	}
	if _, err := c2.PayLightningAddress("", "a@blink.sv", 5, ""); err == nil {
		t.Fatal("missing wallet ID must be an error")
	}
	if _, err := c2.PayLightningAddress("w", "a@blink.sv", 0, ""); err == nil {
		t.Fatal("zero amount must be an error")
	}
}
