// Package nationalid validates the Brazilian tax documents of a person (CPF)
// and of a company (CNPJ), the alphanumeric CNPJ included, so that every
// service accepts and refuses the same documents.
package nationalid

import (
	"errors"
	"regexp"
	"strings"

	"github.com/paemuri/brdoc/v3"
)

// Kind says whose document it is.
type Kind string

// Whose document it is: a CPF is a Person's, a CNPJ a Company's.
const (
	Person  Kind = "person"
	Company Kind = "company"
)

// ErrInvalid never carries the document: it is personal data.
var ErrInvalid = errors.New("invalid national id")

var (
	cpfRe  = regexp.MustCompile(`^[0-9]{11}$`)
	cnpjRe = regexp.MustCompile(`^[0-9A-Z]{12}[0-9]{2}$`)
	mask   = strings.NewReplacer(".", "", "-", "", "/", "", " ", "")
)

// Normalize returns the canonical form of a document: no mask, upper case.
// It does not validate.
func Normalize(raw string) string {
	return strings.ToUpper(mask.Replace(strings.TrimSpace(raw)))
}

// Parse validates a CPF or a CNPJ, masked or not, and returns its canonical
// form and whose it is. The check digits are the Receita Federal's; a CNPJ may
// carry letters in its first twelve positions.
func Parse(raw string) (string, Kind, error) {
	d := Normalize(raw)
	switch {
	case cpfRe.MatchString(d) && brdoc.IsCPF(d):
		return d, Person, nil
	case cnpjRe.MatchString(d) && brdoc.IsCNPJ(d):
		return d, Company, nil
	}
	return "", "", ErrInvalid
}

// IsCPF reports whether raw is a valid CPF, masked or not.
func IsCPF(raw string) bool {
	_, kind, err := Parse(raw)
	return err == nil && kind == Person
}

// IsCNPJ reports whether raw is a valid CNPJ, numeric or alphanumeric, masked or not.
func IsCNPJ(raw string) bool {
	_, kind, err := Parse(raw)
	return err == nil && kind == Company
}

// IsValid reports whether raw is a valid CPF or CNPJ.
func IsValid(raw string) bool {
	_, _, err := Parse(raw)
	return err == nil
}
