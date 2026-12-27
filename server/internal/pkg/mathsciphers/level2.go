package mathsciphers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// ---- Brainwallets (Level 2) ----
// A brainwallet's private key is SHA-256 of a phrase someone remembers.
// Weak phrases were guessed and their coins drained (2011-2015).

// NormalisePhrase lower-cases a phrase and collapses runs of spaces, so
// "  Correct  Horse " and "correct horse" are the same phrase.
func NormalisePhrase(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// BrainwalletPrivateKey returns SHA-256(phrase) in hex: the wallet's key.
func BrainwalletPrivateKey(phrase string) string {
	sum := sha256.Sum256([]byte(NormalisePhrase(phrase)))
	return hex.EncodeToString(sum[:])
}

// BrainwalletFingerprint returns SHA-256(SHA-256(phrase)) in hex. It is
// safe to show: it identifies the key without revealing it, and anyone who
// guesses the phrase can check their guess against it.
func BrainwalletFingerprint(phrase string) string {
	first := sha256.Sum256([]byte(NormalisePhrase(phrase)))
	second := sha256.Sum256(first[:])
	return hex.EncodeToString(second[:])
}

// BrainwalletPuzzle validates the phrase and returns the clue.
func BrainwalletPuzzle(phrase string) (string, error) {
	p := NormalisePhrase(phrase)
	if len(p) < 3 || len(p) > 100 {
		return "", fmt.Errorf("the phrase must be 3 to 100 characters")
	}
	return "Fingerprint SHA-256(SHA-256(phrase)) = " + BrainwalletFingerprint(p), nil
}

// PhraseAnswerHash is what the server stores for phrase answers:
// sha256("<wallet slug>:~<normalised phrase>").
func PhraseAnswerHash(walletSlug, phrase string) string {
	sum := sha256.Sum256([]byte(walletSlug + ":~" + NormalisePhrase(phrase)))
	return hex.EncodeToString(sum[:])
}

// ---- Small RSA (Level 2) ----
// RSA with a modulus small enough to factor. RSA-512 was factored in 1999.

// RSAMaxModulus keeps n factorable by hand-written code in a browser.
const RSAMaxModulus = 1_000_000_000_000 // 10^12

// RSAPuzzle encrypts message m with the public key (n = p·q, e) and returns
// the clue (n, e, c) and the answer m. e = 0 means the usual 65537.
func RSAPuzzle(p, q, e, m int64) (string, int64, error) {
	bp, bq := big.NewInt(p), big.NewInt(q)
	if p < 2 || q < 2 || !bp.ProbablyPrime(30) || !bq.ProbablyPrime(30) {
		return "", 0, fmt.Errorf("p and q must both be prime")
	}
	if p == q {
		return "", 0, fmt.Errorf("p and q must be different primes")
	}
	n := new(big.Int).Mul(bp, bq)
	if n.Cmp(big.NewInt(RSAMaxModulus)) > 0 {
		return "", 0, fmt.Errorf("n = p×q must be at most %d", int64(RSAMaxModulus))
	}
	if e == 0 {
		e = 65537
	}
	phi := new(big.Int).Mul(new(big.Int).Sub(bp, big.NewInt(1)), new(big.Int).Sub(bq, big.NewInt(1)))
	be := big.NewInt(e)
	if e < 3 || be.Cmp(phi) >= 0 || new(big.Int).GCD(nil, nil, be, phi).Cmp(big.NewInt(1)) != 0 {
		return "", 0, fmt.Errorf("e must be between 3 and φ(n)−1 = %s and share no factor with it", new(big.Int).Sub(phi, big.NewInt(1)))
	}
	if m < 2 || big.NewInt(m).Cmp(n) >= 0 {
		return "", 0, fmt.Errorf("the message m must be between 2 and n−1 = %s", new(big.Int).Sub(n, big.NewInt(1)))
	}
	c := new(big.Int).Exp(big.NewInt(m), be, n)

	// Self-check: decrypting with d = e⁻¹ mod φ must give m back.
	d := new(big.Int).ModInverse(be, phi)
	if d == nil || new(big.Int).Exp(c, d, n).Int64() != m {
		return "", 0, fmt.Errorf("internal check failed; choose different numbers")
	}
	return fmt.Sprintf("n = %s, e = %d, c = %s. Find the message m.", n, e, c), m, nil
}
