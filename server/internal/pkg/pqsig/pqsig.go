// Package pqsig checks the post-quantum signatures made by Level 4 wallets:
// ML-DSA-44 (NIST FIPS 204, lattices) for the Lattice wallet and
// SLH-DSA-SHA2-128s (NIST FIPS 205, hash-based) for the Hash wallet.
//
// The signed message is the same 32-byte hash the Hub and Seed wallets sign
// (hubsig.Message), with the key's ID (SHA-256 of the public key) in place
// of the account, and an empty FIPS context.
package pqsig

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/cloudflare/circl/sign/mldsa/mldsa44"
	"github.com/cloudflare/circl/sign/slhdsa"
)

const (
	Lattice = "LATTICE" // ML-DSA-44
	Hash    = "HASH"    // SLH-DSA-SHA2-128s
)

var (
	ErrBadKey       = errors.New("bad public key")
	ErrBadSignature = errors.New("bad signature")
)

// KeyID names a public key: hex SHA-256 of its bytes.
func KeyID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:])
}

// ParseKey checks a hex public key for the wallet kind and returns its bytes.
func ParseKey(kind, pubHex string) ([]byte, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(pubHex))
	if err != nil {
		return nil, ErrBadKey
	}
	switch kind {
	case Lattice:
		var pk mldsa44.PublicKey
		if len(raw) != mldsa44.PublicKeySize || pk.UnmarshalBinary(raw) != nil {
			return nil, ErrBadKey
		}
	case Hash:
		pk := slhdsa.PublicKey{ID: slhdsa.SHA2_128s}
		if pk.UnmarshalBinary(raw) != nil {
			return nil, ErrBadKey
		}
	default:
		return nil, ErrBadKey
	}
	return raw, nil
}

// Verify checks a hex signature on msg by the public key (already parsed).
func Verify(kind string, pub []byte, sigHex string, msg [32]byte) error {
	sig, err := hex.DecodeString(strings.TrimSpace(sigHex))
	if err != nil {
		return ErrBadSignature
	}
	ok := false
	switch kind {
	case Lattice:
		var pk mldsa44.PublicKey
		if pk.UnmarshalBinary(pub) == nil && len(sig) == mldsa44.SignatureSize {
			ok = mldsa44.Verify(&pk, msg[:], nil, sig)
		}
	case Hash:
		pk := slhdsa.PublicKey{ID: slhdsa.SHA2_128s}
		if pk.UnmarshalBinary(pub) == nil {
			ok = slhdsa.Verify(&pk, slhdsa.NewMessage(msg[:]), sig, nil)
		}
	}
	if !ok {
		return ErrBadSignature
	}
	return nil
}
