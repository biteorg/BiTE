package mathsciphers

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Each user's puzzle wallet gets its own randomly made puzzle. The answer is
// the wallet's key: it is never stored, only HashAnswer(scheme, salt, answer).
// The salt ties the hash to one user's wallet, so equal answers in two users'
// wallets still hash differently.

// Puzzle is what a user sees (Clue, Hint) plus the stored key hash.
type Puzzle struct {
	Clue       string
	Hint       string
	AnswerHash string
}

// CaesarWords are the secret words a Caesar puzzle wallet can hide.
var CaesarWords = []string{
	"HYPOTENUSE", "PARABOLA", "INTEGER", "FRACTION", "QUOTIENT", "DIVISOR",
	"POLYGON", "TANGENT", "RADIUS", "VECTOR", "MATRIX", "LOGARITHM",
	"EXPONENT", "THEOREM", "SEQUENCE", "SYMMETRY", "ALGEBRA", "CALCULUS",
	"PERIMETER", "DIAMETER", "QUADRATIC", "FACTORIAL", "PRIME NUMBER",
	"RIGHT ANGLE", "SQUARE ROOT", "GOLDEN RATIO", "PI DAY", "LONG DIVISION",
}

// BrainwalletPhrases is the attacker's dictionary: short, well-known sayings.
// The hint shows it, because real attackers had lists like this.
var BrainwalletPhrases = []string{
	"two plus two is four", "pythagoras was right", "pi is irrational",
	"zero is even", "one is not prime", "maths is fun", "practice makes perfect",
	"show your working", "divide and conquer", "the answer is forty two",
	"to infinity and beyond", "a square has four sides", "minus times minus is plus",
	"all triangles have three angles", "seven is a lucky number",
	"the sum of angles is one eighty", "never divide by zero", "e to the i pi",
	"x marks the spot", "keep calm and do maths",
}

func randInt(min, max int64) int64 { // inclusive
	n, err := rand.Int(rand.Reader, big.NewInt(max-min+1))
	if err != nil {
		panic(err) // the OS random source failing is not recoverable
	}
	return min + n.Int64()
}

func randomPrime(min, max int64) int64 {
	for {
		p := randInt(min, max) | 1
		if p <= max && big.NewInt(p).ProbablyPrime(30) {
			return p
		}
	}
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// GeneratePuzzle makes a new random puzzle of the given scheme.
func GeneratePuzzle(scheme, salt string) (Puzzle, error) {
	switch scheme {
	case "CAESAR":
		word := CaesarWords[randInt(0, int64(len(CaesarWords)-1))]
		shift := int(randInt(1, 25))
		return Puzzle{
			Clue:       CaesarEncrypt(word, shift),
			Hint:       "A maths word (or two), every letter shifted along the alphabet by the same secret number.",
			AnswerHash: AnswerHash(salt, word),
		}, nil

	case "PYTHAGORAS":
		for {
			m, n, k := randInt(2, 12), randInt(1, 11), randInt(1, 6)
			if n >= m || gcd(m, n) != 1 || (m-n)%2 == 0 {
				continue
			}
			a, b, c := k*(m*m-n*n), k*2*m*n, k*(m*m+n*n)
			if c > 1000 {
				continue
			}
			hidden := []string{"A", "B", "C"}[randInt(0, 2)]
			clue, answer, err := PythagorasPuzzle(a, b, c, hidden)
			if err != nil {
				return Puzzle{}, err
			}
			return Puzzle{Clue: clue, Hint: "Use a² + b² = c².", AnswerHash: IntegerAnswerHash(salt, answer)}, nil
		}

	case "POLYNOMIAL":
		degree := randInt(2, 4)
		coeffs := make([]int64, degree+1)
		for i := range coeffs {
			coeffs[i] = randInt(-20, 20)
		}
		for coeffs[degree] == 0 {
			coeffs[degree] = randInt(-9, 9)
		}
		clue, answer, err := PolynomialPuzzle(coeffs)
		if err != nil {
			return Puzzle{}, err
		}
		return Puzzle{
			Clue:       clue,
			Hint:       fmt.Sprintf("The hidden polynomial has degree %d, so its %s differences are constant.", degree, ordinal(degree)),
			AnswerHash: IntegerAnswerHash(salt, answer),
		}, nil

	case "BRAINWALLET":
		phrase := BrainwalletPhrases[randInt(0, int64(len(BrainwalletPhrases)-1))]
		clue, err := BrainwalletPuzzle(phrase)
		if err != nil {
			return Puzzle{}, err
		}
		return Puzzle{
			Clue:       clue,
			Hint:       "An attacker's dictionary of common sayings: " + strings.Join(BrainwalletPhrases, " · "),
			AnswerHash: PhraseAnswerHash(salt, phrase),
		}, nil

	case "RSA":
		for {
			p, q := randomPrime(1_000, 999_983), randomPrime(1_000, 999_983)
			if p == q || p*q > RSAMaxModulus {
				continue
			}
			m := randInt(2, min64(p*q-1, 999_999))
			clue, answer, err := RSAPuzzle(p, q, 65537, m)
			if err != nil {
				continue // e shares a factor with φ(n); pick other primes
			}
			return Puzzle{Clue: clue, Hint: "Factor n by trial division up to √n.", AnswerHash: IntegerAnswerHash(salt, answer)}, nil
		}
	}
	return Puzzle{}, fmt.Errorf("unknown scheme %q", scheme)
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func ordinal(n int64) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	}
	return strconv.FormatInt(n, 10) + "th"
}

// HashAnswer turns a typed answer into the stored form for its scheme.
// A non-empty problem means the answer isn't the right kind (and no hash).
func HashAnswer(scheme, salt, answer string) (hash, problem string) {
	switch scheme {
	case "BRAINWALLET":
		if NormalisePhrase(answer) == "" {
			return "", "Type the phrase you think made the key."
		}
		return PhraseAnswerHash(salt, answer), ""
	case "PYTHAGORAS", "POLYNOMIAL", "RSA":
		n := NormaliseInteger(answer)
		if n == "" {
			return "", "Type the key as a whole number, like 29."
		}
		value, err := strconv.ParseInt(n, 10, 64)
		if err != nil {
			return "", "That number is too big."
		}
		return IntegerAnswerHash(salt, value), ""
	default:
		if NormaliseLetters(answer) == "" {
			return "", "Type the key using letters A to Z."
		}
		return AnswerHash(salt, answer), ""
	}
}
