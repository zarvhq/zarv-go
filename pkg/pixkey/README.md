# pixkey

Classifies and validates a Pix key: CPF, CNPJ, phone, e-mail or random key.

```go
import "github.com/zarvhq/zarv-go/pkg/pixkey"
```

## Overview

Every service validates through this package, so they all accept and refuse the same keys and
agree on what kind each one is. It checks the key's format; it does not ask the Central Bank's
directory whether the key is registered or who owns it. It builds on
[`pkg/nationalid`](../nationalid/README.md) and [`pkg/contact`](../contact/README.md).

## Usage

```go
key, kind, err := pixkey.Parse("529.982.247-25")
// key == "52998224725", kind == pixkey.CPF, err == nil
if errors.Is(err, pixkey.ErrInvalid) {
    // not a Pix key
}
```

The other kinds go through the same function:

```go
pixkey.Parse("(11) 91234-5678")                      // "+5511912345678", pixkey.Phone
pixkey.Parse("Jane.Doe@Example.com")                 // "jane.doe@example.com", pixkey.Email
pixkey.Parse("123E4567-E89B-12D3-A456-426614174000") // lower case, pixkey.Random
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `Parse(raw) (string, Kind, error)` | Classifies and validates a key; returns it as the directory stores it and its kind |
| `Kind`, `CPF`, `CNPJ`, `Phone`, `Email`, `Random` | The kinds of key the directory holds |
| `ErrInvalid` | What `Parse` returns for a value that is not a key |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/pixkey).

## Behavior

- A key is classified by what it can be proven to be, in this order: CPF or CNPJ (check digits),
  phone, e-mail, random key. The order settles the overlap: 11 digits that are a valid CPF are a
  CPF, and a phone otherwise.
- Stored form: a CPF or CNPJ without mask, a phone in E.164 (`+55...`), an e-mail and a random key
  in lower case.
- A phone key is a Brazilian number: a number of another country is refused.
- An e-mail key has at most 77 characters, the directory's limit.
- A random key is a UUID with hyphens, in either case.
- An invalid value returns `""`, `""` and `ErrInvalid`, which never carries the key, because it is
  personal data.
- Pure functions with no state: safe for concurrent use.
