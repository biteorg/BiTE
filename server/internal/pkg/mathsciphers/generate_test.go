package mathsciphers

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Each generated puzzle must be solvable with the wallet's own maths, and the
// solution must match the stored key hash (and no other wallet's).
func TestGeneratedPuzzlesAreSolvable(t *testing.T) {
	for i := 0; i < 200; i++ {
		salt := fmt.Sprintf("w/user-%d", i)

		// Caesar: try all 25 shifts; one must be a listed word.
		p, err := GeneratePuzzle("CAESAR", salt)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for k := 1; k < 26; k++ {
			if h, _ := HashAnswer("CAESAR", salt, CaesarDecrypt(p.Clue, k)); HashEqual(h, p.AnswerHash) {
				found = true
			}
		}
		if !found {
			t.Fatalf("Caesar %q not solvable", p.Clue)
		}

		// Pythagoras: compute the missing side.
		p, _ = GeneratePuzzle("PYTHAGORAS", salt)
		nums := regexp.MustCompile(`= (\d+)`).FindAllStringSubmatch(p.Clue, -1)
		if len(nums) != 2 {
			t.Fatalf("Pythagoras clue %q", p.Clue)
		}
		x, _ := strconv.ParseInt(nums[0][1], 10, 64)
		y, _ := strconv.ParseInt(nums[1][1], 10, 64)
		var ans int64
		if strings.Contains(p.Clue, "hypotenuse c = ?") {
			ans = isqrt(x*x + y*y)
		} else {
			ans = isqrt(y*y - x*x)
		}
		if h, _ := HashAnswer("PYTHAGORAS", salt, strconv.FormatInt(ans, 10)); !HashEqual(h, p.AnswerHash) {
			t.Fatalf("Pythagoras %q: %d not accepted", p.Clue, ans)
		}

		// Polynomial: finite differences on f(1)..f(5).
		p, _ = GeneratePuzzle("POLYNOMIAL", salt)
		vals := regexp.MustCompile(`-?\d+`).FindAllString(regexp.MustCompile(`f\(\d\) = `).ReplaceAllString(p.Clue, ""), -1)
		var seq []int64
		for _, v := range vals {
			n, _ := strconv.ParseInt(v, 10, 64)
			seq = append(seq, n)
		}
		if len(seq) < 5 {
			t.Fatalf("polynomial clue %q", p.Clue)
		}
		next := nextByDifferences(seq[len(seq)-5:])
		if h, _ := HashAnswer("POLYNOMIAL", salt, strconv.FormatInt(next, 10)); !HashEqual(h, p.AnswerHash) {
			t.Fatalf("polynomial %q: %d not accepted", p.Clue, next)
		}

		// Brainwallet: try the dictionary.
		p, _ = GeneratePuzzle("BRAINWALLET", salt)
		ok := false
		for _, phrase := range BrainwalletPhrases {
			if strings.Contains(p.Clue, BrainwalletFingerprint(phrase)) {
				h, _ := HashAnswer("BRAINWALLET", salt, phrase)
				ok = HashEqual(h, p.AnswerHash)
			}
		}
		if !ok {
			t.Fatal("brainwallet not solvable from the dictionary")
		}

		// RSA: factor n, decrypt c.
		p, _ = GeneratePuzzle("RSA", salt)
		m := regexp.MustCompile(`n = (\d+), e = (\d+), c = (\d+)`).FindStringSubmatch(p.Clue)
		n, _ := strconv.ParseInt(m[1], 10, 64)
		e, _ := strconv.ParseInt(m[2], 10, 64)
		c, _ := strconv.ParseInt(m[3], 10, 64)
		var f int64 = 2
		for n%f != 0 {
			f++
		}
		phi := big.NewInt((f - 1) * (n/f - 1))
		d := new(big.Int).ModInverse(big.NewInt(e), phi)
		msg := new(big.Int).Exp(big.NewInt(c), d, big.NewInt(n)).Int64()
		if h, _ := HashAnswer("RSA", salt, strconv.FormatInt(msg, 10)); !HashEqual(h, p.AnswerHash) {
			t.Fatalf("RSA %q: m=%d not accepted", p.Clue, msg)
		}
		if h, _ := HashAnswer("RSA", salt+"x", strconv.FormatInt(msg, 10)); HashEqual(h, p.AnswerHash) {
			t.Fatal("the same answer must not open another user's wallet hash")
		}
	}
}

func isqrt(v int64) int64 {
	r := int64(0)
	for (r+1)*(r+1) <= v {
		r++
	}
	return r
}

func nextByDifferences(s []int64) int64 {
	rows := [][]int64{s}
	for {
		last := rows[len(rows)-1]
		allSame := true
		for _, v := range last {
			if v != last[0] {
				allSame = false
			}
		}
		if allSame || len(last) == 1 {
			break
		}
		next := make([]int64, len(last)-1)
		for i := range next {
			next[i] = last[i+1] - last[i]
		}
		rows = append(rows, next)
	}
	var add int64
	for i := len(rows) - 1; i >= 0; i-- {
		add = rows[i][len(rows[i])-1] + add
	}
	return add
}

func TestHashAnswerProblems(t *testing.T) {
	if _, p := HashAnswer("RSA", "s", "abc"); p == "" {
		t.Fatal("letters must be refused for a number key")
	}
	if _, p := HashAnswer("CAESAR", "s", "123"); p == "" {
		t.Fatal("digits must be refused for a letter key")
	}
	if _, p := HashAnswer("BRAINWALLET", "s", "   "); p == "" {
		t.Fatal("empty phrase must be refused")
	}
}
