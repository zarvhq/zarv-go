# vehicleid

Recognizes and validates the documents that identify a vehicle in Brazil: license plate, VIN and
Renavam (the national registration number).

```go
import "github.com/zarvhq/zarv-go/pkg/vehicleid"
```

## Overview

Every service validates through this package, so they all accept and refuse the same documents.
It checks the format of each document and the Renavam's check digit; it does not check that the
vehicle exists, and it does not decode a VIN into make, model or year. For a person's or a
company's document, use [`pkg/nationalid`](../nationalid/README.md).

## Usage

```go
doc, kind, err := vehicleid.Parse("abc-1234")
// doc == "ABC1C34", kind == vehicleid.LicensePlate, err == nil
switch {
case errors.Is(err, vehicleid.ErrInvalidLicensePlate):
    // shaped like a plate, but not one
case errors.Is(err, vehicleid.ErrInvalid):
    // not a plate, a VIN or a Renavam
}
```

A VIN and a Renavam go through the same function:

```go
vehicleid.Parse("1HGCM82633A004352") // "1HGCM82633A004352", vehicleid.VIN
vehicleid.Parse("639884962")         // "00639884962", vehicleid.RegistrationNumber
```

When the parsed value is not needed, or to show a VIN's check digit:

```go
vehicleid.IsValid("not a document")              // false
vehicleid.CheckDigitValid("1HGCM82633A004352")   // true
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `Parse(raw) (string, Kind, error)` | Recognizes a plate, a VIN or a Renavam by its format, masked or not; returns the canonical form and which document it is |
| `IsValid(raw) bool` | Valid plate, VIN or Renavam |
| `CheckDigitValid(vin) bool` | Whether position 9 of a canonical VIN matches its check digit; information only |
| `Kind`, `LicensePlate`, `VIN`, `RegistrationNumber` | Which document it is |
| `ErrInvalid` | What `Parse` returns for a value that is none of the three |
| `ErrInvalidLicensePlate`, `ErrInvalidVIN`, `ErrInvalidRegistrationNumber` | What `Parse` returns for a value of the right shape that fails its rule |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/vehicleid).

## Behavior

- Canonical form: everything but letters and digits removed, upper case.
- A license plate is `ABC1234` (old) or `ABC1D23` (Mercosur) and is returned in the Mercosur
  spelling: the fifth character of an old plate becomes its letter (`0` is `A`, `9` is `J`), so
  both spellings of one plate compare equal. A letter from `K` to `Z` in that position is refused.
- A VIN is 17 characters and never has `I`, `O` or `Q`. Its check digit is **not** enforced: it is
  mandatory only in North America and China, and real vehicles built there for other markets fail
  it. `CheckDigitValid` reports it.
- A Renavam is 9 to 11 digits, returned padded with zeros to 11, and its check digit is enforced.
- The three formats do not overlap, so the format alone settles which document a value is.
- An invalid value returns `""`, `""` and an error. The errors never carry the document.
- Pure functions with no state: safe for concurrent use.
