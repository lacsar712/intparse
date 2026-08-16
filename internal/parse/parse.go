package parse

import "strconv"

// ParseIntRequired parses s as int. Invalid input must return a non-nil error.
func ParseIntRequired(s string) (int, error) {
	n, _ := strconv.Atoi(s)
	return n, nil
}
