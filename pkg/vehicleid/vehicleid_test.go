package vehicleid

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name, raw, want string
		kind            Kind
		err             error
	}{
		{"mercosur plate", "abc1d23", "ABC1D23", LicensePlate, nil},
		{"masked old plate becomes mercosur", "ABC-1323", "ABC1D23", LicensePlate, nil},
		{"fifth letter outside A-J", "ZZZ9Z99", "", "", ErrInvalidLicensePlate},
		// The check digit of this one is valid.
		{"vin", "1hgcm82633a004352", "1HGCM82633A004352", VIN, nil},
		{"vin that fails the check digit is still a vin", "1HGCM82633A004353", "1HGCM82633A004353", VIN, nil},
		{"vin with a forbidden letter", "1HGCM82633A00435O", "", "", ErrInvalidVIN},
		{"renavam", "639884962", "00639884962", RegistrationNumber, nil},
		{"renavam with a wrong check digit", "00639884963", "", "", ErrInvalidRegistrationNumber},
		{"empty", "", "", "", ErrInvalid},
		{"none of the three", "ABC12", "", "", ErrInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, kind, err := Parse(c.raw)
			if !errors.Is(err, c.err) || got != c.want || kind != c.kind {
				t.Fatalf("Parse(%q) = %q, %q, %v; want %q, %q, %v", c.raw, got, kind, err, c.want, c.kind, c.err)
			}
			if IsValid(c.raw) != (c.err == nil) {
				t.Fatalf("IsValid disagrees with Parse for %q", c.raw)
			}
		})
	}
}

func TestCheckDigitValid(t *testing.T) {
	if !CheckDigitValid("1HGCM82633A004352") {
		t.Fatal("a valid check digit was refused")
	}
	if !CheckDigitValid("1M8GDM9AXKP042788") {
		t.Fatal("a valid X check digit was refused")
	}
	if CheckDigitValid("1HGCM82633A004353") || CheckDigitValid("short") {
		t.Fatal("an invalid check digit was accepted")
	}
}
