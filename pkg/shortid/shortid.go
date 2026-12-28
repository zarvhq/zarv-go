// Package shortid makes the short ids Zarv gives to what a client names in a
// URL or a payload: a random UUID written in 22 characters, so that an id says
// nothing about how many records exist, the way a counted id does.
package shortid

import (
	"crypto/rand"
	"math/big"
)

// Len is the length of every id.
const Len = 22

// The alphabet leaves out the characters read as one another (0 and O, 1, I and l).
const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var base = big.NewInt(int64(len(alphabet)))

// New draws an id: a version 4 UUID (122 random bits) encoded by Encode.
func New() string {
	var u [16]byte
	if _, err := rand.Read(u[:]); err != nil {
		// crypto/rand does not fail on a supported platform; an id that is not random must never leave.
		panic("shortid: no randomness: " + err.Error())
	}
	u[6] = u[6]&0x0f | 0x40
	u[8] = u[8]&0x3f | 0x80
	return Encode(u)
}

// Encode writes the 16 bytes of a UUID as an id, most significant digit
// first, padded to Len with the alphabet's first character. A database can
// make the same id from the same UUID (see the README for the SQL).
func Encode(u [16]byte) string {
	n, digit := new(big.Int).SetBytes(u[:]), new(big.Int)
	out := make([]byte, Len)
	for i := Len - 1; i >= 0; i-- {
		n.DivMod(n, base, digit)
		out[i] = alphabet[digit.Int64()]
	}
	return string(out)
}

// IsValid reports whether s has the form of an id: Len characters of the
// alphabet. It does not say that anything has that id.
func IsValid(s string) bool {
	if len(s) != Len {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !inAlphabet(s[i]) {
			return false
		}
	}
	return true
}

func inAlphabet(c byte) bool {
	for i := 0; i < len(alphabet); i++ {
		if alphabet[i] == c {
			return true
		}
	}
	return false
}
