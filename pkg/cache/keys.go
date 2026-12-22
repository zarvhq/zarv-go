package cache

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// ErrNoHashKey is returned by Keys.Hashed when no hash key was set.
var ErrNoHashKey = errors.New("cache: Keys.Hashed needs a hash key (WithHashKey)")

// Keys builds the keys of one service on a cache that many services share, so no two of
// them can write the same key and one service's keys can be listed or removed by its prefix.
//
// The shape is <service>:<domain>[:<part>...], for example "orders:price:42". Parts are
// joined with ":", and a part that holds ":", whitespace or a control byte is escaped
// (injectively, so two different parts never give the same key). Version a key by putting it
// in the domain ("price.v2") when the stored shape changes: the old keys expire on their own.
type Keys struct {
	service string
	hashKey []byte
}

// KeysOption configures Keys.
type KeysOption func(*Keys)

// WithHashKey sets the secret Hashed keys are derived with.
func WithHashKey(key []byte) KeysOption { return func(k *Keys) { k.hashKey = key } }

// NewKeys returns the builder for service. It panics on an empty service name: a key with no
// owner is the bug this type exists to prevent, and it is a programming error, not an input.
func NewKeys(service string, opts ...KeysOption) Keys {
	if strings.TrimSpace(service) == "" {
		panic("cache: NewKeys needs a service name")
	}
	k := Keys{service: escape(service)}
	for _, o := range opts {
		o(&k)
	}
	return k
}

// Prefix is "<service>:", for NewCache and other prefix-taking clients, and for listing.
func (k Keys) Prefix() string { return k.service + ":" }

// Key is <service>:<domain>:<part>...
func (k Keys) Key(domain string, parts ...string) string {
	var b strings.Builder
	b.WriteString(k.service)
	b.WriteByte(':')
	b.WriteString(escape(domain))
	for _, p := range parts {
		b.WriteByte(':')
		b.WriteString(escape(p))
	}
	return b.String()
}

// Hashed is Key for a value that is personal data (a CPF, an e-mail, a phone number): the key
// would otherwise show it in the slow log, in MONITOR and in every log line. The part is an
// HMAC-SHA256 under the hash key, never a bare hash: a document number has so few possible
// values that a bare hash is reversed by trying them all.
func (k Keys) Hashed(domain, secret string) (string, error) {
	if len(k.hashKey) == 0 {
		return "", ErrNoHashKey
	}
	m := hmac.New(sha256.New, k.hashKey)
	m.Write([]byte(secret))
	return k.Key(domain, hex.EncodeToString(m.Sum(nil))), nil
}

// escape makes a part safe to join: "%", ":" , whitespace and control bytes become %XX.
func escape(s string) string {
	const hexd = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' || c == ':' || c <= ' ' || c == 0x7f {
			b.WriteByte('%')
			b.WriteByte(hexd[c>>4])
			b.WriteByte(hexd[c&0xf])
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}
