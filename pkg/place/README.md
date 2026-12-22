# place

Validates the ways a location is given: Brazilian postal code (CEP) and coordinates.

```go
import "github.com/zarvhq/zarv-go/pkg/place"
```

## Overview

Every service validates through this package, so they all accept and refuse the same values. It
checks the format of a postal code and the range of a coordinate; it does not check that the
postal code exists, and it does not geocode.

## Usage

```go
code, err := place.PostalCode("01310-100")
// code == "01310100", err == nil
if errors.Is(err, place.ErrInvalidPostalCode) {
    // not a postal code
}
```

Coordinates:

```go
place.ValidCoordinates(-23.5614, -46.6559) // true
place.ValidCoordinates(91, 0)              // false
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `PostalCode(raw) (string, error)` | Validates a postal code, masked or not; returns its 8 digits |
| `ValidCoordinates(lat, lng) bool` | Whether the latitude and longitude are a point on Earth |
| `ErrInvalidPostalCode` | What `PostalCode` returns for an invalid value |

Full reference on [pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go/pkg/place).

## Behavior

- A postal code is exactly 8 digits after `-`, `.` and spaces are removed. An invalid one returns
  `""` and `ErrInvalidPostalCode`.
- A latitude is from -90 to 90 and a longitude from -180 to 180, both inclusive. `NaN` is refused.
- `0, 0` is a valid point: a caller that treats it as "not given" checks for it.
- Pure functions with no state: safe for concurrent use.
