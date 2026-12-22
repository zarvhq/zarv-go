// Package contact validates the ways a person is reached in Brazil (phone and
// e-mail), so that every service accepts and refuses the same ones.
package contact

import (
	"errors"
	"net/mail"
	"strings"
)

// The errors never carry the value: it is personal data.
var (
	ErrInvalidPhone = errors.New("invalid phone")
	ErrInvalidEmail = errors.New("invalid email")
)

// Brazilian area codes in service, per Anatel.
var areaCodes = map[string]bool{
	"11": true, "12": true, "13": true, "14": true, "15": true, "16": true, "17": true, "18": true, "19": true,
	"21": true, "22": true, "24": true, "27": true, "28": true,
	"31": true, "32": true, "33": true, "34": true, "35": true, "37": true, "38": true,
	"41": true, "42": true, "43": true, "44": true, "45": true, "46": true, "47": true, "48": true, "49": true,
	"51": true, "53": true, "54": true, "55": true,
	"61": true, "62": true, "63": true, "64": true, "65": true, "66": true, "67": true, "68": true, "69": true,
	"71": true, "73": true, "74": true, "75": true, "77": true, "79": true,
	"81": true, "82": true, "83": true, "84": true, "85": true, "86": true, "87": true, "88": true, "89": true,
	"91": true, "92": true, "93": true, "94": true, "95": true, "96": true, "97": true, "98": true, "99": true,
}

var phoneMask = strings.NewReplacer(".", "", "-", "", "(", "", ")", "", " ", "")

// Phone validates a Brazilian number, masked or not, with or without the 55
// country code: an area code in service and 8 digits, or 9 starting with 9.
// It returns the number in E.164 (+55...).
func Phone(raw string) (string, error) {
	// A leading + announces a country code: only 55 is accepted, so a foreign
	// number is never read as a Brazilian one.
	p, international := strings.CutPrefix(phoneMask.Replace(strings.TrimSpace(raw)), "+")
	for _, r := range p {
		if r < '0' || r > '9' {
			return "", ErrInvalidPhone
		}
	}
	// A 55 prefix is a country code only when 12 or 13 digits are given.
	if n := len(p); (n == 12 || n == 13) && strings.HasPrefix(p, "55") {
		p = p[2:]
	} else if international {
		return "", ErrInvalidPhone
	}
	if (len(p) == 10 || len(p) == 11) && areaCodes[p[:2]] && (len(p) == 10 || p[2] == '9') {
		return "+55" + p, nil
	}
	return "", ErrInvalidPhone
}

// Email validates the shape of an address and returns it in lower case.
// shortcut: shape only, deliverability is the mail provider's to say.
func Email(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	at := strings.LastIndexByte(v, '@')
	a, err := mail.ParseAddress(v)
	if err != nil || a.Address != v || len(v) > 254 || at < 1 || strings.Count(v, "@") != 1 || !strings.Contains(v[at+1:], ".") {
		return "", ErrInvalidEmail
	}
	return v, nil
}
