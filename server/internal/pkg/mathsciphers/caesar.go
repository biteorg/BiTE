// Package mathsciphers holds the (deliberately weak) maths used by Level 1
// Maths Wallets. Nothing here is secure; that is the point of the lesson.
package mathsciphers

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// NormaliseLetters keeps only the letters A-Z, in upper case.
// "Hello, World!" -> "HELLOWORLD"
func NormaliseLetters(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CaesarEncrypt upper-cases the text and shifts every letter A-Z forward by
// shift places (mod 26). Spaces and punctuation are kept so the clue keeps
// its word shapes. E(x) = (x + k) mod 26.
func CaesarEncrypt(plain string, shift int) string {
	k := ((shift % 26) + 26) % 26
	var b strings.Builder
	for _, r := range strings.ToUpper(plain) {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune('A' + (r-'A'+rune(k))%26)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CaesarDecrypt reverses CaesarEncrypt. D(y) = (y - k) mod 26.
func CaesarDecrypt(cipher string, shift int) string {
	return CaesarEncrypt(cipher, -shift)
}

// AnswerHash is what the server stores instead of the answer itself:
// sha256("<wallet slug>:<answer letters only>") in hex.
func AnswerHash(walletSlug, answer string) string {
	sum := sha256.Sum256([]byte(walletSlug + ":" + NormaliseLetters(answer)))
	return hex.EncodeToString(sum[:])
}

// HashEqual compares two hashes in constant time.
func HashEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
