package mathsciphers

import "testing"

func TestNormaliseLetters(t *testing.T) {
	cases := map[string]string{
		"Hello, World!": "HELLOWORLD",
		"  satoshi 21 ": "SATOSHI",
		"":              "",
		"ÉCOLE":         "COLE",
	}
	for in, want := range cases {
		if got := NormaliseLetters(in); got != want {
			t.Errorf("NormaliseLetters(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCaesarEncrypt(t *testing.T) {
	cases := []struct {
		plain string
		shift int
		want  string
	}{
		{"abc", 3, "DEF"},
		{"XYZ", 3, "ABC"},
		{"Hello, World!", 13, "URYYB, JBEYQ!"},
		{"hodl", 26, "HODL"},
		{"hodl", -1, "GNCK"},
		{"hodl", 27, "IPEM"},
	}
	for _, c := range cases {
		if got := CaesarEncrypt(c.plain, c.shift); got != c.want {
			t.Errorf("CaesarEncrypt(%q,%d) = %q, want %q", c.plain, c.shift, got, c.want)
		}
	}
}

func TestCaesarRoundTrip(t *testing.T) {
	for k := -30; k <= 30; k++ {
		plain := "THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG"
		if got := CaesarDecrypt(CaesarEncrypt(plain, k), k); got != plain {
			t.Fatalf("round trip with k=%d gave %q", k, got)
		}
	}
}

func TestAnswerHash(t *testing.T) {
	a := AnswerHash("caesar-1", "Proof of Work")
	if a != AnswerHash("caesar-1", "PROOFOFWORK") {
		t.Error("hash should ignore case, spaces and punctuation")
	}
	if a == AnswerHash("caesar-2", "PROOFOFWORK") {
		t.Error("hash should depend on the wallet slug")
	}
	if len(a) != 64 {
		t.Errorf("want 64 hex chars, got %d", len(a))
	}
	if !HashEqual(a, AnswerHash("caesar-1", "proof-of-work")) || HashEqual(a, AnswerHash("caesar-1", "proof of stake")) {
		t.Error("HashEqual gave the wrong result")
	}
}
