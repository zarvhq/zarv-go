package pixkey

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		name, raw, want string
		kind            Kind
	}{
		{"cpf", "529.982.247-25", "52998224725", CPF},
		{"cnpj", "11.222.333/0001-81", "11222333000181", CNPJ},
		{"eleven digits that are not a cpf are a phone", "11987654321", "+5511987654321", Phone},
		{"phone with country code", "+5511987654321", "+5511987654321", Phone},
		{"email", "Someone@Example.com", "someone@example.com", Email},
		{"random key", "123E4567-E89B-12D3-A456-426614174000", "123e4567-e89b-12d3-a456-426614174000", Random},
		{"foreign phone", "+6591234567", "", ""},
		{"foreign phone with eleven digits", "+33912345678", "", ""},
		{"nothing provable", "not a key", "", ""},
		{"empty", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, kind, err := Parse(c.raw)
			if got != c.want || kind != c.kind || (err == nil) != (c.want != "") {
				t.Fatalf("Parse(%q) = %q, %q, %v; want %q, %q", c.raw, got, kind, err, c.want, c.kind)
			}
		})
	}
}
