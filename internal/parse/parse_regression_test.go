package parse_test

import (
	"testing"

	"example.com/intparse/internal/parse"
)

// TestParseIntRequiredRegression guards against the original bug where invalid
// input returned a nil error. It must stay in a separate file so existing
// *_test.go are left untouched.
func TestParseIntRequiredRegression(t *testing.T) {
	cases := []string{
		"",     // empty string is not an integer
		"x",    // non-numeric
		"1.5",  // float is not a valid int
		" ",    // whitespace only
		"1 2",  // interior whitespace
		"+",    // sign without digits
		"999999999999999999999999999999", // overflow
	}
	for _, s := range cases {
		s := s
		t.Run("invalid:"+s, func(t *testing.T) {
			n, err := parse.ParseIntRequired(s)
			if err == nil {
				t.Fatalf("ParseIntRequired(%q) = (%d, nil); want non-nil error", s, n)
			}
		})
	}
}

// TestParseIntRequiredValid covers legitimate integer inputs so the fix does
// not regress valid parsing.
func TestParseIntRequiredValid(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"0", 0},
		{"42", 42},
		{"-42", -42},
		{"+7", 7},
	}
	for _, c := range cases {
		c := c
		t.Run("valid:"+c.in, func(t *testing.T) {
			n, err := parse.ParseIntRequired(c.in)
			if err != nil {
				t.Fatalf("ParseIntRequired(%q) unexpected error: %v", c.in, err)
			}
			if n != c.want {
				t.Fatalf("ParseIntRequired(%q) = %d; want %d", c.in, n, c.want)
			}
		})
	}
}
