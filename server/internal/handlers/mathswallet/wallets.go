package mathswallet

import (
	"os"
	"strconv"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/constants"
	"github.com/Tibz-Dankan/BiTE/internal/models"
)

// walletView is what users see of a wallet (never the answer hash or who
// cracked it, only whether it was them).
type walletView struct {
	models.MathsWallet
	Agreed      bool                      `json:"agreed"`
	CrackedByMe bool                      `json:"crackedByMe"`
	MyPayout    *models.MathsWalletPayout `json:"myPayout,omitempty"`
}

func toView(w models.MathsWallet, userID string, agreed map[string]bool) walletView {
	v := walletView{MathsWallet: w, Agreed: agreed[w.ID], CrackedByMe: w.CrackedByUserID != "" && w.CrackedByUserID == userID}
	if v.CrackedByMe {
		payout := models.MathsWalletPayout{}
		if p, err := payout.LatestForWallet(w.ID); err == nil && p.ID != "" && p.UserID == userID {
			p.Transaction = nil
			v.MyPayout = &p
		}
	}
	return v
}

// maxPayoutSats reads MATHS_WALLET_MAX_PAYOUT_SATS, falling back to the default.
func maxPayoutSats() int64 {
	if v, err := strconv.ParseInt(os.Getenv("MATHS_WALLET_MAX_PAYOUT_SATS"), 10, 64); err == nil && v > 0 {
		return v
	}
	return constants.MATHS_WALLET_DEFAULT_MAX_PAYOUT_SATS
}

// timeNow is a seam for tests.
var timeNow = time.Now
