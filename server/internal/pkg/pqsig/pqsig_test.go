package pqsig

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/cloudflare/circl/sign/mldsa/mldsa44"
	"github.com/cloudflare/circl/sign/slhdsa"
)

func TestLatticeSignatures(t *testing.T) {
	pk, sk, _ := mldsa44.GenerateKey(rand.Reader)
	pub := pk.Bytes()
	if _, err := ParseKey(Lattice, hex.EncodeToString(pub)); err != nil {
		t.Fatal(err)
	}
	msg := [32]byte{1, 2, 3}
	sig := make([]byte, mldsa44.SignatureSize)
	if err := mldsa44.SignTo(sk, msg[:], nil, true, sig); err != nil {
		t.Fatal(err)
	}
	if err := Verify(Lattice, pub, hex.EncodeToString(sig), msg); err != nil {
		t.Fatalf("good signature refused: %v", err)
	}
	msg[0] = 9
	if Verify(Lattice, pub, hex.EncodeToString(sig), msg) == nil {
		t.Fatal("signature accepted for another message")
	}
	if _, err := ParseKey(Lattice, "abcd"); err == nil {
		t.Fatal("short key accepted")
	}
	if _, err := ParseKey(Hash, hex.EncodeToString(pub)); err == nil {
		t.Fatal("a lattice key must not pass as a hash key")
	}
}

func TestHashSignatures(t *testing.T) {
	pk, sk, err := slhdsa.GenerateKey(rand.Reader, slhdsa.SHA2_128s)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := pk.MarshalBinary()
	if _, err := ParseKey(Hash, hex.EncodeToString(pub)); err != nil {
		t.Fatal(err)
	}
	msg := [32]byte{4, 5, 6}
	sig, err := slhdsa.SignDeterministic(&sk, slhdsa.NewMessage(msg[:]), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(Hash, pub, hex.EncodeToString(sig), msg); err != nil {
		t.Fatalf("good signature refused: %v", err)
	}
	msg[0] = 0
	if Verify(Hash, pub, hex.EncodeToString(sig), msg) == nil {
		t.Fatal("signature accepted for another message")
	}
	if KeyID(pub) == KeyID(append([]byte{}, pub[:31]...)) {
		t.Fatal("key IDs must differ")
	}
}
