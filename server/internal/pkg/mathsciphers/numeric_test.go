package mathsciphers

import (
	"strings"
	"testing"
)

func TestNormaliseInteger(t *testing.T) {
	cases := map[string]string{
		"29": "29", " 1,024 ": "1024", "+7": "7", "-07": "-7", "1 000 000": "1000000",
		"": "", "abc": "", "2.5": "", "29a": "", "--3": "",
	}
	for in, want := range cases {
		if got := NormaliseInteger(in); got != want {
			t.Errorf("NormaliseInteger(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIntegerAnswerHash(t *testing.T) {
	if IntegerAnswerHash("pyth-1", 29) == IntegerAnswerHash("pyth-2", 29) {
		t.Error("hash must depend on the slug")
	}
	if IntegerAnswerHash("w", 29) == AnswerHash("w", "29") {
		t.Error("number and letter hashes must differ")
	}
	if len(IntegerAnswerHash("w", -5)) != 64 {
		t.Error("want 64 hex chars")
	}
}

func TestPythagorasPuzzle(t *testing.T) {
	clue, ans, err := PythagorasPuzzle(20, 21, 29, "C")
	if err != nil || ans != 29 {
		t.Fatalf("got %d, %v", ans, err)
	}
	if clue != "Right triangle: leg a = 20, leg b = 21, hypotenuse c = ?" {
		t.Fatalf("clue: %q", clue)
	}
	if _, ans, _ := PythagorasPuzzle(3, 4, 5, "a"); ans != 3 {
		t.Fatalf("hidden a should give 3, got %d", ans)
	}
	if _, _, err := PythagorasPuzzle(3, 4, 6, "C"); err == nil || !strings.Contains(err.Error(), "not a right triangle") {
		t.Fatalf("3,4,6 must be rejected: %v", err)
	}
	if _, _, err := PythagorasPuzzle(3, 4, 5, "D"); err == nil {
		t.Fatal("bad hidden side must be rejected")
	}
	if _, _, err := PythagorasPuzzle(0, 4, 4, "C"); err == nil {
		t.Fatal("zero side must be rejected")
	}
}

func TestPolynomialPuzzle(t *testing.T) {
	// f(x) = 2x^2 - 3x + 4 -> 3, 6, 13, 24, 39, next 58
	clue, ans, err := PolynomialPuzzle([]int64{4, -3, 2})
	if err != nil || ans != 58 {
		t.Fatalf("got %d, %v", ans, err)
	}
	if clue != "f(1) = 3, f(2) = 6, f(3) = 13, f(4) = 24, f(5) = 39, f(6) = ?" {
		t.Fatalf("clue: %q", clue)
	}
	// degree 4: x^4 -> 1,16,81,256,625, next 1296
	if _, ans, _ := PolynomialPuzzle([]int64{0, 0, 0, 0, 1}); ans != 1296 {
		t.Fatalf("x^4 at 6 should be 1296, got %d", ans)
	}
	for _, bad := range [][]int64{{5}, {1, 2, 3, 4, 5, 6}, {1, 0}, {1, 2000}} {
		if _, _, err := PolynomialPuzzle(bad); err == nil {
			t.Errorf("coeffs %v must be rejected", bad)
		}
	}
}

// Finite differences recover f(6) from f(1..5): the method players are meant to use.
func TestFiniteDifferencesCrackPolynomial(t *testing.T) {
	coeffs := []int64{-7, 5, 0, 3, -1}
	vals := make([]int64, 5)
	for i := range vals {
		vals[i] = EvalPolynomial(coeffs, int64(i+1))
	}
	rows := [][]int64{vals}
	for len(rows[len(rows)-1]) > 1 {
		prev := rows[len(rows)-1]
		next := make([]int64, len(prev)-1)
		for i := range next {
			next[i] = prev[i+1] - prev[i]
		}
		rows = append(rows, next)
	}
	var guess int64
	for _, r := range rows {
		guess += r[len(r)-1]
	}
	if _, ans, _ := PolynomialPuzzle(coeffs); guess != ans {
		t.Fatalf("finite differences gave %d, puzzle answer %d", guess, ans)
	}
}
