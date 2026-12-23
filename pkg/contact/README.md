# contact

Validates and canonicalizes the ways a person is reached: phone number (any country, E.164) and e-mail address.

```go
import "github.com/zarvhq/zarv-go/pkg/contact"
```

## Overview

Every service validates through this package, so they all accept and refuse the same values. It
checks the shape of a value; it does not check that the number is in service or that the mailbox
exists. Phone validity comes from [libphonenumber](https://github.com/nyaruka/phonenumbers) metadata
(MIT): the country, the area code and the length must exist. `Phone` is the older Brazil-only
function, kept for [`pkg/pixkey`](../pixkey/README.md); new code uses `ParsePhone`.

## Usage

```go
phone, err := contact.ParsePhone("(11) 91234-5678", "BR")
// phone == "+5511912345678", err == nil
phone, err = contact.ParsePhone("+52 55 1234 5678", "BR") // the + wins: Mexico
// phone == "+525512345678"
_, err = contact.ParsePhone("11 91234-5678", "")
// errors.Is(err, contact.ErrNeedsRegion)

region, _ := contact.PhoneRegion(phone)
// region == "MX": store it beside the number
```

An e-mail address:

```go
email, err := contact.Email(" Jane.Doe@Example.com ")
// email == "jane.doe@example.com", err == nil
email, _ = contact.Email("ana@bücher.example")
// email == "ana@xn--bcher-kva.example"
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `ParsePhone(raw, region) (string, error)` | Validates a number of any country, masked or not; returns it in E.164 |
| `PhoneRegion(e164) (string, error)` | Returns the ISO 3166-1 region of a valid E.164 number |
| `Email(raw) (string, error)` | Validates the shape of an address; returns it trimmed, in lower case, with a Unicode domain in punycode |
| `Phone(raw) (string, error)` | Deprecated. Brazil-only, strict; kept for `pkg/pixkey` |
| `ErrInvalidPhone`, `ErrInvalidEmail` | What each function returns for an invalid value |
| `ErrNeedsRegion`, `ErrInvalidRegion` | `ParsePhone` got a national number with no region, or a region that is not a known alpha-2 code |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/contact).

## Behavior

- `ParsePhone`: `.`, `-`, `(`, `)` and spaces are removed. A leading `+` (or the `00` international
  prefix) means the number carries its country code and `region` is ignored. Without it the number is
  national and `region` is required (any case, trimmed): empty gives `ErrNeedsRegion`, anything but a
  known alpha-2 code gives `ErrInvalidRegion`. The number must be valid for its country, so an
  invented area code fails. Letters, vanity numbers and extensions (`x123`, `ext`) are refused.
- The region comes from the caller: the workspace country by default; the phone input's own `+`
  prefix wins. Store `PhoneRegion` of the result when the country matters.
- `Phone` (deprecated): a phone is an area code in service followed by 8 digits (landline) or by 9 digits starting with
  `9` (mobile). `.`, `-`, `(`, `)` and spaces are removed first.
- A leading `55` is read as the country code only when 12 or 13 digits are given. A leading `+`
  must be followed by `55`: a number of another country is refused, never read as a Brazilian one.
- A Unicode e-mail domain is converted to ASCII (IDNA lookup rules). A Unicode local part is kept,
  lowercased, when `net/mail` accepts it; delivering to it needs SMTPUTF8, which is the mail
  provider's concern.
- An e-mail is one address with one `@`, a dot in the domain and at most 254 characters. A display
  name (`Jane <jane@example.com>`) is refused.
- An invalid value returns `""` and the error. The errors never carry the value, because it is
  personal data.
- Pure functions with no state: safe for concurrent use.

## Test cases for other languages

`testdata/phone-cases.json` is the contract for implementations in other languages (the TypeScript
consumers, such as `@zarvhq/web-ui`, fetch it by release tag). It is an array of
`{"name", "input", "region", "e164", "error"}`: `e164` is the expected result, empty when `error`
is set; `error` is `""`, `needs_region`, `invalid_region` or `invalid_phone`. These are codes, not
sentences: each client words them from its own translations. `TestPhoneCases` checks every case
against `ParsePhone` and fails on a duplicate `name`.

To extend it, add an object with a unique `name`, run `go test ./pkg/contact` and read the failure
for what `ParsePhone` returns; fill `e164` and `error` from that, never by hand. A change to an
existing case is a change of behavior: note it in the CHANGELOG so consumers update their copy.

## Testing

```sh
go test -race ./pkg/contact
```

Tests are table driven. Phone fixtures are numbers libphonenumber accepts as valid; error tests
assert that no error text carries the input.
