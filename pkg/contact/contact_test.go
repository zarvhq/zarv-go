package contact

import (
	"errors"
	"strings"
	"testing"
)

func TestPhone(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"mobile", "11987654321", "+5511987654321"},
		{"masked with country code", "+55 (11) 98765-4321", "+5511987654321"},
		{"landline", "1132654321", "+551132654321"},
		// 55 is also an area code: 11 digits are area code and number.
		{"area code 55", "55987654321", "+5555987654321"},
		{"area code out of service", "20987654321", ""},
		{"nine digits not starting with 9", "11887654321", ""},
		{"letters", "11 98765-43a1", ""},
		{"foreign number whose first digits are an area code", "+6591234567", ""},
		{"foreign number with eleven digits", "+33912345678", ""},
		{"another foreign number", "+34912345678", ""},
		{"plus sign in the middle", "11+987654321", ""},
		{"empty", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Phone(c.raw)
			if got != c.want || (err == nil) != (c.want != "") {
				t.Fatalf("Phone(%q) = %q, %v; want %q", c.raw, got, err, c.want)
			}
		})
	}
}

func TestEmail(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"address", " Someone@Example.com ", "someone@example.com"},
		{"no domain dot", "someone@example", ""},
		{"two at signs", "a@b@example.com", ""},
		{"display name", "Someone <someone@example.com>", ""},
		{"space", "some one@example.com", ""},
		{"empty", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Email(c.raw)
			if got != c.want || (err == nil) != (c.want != "") {
				t.Fatalf("Email(%q) = %q, %v; want %q", c.raw, got, err, c.want)
			}
		})
	}
}

func TestParsePhone(t *testing.T) {
	cases := []struct {
		name, raw, region, want string
		err                     error
	}{
		{"BR bare", "(11) 98765-4321", "BR", "+5511987654321", nil},
		{"BR with country code", "+55 11 98765-4321", "", "+5511987654321", nil},
		{"MX", "+52 55 1234 5678", "", "+525512345678", nil},
		{"US", "+1 415-555-2671", "", "+14155552671", nil},
		{"US national", "(415) 555-2671", "US", "+14155552671", nil},
		{"UK", "+44 20 7946 0958", "", "+442079460958", nil},
		{"DE", "+49 30 901820", "", "+4930901820", nil},
		{"JP", "+81 3-1234-5678", "", "+81312345678", nil},
		{"region lowercase and spaces", "11987654321", " br ", "+5511987654321", nil},
		{"00 prefix", "0049 30 901820", "", "+4930901820", nil},
		{"plus wins over region", "+49 30 901820", "BR", "+4930901820", nil},
		{"00 prefix wins over region", "0049 30 901820", "US", "+4930901820", nil},
		{"no region", "11987654321", "", "", ErrNeedsRegion},
		{"blank region", "11987654321", "  ", "", ErrNeedsRegion},
		{"unknown region", "11987654321", "XX", "", ErrInvalidRegion},
		{"three letter region", "11987654321", "BRA", "", ErrInvalidRegion},
		{"invented area code", "(20) 98765-4321", "BR", "", ErrInvalidPhone},
		{"invented area code with plus", "+55 20 98765-4321", "", "", ErrInvalidPhone},
		{"letters", "1-800-FLOWERS", "US", "", ErrInvalidPhone},
		{"extension", "+1 415 555 2671 x123", "", "", ErrInvalidPhone},
		{"ext word", "+1 415 555 2671 ext 12", "", "", ErrInvalidPhone},
		{"plus in the middle", "11+987654321", "BR", "", ErrInvalidPhone},
		{"empty", "", "BR", "", ErrInvalidPhone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParsePhone(c.raw, c.region)
			if got != c.want || !errors.Is(err, c.err) {
				t.Fatalf("ParsePhone(%q, %q) = %q, %v; want %q, %v", c.raw, c.region, got, err, c.want, c.err)
			}
			if err != nil {
				for _, in := range []string{"987654321", "5552671", "FLOWERS", "x123"} {
					if strings.Contains(err.Error(), in) {
						t.Fatalf("error carries the input: %v", err)
					}
				}
			}
		})
	}
}

func TestPhoneRegion(t *testing.T) {
	for _, c := range []struct{ e164, want string }{
		{"+5511987654321", "BR"}, {"+525512345678", "MX"}, {"+14155552671", "US"},
		{"+442079460958", "GB"}, {"+4930901820", "DE"}, {"+81312345678", "JP"},
	} {
		got, err := PhoneRegion(c.e164)
		if got != c.want || err != nil {
			t.Fatalf("PhoneRegion(%q) = %q, %v; want %q", c.e164, got, err, c.want)
		}
		// round trip: the region parses the national form back to the same number.
		if back, err := ParsePhone(c.e164, ""); back != c.e164 || err != nil {
			t.Fatalf("round trip %q = %q, %v", c.e164, back, err)
		}
	}
	for _, bad := range []string{"", "5511987654321", "+55", "+5520987654321", "+1abc"} {
		if got, err := PhoneRegion(bad); got != "" || !errors.Is(err, ErrInvalidPhone) {
			t.Fatalf("PhoneRegion(%q) = %q, %v", bad, got, err)
		}
	}
}

func TestEmailInternational(t *testing.T) {
	cases := []struct{ name, raw, want string }{
		{"ascii domain upper", "User@Exemplo.COM.br", "user@exemplo.com.br"},
		{"unicode domain", "ana@bücher.example", "ana@xn--bcher-kva.example"},
		{"unicode domain upper", "Ana@BÜCHER.Example", "ana@xn--bcher-kva.example"},
		{"unicode local part", "José@example.com", "josé@example.com"},
		{"unicode both", "José@bücher.example", "josé@xn--bcher-kva.example"},
		{"invalid unicode domain", "ana@bü cher.example", ""},
		{"unicode domain no dot", "ana@bücher", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Email(c.raw)
			if got != c.want || (err == nil) != (c.want != "") {
				t.Fatalf("Email(%q) = %q, %v; want %q", c.raw, got, err, c.want)
			}
		})
	}
}
