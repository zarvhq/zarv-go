// Package place validates the ways a location is given (Brazilian postal code
// and coordinates), so that every service accepts and refuses the same ones.
package place

import (
	"errors"
	"math"
	"regexp"
	"strings"
)

// ErrInvalidPostalCode is a value that is not a CEP.
var ErrInvalidPostalCode = errors.New("invalid postal code")

var (
	postalCodeRe   = regexp.MustCompile(`^[0-9]{8}$`)
	postalCodeMask = strings.NewReplacer("-", "", ".", "", " ", "")
)

// PostalCode validates a CEP, masked or not, and returns its 8 digits. It
// does not say whether the CEP exists.
func PostalCode(raw string) (string, error) {
	v := postalCodeMask.Replace(strings.TrimSpace(raw))
	if !postalCodeRe.MatchString(v) {
		return "", ErrInvalidPostalCode
	}
	return v, nil
}

// ValidCoordinates reports whether lat and lng are a point on Earth.
func ValidCoordinates(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180 && !math.IsNaN(lat) && !math.IsNaN(lng)
}
