package mathsciphers

import "fmt"

func fmtSscanf(clue string, n, c *int64) (int, error) {
	var e int64
	return fmt.Sscanf(clue, "n = %d, e = %d, c = %d.", n, &e, c)
}
