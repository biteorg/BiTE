package pkg

import (
	"fmt"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/types"
)

// BlinkPayResult is the outcome of PayLightningAddress, whichever Blink
// method was used. Printed with %+v it contains "Status:<STATUS>".
type BlinkPayResult struct {
	Status       string // SUCCESS, ALREADY_PAID, PENDING, FAILURE
	Method       string // INTRALEDGER (Blink user) or LN_ADDRESS (other providers)
	ErrorMessage string
	Transaction  *types.TransactionDetail
}

// Paid reports whether Blink confirmed the payment.
func (r *BlinkPayResult) Paid() bool {
	return r != nil && (r.Status == "SUCCESS" || r.Status == "ALREADY_PAID")
}

// Pending reports whether Blink accepted the payment but it is still settling.
func (r *BlinkPayResult) Pending() bool {
	return r != nil && r.Status == "PENDING"
}

func firstError(errs []types.GraphQLError) string {
	if len(errs) == 0 {
		return ""
	}
	return errs[0].Message
}

// PayLightningAddress pays sats from fromWalletID to a Lightning address.
//
// @blink.sv addresses are paid Blink-to-Blink (intraLedgerPaymentSend to the
// recipient's BTC wallet), because Blink refuses lnAddressPaymentSend to its
// own addresses ("LNURL service unreachable or not allowed"). Other providers
// still go through lnAddressPaymentSend.
//
// A non-nil error means the request itself failed (network, auth). A Blink
// refusal comes back as a result with Status FAILURE and ErrorMessage set.
func (c *BlinkClient) PayLightningAddress(fromWalletID, address string, amountSats int64, memo string) (*BlinkPayResult, error) {
	if fromWalletID == "" {
		return nil, fmt.Errorf("BLINK_WALLET_ID is not set")
	}
	if amountSats <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(address)), "@blink.sv") {
		info, err := c.CheckLightningAddressAvailability(strings.TrimSpace(address))
		if err != nil {
			return nil, fmt.Errorf("looking up Blink user %s: %w", address, err)
		}
		if info == nil || info.WalletID == "" {
			return &BlinkPayResult{Status: "FAILURE", Method: "INTRALEDGER",
				ErrorMessage: "Blink user not found or has no BTC wallet"}, nil
		}
		res, err := c.SendIntraLedgerPayment(types.IntraLedgerPaymentSendInput{
			WalletId:          fromWalletID,
			RecipientWalletId: info.WalletID,
			Amount:            amountSats,
			Memo:              memo,
		})
		if err != nil {
			return nil, err
		}
		send := res.IntraLedgerPaymentSend
		return &BlinkPayResult{Status: send.Status, Method: "INTRALEDGER",
			ErrorMessage: firstError(send.Errors), Transaction: send.Transaction}, nil
	}

	res, err := c.SendLnAddressPayment(types.LnAddressPaymentSendInput{
		WalletId:  fromWalletID,
		LnAddress: strings.TrimSpace(address),
		Amount:    amountSats,
	})
	if err != nil {
		return nil, err
	}
	send := res.LnAddressPaymentSend
	return &BlinkPayResult{Status: send.Status, Method: "LN_ADDRESS",
		ErrorMessage: firstError(send.Errors), Transaction: send.Transaction}, nil
}

// Describe is a short human-readable summary for logs and Info fields.
func (r *BlinkPayResult) Describe() string {
	if r == nil {
		return "no result"
	}
	if r.ErrorMessage != "" {
		return fmt.Sprintf("Blink status %s via %s: %s", r.Status, r.Method, r.ErrorMessage)
	}
	return fmt.Sprintf("Blink status %s via %s", r.Status, r.Method)
}
