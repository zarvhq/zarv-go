# nationalid

Validates and normalizes the Brazilian tax documents of a person (CPF) and of a company (CNPJ),
alphanumeric CNPJ included.

```go
import "github.com/zarvhq/zarv-go/pkg/nationalid"
```

## Overview

Every service validates through this package, so they all accept and refuse the same documents.
It checks the Receita Federal's check digits; it does not check that the document exists or who
owns it.

## Usage

```go
doc, kind, err := nationalid.Parse("12.ABC.345/01DE-35")
// doc == "12ABC34501DE35", kind == nationalid.Company, err == nil
if errors.Is(err, nationalid.ErrInvalid) {
    // not a valid CPF or CNPJ
}
```

When the parsed value is not needed:

```go
nationalid.IsCPF("529.982.247-25")           // true
nationalid.IsCNPJ("11.222.333/0001-81")      // true
nationalid.IsValid("not a document")         // false
canonical := nationalid.Normalize(" 11.222.333/0001-81 ") // "11222333000181", no validation
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `Parse(raw) (string, Kind, error)` | Validates a CPF or CNPJ, masked or not; returns the canonical form and whose it is |
| `IsCPF(raw) bool` | Valid CPF, masked or not |
| `IsCNPJ(raw) bool` | Valid CNPJ, numeric or alphanumeric, masked or not |
| `IsValid(raw) bool` | Valid CPF or CNPJ |
| `Normalize(raw) string` | Canonical form (no mask, upper case) without validating |
| `Kind`, `Person`, `Company` | Whose document it is: a CPF is a `Person`'s, a CNPJ a `Company`'s |
| `ErrInvalid` | What `Parse` returns for an invalid document |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/nationalid).

## Behavior

- Canonical form: surrounding whitespace trimmed, `.`, `-`, `/` and spaces removed, upper case.
- A CPF is exactly 11 digits. A CNPJ is 12 characters from `0-9A-Z` followed by 2 digits; letters
  are accepted only in the first twelve positions.
- A valid result has the canonical form and its `Kind`; an invalid one returns `""`, `""` and
  `ErrInvalid`.
- `ErrInvalid` never carries the document, because it is personal data.
- Pure functions with no state: safe for concurrent use.
