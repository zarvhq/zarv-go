package place

import (
	"math"
	"testing"
)

func TestPostalCode(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"01001-000", "01001000"},
		{" 01001000 ", "01001000"},
		{"0100100", ""},
		{"01001-00a", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, err := PostalCode(c.raw)
		if got != c.want || (err == nil) != (c.want != "") {
			t.Fatalf("PostalCode(%q) = %q, %v; want %q", c.raw, got, err, c.want)
		}
	}
}

func TestValidCoordinates(t *testing.T) {
	if !ValidCoordinates(-23.55, -46.63) || !ValidCoordinates(90, 180) {
		t.Fatal("a valid point was refused")
	}
	if ValidCoordinates(91, 0) || ValidCoordinates(0, -181) || ValidCoordinates(math.NaN(), 0) {
		t.Fatal("an invalid point was accepted")
	}
}
