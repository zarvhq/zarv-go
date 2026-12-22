// Package pixkey classifies and validates a Pix key, so that every service
// accepts and refuses the same ones.
package pixkey

import (
	"errors"
	"regexp"
	"strings"

	"github.com/zarvhq/zarv-go/pkg/contact"
	"github.com/zarvhq/zarv-go/pkg/nationalid"
)

// Kind says what the key is.
type Kind string

// The kinds of key the Central Bank's directory holds.
const (
	CPF    Kind = "cpf"
	CNPJ   Kind = "cnpj"
	Phone  Kind = "phone"
	Email  Kind = "email"
	Random Kind = "random"
)

// ErrInvalid never carries the key: it is personal data.
var ErrInvalid = errors.New("invalid pix key")

var randomRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// The directory's limit for an e-mail key.
const maxEmailLen = 77

// Parse classifies a key by what it can be proven to be, in order: CPF or CNPJ
// (check digits), phone, e-mail, random key. The order settles the overlaps:
// 11 digits that are a valid CPF are a CPF, and a phone otherwise. It returns
// the key as the directory stores it.
func Parse(raw string) (string, Kind, error) {
	s := strings.TrimSpace(raw)
	if d, kind, err := nationalid.Parse(s); err == nil {
		if kind == nationalid.Person {
			return d, CPF, nil
		}
		return d, CNPJ, nil
	}
	if p, err := contact.Phone(s); err == nil { //nolint:staticcheck // Pix phone keys are Brazil-only by spec
		return p, Phone, nil
	}
	if e, err := contact.Email(s); err == nil && len(e) <= maxEmailLen {
		return e, Email, nil
	}
	if l := strings.ToLower(s); randomRe.MatchString(l) {
		return l, Random, nil
	}
	return "", "", ErrInvalid
}
