// Package hubsig checks the signatures a Hub wallet makes on the phone.
//
// The phone holds a secp256k1 private key that never leaves it. Each send or
// transfer carries a BIP-340 Schnorr signature over
//
//	SHA-256("BHS-MW-v1|" + action + "|" + accountID + "|" + unixTime + "|" + hex(SHA-256(body)))
//
// so a signature only approves that one action, on that one wallet, with that
// exact body, around that time.
package hubsig

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2/schnorr"
)

var (
	ErrBadKey       = errors.New("bad public key")
	ErrBadSignature = errors.New("bad signature")
)

// Message is the 32-byte hash the phone signs.
func Message(action, accountID string, unixTime int64, body []byte) [32]byte {
	bodyHash := sha256.Sum256(body)
	s := "BHS-MW-v1|" + action + "|" + accountID + "|" + strconv.FormatInt(unixTime, 10) + "|" + hex.EncodeToString(bodyHash[:])
	return sha256.Sum256([]byte(s))
}

// NormaliseKey checks a 32-byte x-only public key in hex and returns it lower-case.
func NormaliseKey(pubHex string) (string, error) {
	pubHex = strings.ToLower(strings.TrimSpace(pubHex))
	raw, err := hex.DecodeString(pubHex)
	if err != nil || len(raw) != 32 {
		return "", ErrBadKey
	}
	if _, err := schnorr.ParsePubKey(raw); err != nil {
		return "", ErrBadKey
	}
	return pubHex, nil
}

// Verify checks a 64-byte Schnorr signature (hex) on msg by pubHex.
func Verify(pubHex, sigHex string, msg [32]byte) error {
	pubRaw, err := hex.DecodeString(strings.TrimSpace(pubHex))
	if err != nil || len(pubRaw) != 32 {
		return ErrBadKey
	}
	pub, err := schnorr.ParsePubKey(pubRaw)
	if err != nil {
		return ErrBadKey
	}
	sigRaw, err := hex.DecodeString(strings.TrimSpace(sigHex))
	if err != nil || len(sigRaw) != 64 {
		return ErrBadSignature
	}
	sig, err := schnorr.ParseSignature(sigRaw)
	if err != nil || !sig.Verify(msg[:], pub) {
		return ErrBadSignature
	}
	return nil
}
