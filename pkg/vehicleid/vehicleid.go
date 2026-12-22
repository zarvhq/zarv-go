// Package vehicleid recognizes and validates the documents that identify a
// vehicle in Brazil (license plate, VIN and Renavam, the national registration
// number), so that every service accepts and refuses the same ones.
package vehicleid

import (
	"errors"
	"regexp"
	"strings"
)

// Kind says which document it is.
type Kind string

// The documents a vehicle is identified by.
const (
	LicensePlate       Kind = "licensePlate"
	VIN                Kind = "vin"
	RegistrationNumber Kind = "registrationNumber"
)

// The errors never carry the document. ErrInvalid is a value that is none of
// the three; the others are a value of the right shape that fails its rule.
var (
	ErrInvalid                   = errors.New("invalid vehicle document")
	ErrInvalidLicensePlate       = errors.New("invalid license plate")
	ErrInvalidVIN                = errors.New("invalid vin")
	ErrInvalidRegistrationNumber = errors.New("invalid registration number")
)

var (
	renavamRe = regexp.MustCompile(`^[0-9]{9,11}$`)
	// Old (ABC1234) and Mercosur (ABC1D23) plates.
	plateShapeRe = regexp.MustCompile(`^[A-Z]{3}[0-9][A-Z0-9][0-9]{2}$`)
	// The fifth character of a Mercosur plate stands for the digit it
	// replaced (A=0 ... J=9), so no plate carries K to Z there.
	plateRe    = regexp.MustCompile(`^[A-Z]{3}[0-9][A-J0-9][0-9]{2}$`)
	vinShapeRe = regexp.MustCompile(`^[A-Z0-9]{17}$`)
	// ISO 3779: 17 characters, never I, O or Q.
	vinRe = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)
)

// Parse recognizes a vehicle document by its format, masked or not, and
// returns its canonical form: a plate in the Mercosur spelling, a VIN in upper
// case, a Renavam padded to 11 digits.
//
// The VIN check digit (position 9) is not enforced: it is mandatory only in
// North America and China, and real vehicles built there for other markets
// fail it. CheckDigitValid reports it for whoever wants to show it.
func Parse(raw string) (string, Kind, error) {
	v := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 32
		case r >= 'A' && r <= 'Z' || r >= '0' && r <= '9':
			return r
		}
		return -1
	}, raw)
	switch {
	case renavamRe.MatchString(v):
		v = strings.Repeat("0", 11-len(v)) + v
		if !renavamCheckDigitValid(v) {
			return "", "", ErrInvalidRegistrationNumber
		}
		return v, RegistrationNumber, nil
	case plateShapeRe.MatchString(v):
		if !plateRe.MatchString(v) {
			return "", "", ErrInvalidLicensePlate
		}
		if d := v[4]; d >= '0' && d <= '9' { // old spelling to Mercosur
			v = v[:4] + string('A'+rune(d-'0')) + v[5:]
		}
		return v, LicensePlate, nil
	case vinShapeRe.MatchString(v):
		if !vinRe.MatchString(v) {
			return "", "", ErrInvalidVIN
		}
		return v, VIN, nil
	}
	return "", "", ErrInvalid
}

// IsValid reports whether raw is a valid plate, VIN or Renavam.
func IsValid(raw string) bool {
	_, _, err := Parse(raw)
	return err == nil
}

// renavamCheckDigitValid checks the last of 11 digits against the first ten,
// weighted 3298765432, modulo 11 (10 counts as 0).
func renavamCheckDigitValid(d string) bool {
	const weights = "3298765432"
	sum := 0
	for i := range 10 {
		sum += int(d[i]-'0') * int(weights[i]-'0')
	}
	dv := sum * 10 % 11
	if dv == 10 {
		dv = 0
	}
	return dv == int(d[10]-'0')
}

// CheckDigitValid verifies position 9 of a canonical VIN (ISO 3779 / 49 CFR
// 565 weights, modulo 11). It is information, not a reason to refuse a VIN.
func CheckDigitValid(vin string) bool {
	if !vinRe.MatchString(vin) {
		return false
	}
	// Values of A to Z; I, O and Q never reach here.
	const values = "12345678012345070923456789"
	weights := [17]int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := range 17 {
		c := vin[i]
		n := int(c - '0')
		if c >= 'A' {
			n = int(values[c-'A'] - '0')
		}
		sum += n * weights[i]
	}
	want := byte('0' + sum%11)
	if sum%11 == 10 {
		want = 'X'
	}
	return vin[8] == want
}
