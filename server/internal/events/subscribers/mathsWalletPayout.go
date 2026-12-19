package subscribers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/events"
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/Tibz-Dankan/BiTE/internal/types"
)

// MakeMathsWalletPayout pays Maths Wallets prizes. It runs on one goroutine,
// so payouts are sent one at a time, and each payout row moves
// PENDING -> SENDING atomically before Blink is called, so it can never be
// sent twice. Payouts stay HELD unless MATHS_WALLETS_PAYOUTS=on.
func MakeMathsWalletPayout() {
	go func() {
		ch := make(chan events.DataEvent)
		events.EB.Subscribe("MAKE_MATHS_WALLET_PAYOUT", ch)

		for {
			ev := <-ch
			data, ok := ev.Data.(types.MathsWalletPayoutEventData)
			if !ok {
				log.Printf("Invalid MathsWalletPayoutEventData received: %+v", ev.Data)
				continue
			}
			payMathsWalletPrize(data.PayoutID)
		}
	}()
}

func payMathsWalletPrize(payoutID string) {
	payout := models.MathsWalletPayout{}
	address := models.SatsRewardAddress{}

	p, err := payout.FindOne(payoutID)
	if err != nil || p.ID == "" {
		log.Printf("Maths wallet payout %s not found: %v", payoutID, err)
		return
	}
	if p.Status != "PENDING" {
		log.Printf("Maths wallet payout %s is %s, not PENDING; skipping", p.ID, p.Status)
		return
	}

	hold := func(info string) {
		if err := payout.SetStatus(p.ID, "HELD", info, "", nil); err != nil {
			log.Printf("Error holding maths wallet payout %s: %v", p.ID, err)
		}
	}

	if strings.ToLower(os.Getenv("MATHS_WALLETS_PAYOUTS")) != "on" {
		hold("Prizes are switched off while Maths Wallets is in testing. You can claim this prize once they are switched on.")
		return
	}

	addr, err := address.FindDefaultAndVerifiedByUser(p.UserID)
	if err != nil {
		log.Printf("Error finding reward address for user %s: %v", p.UserID, err)
		hold("Could not look up your Lightning address. Please try claiming again.")
		return
	}
	if addr.ID == "" {
		hold("Add and verify a Lightning address under Rewards, then claim your prize.")
		return
	}

	sending, err := payout.MarkSending(p.ID)
	if err != nil || !sending {
		log.Printf("Maths wallet payout %s could not move to SENDING (err=%v)", p.ID, err)
		return
	}

	blink := pkg.NewBlinkClient()
	result, err := blink.SendLnAddressPayment(types.LnAddressPaymentSendInput{
		WalletId:  os.Getenv("BLINK_WALLET_ID"),
		LnAddress: addr.Address,
		Amount:    p.AmountSats,
	})
	if err != nil {
		log.Printf("Maths wallet payout %s failed: %v", p.ID, err)
		_ = payout.SetStatus(p.ID, "FAILED", err.Error(), addr.Address, nil)
		return
	}

	send := result.LnAddressPaymentSend
	txJSON, _ := json.Marshal(send.Transaction)
	info := fmt.Sprintf("Blink status %s", send.Status)
	if len(send.Errors) > 0 {
		info = fmt.Sprintf("%s: %s", info, send.Errors[0].Message)
	}

	status := "FAILED"
	switch send.Status {
	case "SUCCESS", "ALREADY_PAID":
		status = "COMPLETED"
	case "PENDING":
		status = "IN_FLIGHT"
	}
	if err := payout.SetStatus(p.ID, status, info, addr.Address, models.JSONB(txJSON)); err != nil {
		log.Printf("Error saving maths wallet payout %s result (%s): %v", p.ID, status, err)
		return
	}
	log.Printf("Maths wallet payout %s: %s (%d sats to %s)", p.ID, status, p.AmountSats, addr.Address)
}
