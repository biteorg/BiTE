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

// MATHS_WALLET_MAX_DEVICES limits phones/browsers per Hub wallet.
const MATHS_WALLET_MAX_DEVICES = 5

// MATHS_WALLET_DEFAULT_NEW_DEVICE_HOURS is how long a second or later device
// waits before it can send, unless MATHS_WALLET_NEW_DEVICE_HOURS is set.
const MATHS_WALLET_DEFAULT_NEW_DEVICE_HOURS = 24

// MATHS_WALLET_SIGNATURE_WINDOW_SECONDS is how far a signed request's time may
// be from the server's clock.
const MATHS_WALLET_SIGNATURE_WINDOW_SECONDS = 300

// MATHS_WALLET_PUZZLE_CAP_SATS is the most a Level 1-2 puzzle wallet can hold.
const MATHS_WALLET_PUZZLE_CAP_SATS = 500

// MATHS_WALLET_FIRST_CRACK_GIFT_SATS goes to each of the first
// MATHS_WALLET_FIRST_CRACK_GIFTS users to crack their copy of a wallet type.
const MATHS_WALLET_FIRST_CRACK_GIFT_SATS = 100
const MATHS_WALLET_FIRST_CRACK_GIFTS = 10

// MATHS_WALLET_BOUNTY_SATS is the one-time prize for cracking each Level 3-4
// wallet type (Hub, Seed, Lattice, Hash).
const MATHS_WALLET_BOUNTY_SATS = 500

// MATHS_WALLET_BOUNTY_CLAIMS_PER_HOUR limits bounty claim attempts per user.
const MATHS_WALLET_BOUNTY_CLAIMS_PER_HOUR = 10
