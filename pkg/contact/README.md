# contact

Validates and normalizes the ways a person is reached in Brazil: phone number and e-mail address.

```go
import "github.com/zarvhq/zarv-go/pkg/contact"
```

## Overview

Every service validates through this package, so they all accept and refuse the same values. It
checks the shape of a value; it does not check that the number is in service or that the mailbox
exists. Foreign phone numbers are refused: use it only where a Brazilian number is expected.
[`pkg/pixkey`](../pixkey/README.md) builds on it.

## Usage

```go
phone, err := contact.Phone("(11) 91234-5678")
// phone == "+5511912345678", err == nil
if errors.Is(err, contact.ErrInvalidPhone) {
    // not a Brazilian phone number
}
```

An e-mail address:

```go
email, err := contact.Email(" Jane.Doe@Example.com ")
// email == "jane.doe@example.com", err == nil
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `Phone(raw) (string, error)` | Validates a Brazilian number, masked or not, with or without the country code; returns it in E.164 (`+55...`) |
| `Email(raw) (string, error)` | Validates the shape of an address; returns it trimmed and in lower case |
| `ErrInvalidPhone`, `ErrInvalidEmail` | What each function returns for an invalid value |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/contact).

## Behavior

- A phone is an area code in service followed by 8 digits (landline) or by 9 digits starting with
  `9` (mobile). `.`, `-`, `(`, `)` and spaces are removed first.
- A leading `55` is read as the country code only when 12 or 13 digits are given. A leading `+`
  must be followed by `55`: a number of another country is refused, never read as a Brazilian one.
- An e-mail is one address with one `@`, a dot in the domain and at most 254 characters. A display
  name (`Jane <jane@example.com>`) is refused.
- An invalid value returns `""` and the error. The errors never carry the value, because it is
  personal data.
- Pure functions with no state: safe for concurrent use.
