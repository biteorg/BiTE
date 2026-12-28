package constants

// MATHS_WALLET_DEFAULT_MAX_PAYOUT_SATS caps any single Maths Wallet prize unless
// MATHS_WALLET_MAX_PAYOUT_SATS is set in the server environment.
const MATHS_WALLET_DEFAULT_MAX_PAYOUT_SATS = 100

// MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR limits crack attempts per user per wallet.
const MATHS_WALLET_MAX_ATTEMPTS_PER_HOUR = 20

// MATHS_WALLET_DEFAULT_LEDGER_CAP_SATS limits each user's balance in each
// Lightning Maths Wallet unless MATHS_WALLET_LEDGER_CAP_SATS is set.
const MATHS_WALLET_DEFAULT_LEDGER_CAP_SATS = 10000

// MATHS_WALLET_MAX_PENDING_INVOICES limits open deposit invoices per wallet.
const MATHS_WALLET_MAX_PENDING_INVOICES = 5

// MATHS_WALLET_INVOICE_MINUTES is how long a deposit invoice stays payable.
const MATHS_WALLET_INVOICE_MINUTES = 15
