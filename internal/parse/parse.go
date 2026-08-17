package parse

import "strconv"

// ParseIntRequired parses s as int. Invalid input must return a non-nil error.
func ParseIntRequired(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}
