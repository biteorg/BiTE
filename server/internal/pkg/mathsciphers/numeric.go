package mathsciphers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// NormaliseInteger turns what a player typed into a canonical whole number:
// spaces, commas, underscores and a leading "+" are ignored, so " 1,024 "
// becomes "1024" and "-07" becomes "-7". Returns "" if it isn't an integer.
func NormaliseInteger(s string) string {
	s = strings.NewReplacer(" ", "", ",", "", "_", "", "\u00a0", "").Replace(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "+")
	if s == "" || len(s) > 30 {
		return ""
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

// IntegerAnswerHash is what the server stores for number answers:
// sha256("<wallet slug>:#<canonical integer>") in hex. The "#" keeps number
// answers apart from letter answers.
func IntegerAnswerHash(walletSlug string, answer int64) string {
	sum := sha256.Sum256([]byte(walletSlug + ":#" + strconv.FormatInt(answer, 10)))
	return hex.EncodeToString(sum[:])
}

// ---- Pythagoras: a^2 + b^2 = c^2 ----

// PythagorasPuzzle checks a right triangle (legs a, b; hypotenuse c) and
// hides one side. hidden is "A", "B" or "C". Returns the clue and the answer.
func PythagorasPuzzle(a, b, c int64, hidden string) (string, int64, error) {
	const max = 100000
	if a <= 0 || b <= 0 || c <= 0 || a > max || b > max || c > max {
		return "", 0, fmt.Errorf("sides must be whole numbers from 1 to %d", max)
	}
	if a*a+b*b != c*c {
		return "", 0, fmt.Errorf("%d² + %d² = %d, but %d² = %d: not a right triangle", a, b, a*a+b*b, c, c*c)
	}
	show := func(name string, v int64, h bool) string {
		if h {
			return name + " = ?"
		}
		return fmt.Sprintf("%s = %d", name, v)
	}
	var answer int64
	switch strings.ToUpper(hidden) {
	case "A":
		answer = a
	case "B":
		answer = b
	case "C":
		answer = c
	default:
		return "", 0, fmt.Errorf("hidden side must be A, B or C")
	}
	h := strings.ToUpper(hidden)
	clue := fmt.Sprintf("Right triangle: %s, %s, %s",
		show("leg a", a, h == "A"), show("leg b", b, h == "B"), show("hypotenuse c", c, h == "C"))
	return clue, answer, nil
}

// ---- Polynomial chains: f(x) = c0 + c1·x + ... + cn·x^n ----

// PolynomialShownTerms is how many values of f the clue reveals.
const PolynomialShownTerms = 5

// EvalPolynomial returns f(x) for coefficients c0..cn (lowest power first).
func EvalPolynomial(coeffs []int64, x int64) int64 {
	var result int64
	for i := len(coeffs) - 1; i >= 0; i-- { // Horner's method
		result = result*x + coeffs[i]
	}
	return result
}

// PolynomialPuzzle shows f(1)..f(5) and asks for f(6). Coefficients are given
// lowest power first; degree 1 to 4, leading coefficient non-zero, each
// between -1000 and 1000.
func PolynomialPuzzle(coeffs []int64) (string, int64, error) {
	if len(coeffs) < 2 || len(coeffs) > 5 {
		return "", 0, fmt.Errorf("give 2 to 5 coefficients (degree 1 to 4)")
	}
	for _, c := range coeffs {
		if c < -1000 || c > 1000 {
			return "", 0, fmt.Errorf("each coefficient must be between -1000 and 1000")
		}
	}
	if coeffs[len(coeffs)-1] == 0 {
		return "", 0, fmt.Errorf("the highest-power coefficient can't be 0")
	}
	parts := make([]string, 0, PolynomialShownTerms)
	for x := int64(1); x <= PolynomialShownTerms; x++ {
		parts = append(parts, fmt.Sprintf("f(%d) = %d", x, EvalPolynomial(coeffs, x)))
	}
	clue := strings.Join(parts, ", ") + fmt.Sprintf(", f(%d) = ?", PolynomialShownTerms+1)
	return clue, EvalPolynomial(coeffs, PolynomialShownTerms+1), nil
}
