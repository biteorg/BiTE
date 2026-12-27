package mathsciphers

import (
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

func TestNormalisePhrase(t *testing.T) {
	if got := NormalisePhrase("  Correct   Horse\tBattery "); got != "correct horse battery" {
		t.Fatalf("got %q", got)
	}
}

func TestBrainwallet(t *testing.T) {
	phrase := "Satoshi  Nakamoto"
	first := sha256.Sum256([]byte("satoshi nakamoto"))
	second := sha256.Sum256(first[:])
	if BrainwalletPrivateKey(phrase) != hex.EncodeToString(first[:]) {
		t.Fatal("private key must be SHA-256 of the normalised phrase")
	}
	if BrainwalletFingerprint(phrase) != hex.EncodeToString(second[:]) {
		t.Fatal("fingerprint must be SHA-256 of the private key bytes")
	}
	clue, err := BrainwalletPuzzle(phrase)
	if err != nil || !strings.HasSuffix(clue, hex.EncodeToString(second[:])) {
		t.Fatalf("clue %q err %v", clue, err)
	}
	if strings.Contains(clue, hex.EncodeToString(first[:])) {
		t.Fatal("the clue must never contain the private key")
	}
	if _, err := BrainwalletPuzzle("ab"); err == nil {
		t.Fatal("too-short phrase must be rejected")
	}
	if PhraseAnswerHash("w", "Satoshi Nakamoto") != PhraseAnswerHash("w", " satoshi  nakamoto ") {
		t.Fatal("answer hash must ignore case and extra spaces")
	}
	if PhraseAnswerHash("w", "x y z") == AnswerHash("w", "x y z") {
		t.Fatal("phrase and letter hashes must differ")
	}
}

func TestRSAWikipediaExample(t *testing.T) {
	// en.wikipedia.org/wiki/RSA_(cryptosystem): p=61, q=53, e=17, m=65 -> c=2790
	clue, m, err := RSAPuzzle(61, 53, 17, 65)
	if err != nil || m != 65 {
		t.Fatalf("m %d err %v", m, err)
	}
	if clue != "n = 3233, e = 17, c = 2790. Find the message m." {
		t.Fatalf("clue %q", clue)
	}
}

func TestRSADefaultsAndChecks(t *testing.T) {
	clue, _, err := RSAPuzzle(1000003, 999983, 0, 424242)
	if err != nil || !strings.Contains(clue, "e = 65537") {
		t.Fatalf("default e: %q %v", clue, err)
	}
	bad := []struct{ p, q, e, m int64 }{
		{60, 53, 17, 65},         // 60 not prime
		{61, 61, 17, 65},         // same prime
		{61, 53, 15, 65},         // gcd(15, 3120) != 1
		{61, 53, 17, 1},          // m too small
		{61, 53, 17, 3233},       // m >= n
		{1000003, 1000033, 0, 5}, // n > 10^12
	}
	for _, b := range bad {
		if _, _, err := RSAPuzzle(b.p, b.q, b.e, b.m); err == nil {
			t.Errorf("RSAPuzzle(%d,%d,%d,%d) should fail", b.p, b.q, b.e, b.m)
		}
	}
}

// The intended crack: factor n by trial division, then decrypt.
func TestRSACrackByFactoring(t *testing.T) {
	p, q, e, m := int64(104723), int64(104729), int64(65537), int64(31337)
	clue, want, err := RSAPuzzle(p, q, e, m)
	if err != nil {
		t.Fatal(err)
	}
	var n, c int64
	if _, err := fmtSscanf(clue, &n, &c); err != nil {
		t.Fatalf("parse clue %q: %v", clue, err)
	}
	var f int64 = 2
	for ; f*f <= n && n%f != 0; f++ {
	}
	phi := big.NewInt((f - 1) * (n/f - 1))
	d := new(big.Int).ModInverse(big.NewInt(e), phi)
	got := new(big.Int).Exp(big.NewInt(c), d, big.NewInt(n)).Int64()
	if got != want {
		t.Fatalf("cracked m = %d, want %d", got, want)
	}
}
