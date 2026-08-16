package parse_test

import (
	"testing"

	"example.com/intparse/internal/parse"
)

func TestBadInputErrors(t *testing.T) {
	_, err := parse.ParseIntRequired("x")
	if err == nil {
		t.Fatal("want error for non-integer")
	}
}

func TestZeroOK(t *testing.T) {
	n, err := parse.ParseIntRequired("0")
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("n=%d", n)
	}
}
