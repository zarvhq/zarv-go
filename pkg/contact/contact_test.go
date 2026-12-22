package contact

import "testing"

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
