package nationalid

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		name, raw, want string
		kind            Kind
		ok              bool
	}{
		{"cpf", "52998224725", "52998224725", Person, true},
		{"masked cpf", " 529.982.247-25 ", "52998224725", Person, true},
		{"cpf with a wrong check digit", "52998224724", "", "", false},
		{"cpf of one repeated digit", "11111111111", "", "", false},
		{"cnpj", "11222333000181", "11222333000181", Company, true},
		{"masked cnpj", "11.222.333/0001-81", "11222333000181", Company, true},
		{"cnpj with a wrong check digit", "11222333000182", "", "", false},
		// The Receita Federal's own example of the alphanumeric format.
		{"alphanumeric cnpj", "12.ABC.345/01DE-35", "12ABC34501DE35", Company, true},
		{"alphanumeric cnpj in lower case", "12abc34501de35", "12ABC34501DE35", Company, true},
		{"alphanumeric cnpj with a wrong check digit", "12ABC34501DE36", "", "", false},
		{"letters in the check digits", "12ABC34501DE3A", "", "", false},
		{"letters in a cpf", "5299822472A", "", "", false},
		{"empty", "", "", "", false},
		{"wrong length", "1234567890", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, kind, err := Parse(c.raw)
			if (err == nil) != c.ok || got != c.want || kind != c.kind {
				t.Fatalf("Parse(%q) = %q, %q, %v; want %q, %q, ok=%v", c.raw, got, kind, err, c.want, c.kind, c.ok)
			}
			if IsValid(c.raw) != c.ok || IsCPF(c.raw) != (c.ok && c.kind == Person) || IsCNPJ(c.raw) != (c.ok && c.kind == Company) {
				t.Fatalf("IsValid/IsCPF/IsCNPJ disagree with Parse for %q", c.raw)
			}
		})
	}
}
