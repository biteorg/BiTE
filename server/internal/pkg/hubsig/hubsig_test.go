package hubsig

import (
	"encoding/hex"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
)

func keyPair(t *testing.T) (*btcec.PrivateKey, string) {
	t.Helper()
	priv, err := btcec.NewPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return priv, hex.EncodeToString(schnorr.SerializePubKey(priv.PubKey()))
}

func sign(t *testing.T, priv *btcec.PrivateKey, msg [32]byte) string {
	t.Helper()
	sig, err := schnorr.Sign(priv, msg[:])
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(sig.Serialize())
}

func TestSignatureApprovesOnlyItsOwnAction(t *testing.T) {
	priv, pub := keyPair(t)
	body := []byte(`{"address":"me@blink.sv","amountSats":100}`)
	msg := Message("send", "acc-1", 1700000000, body)
	sig := sign(t, priv, msg)

	if err := Verify(pub, sig, msg); err != nil {
		t.Fatalf("good signature refused: %v", err)
	}
	for name, other := range map[string][32]byte{
		"other amount": Message("send", "acc-1", 1700000000, []byte(`{"address":"me@blink.sv","amountSats":1000}`)),
		"other wallet": Message("send", "acc-2", 1700000000, body),
		"other action": Message("transfer", "acc-1", 1700000000, body),
		"other time":   Message("send", "acc-1", 1700000001, body),
	} {
		if err := Verify(pub, sig, other); err == nil {
			t.Fatalf("signature accepted for %s", name)
		}
	}
	_, otherPub := keyPair(t)
	if err := Verify(otherPub, sig, msg); err == nil {
		t.Fatal("signature accepted for another key")
	}
}

func TestBadInputs(t *testing.T) {
	if _, err := NormaliseKey("zz"); err == nil {
		t.Fatal("bad hex accepted")
	}
	if _, err := NormaliseKey(hex.EncodeToString(make([]byte, 32))); err == nil {
		t.Fatal("x=0 is not on the curve and must be refused")
	}
	_, pub := keyPair(t)
	if k, err := NormaliseKey("  " + pub + " "); err != nil || k != pub {
		t.Fatalf("good key refused: %v", err)
	}
	if err := Verify(pub, "00", Message("send", "a", 1, nil)); err == nil {
		t.Fatal("short signature accepted")
	}
}

// This vector was signed in the browser library (@noble/curves) with secret
// key 3, so the phone and the server must agree byte for byte.
func TestBrowserSignatureVerifies(t *testing.T) {
	const pub = "f9308a019258c31049344f85f89d5229b531c845836f99b08601f113bce036f9"
	const sig = "7f0a1de5fc983d3fb7116d3563e11b39bd1d11fa3ef434fc2db6ba8e6754d624ce0752d79e2f0ff706e67978eb7f2926aefb71e8407776845eab0b94fb4ef237"
	msg := Message("send", "acc-1", 1700000000, []byte(`{"address":"me@blink.sv","amountSats":100}`))
	if got := hex.EncodeToString(msg[:]); got != "32bd36f51aaa9cc58e08fa13797419670fad8abc111c6bfc334dbe7d1b3e421e" {
		t.Fatalf("message hash differs from the browser's: %s", got)
	}
	if err := Verify(pub, sig, msg); err != nil {
		t.Fatalf("browser signature refused: %v", err)
	}
}
