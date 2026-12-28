# shortid

Makes the short ids Zarv gives to what a client names in a URL or a payload: a random UUID
written in 22 characters, such as `mhvXdrZT4jP5T8vBxuvm75`.

```go
import "github.com/zarvhq/zarv-go/pkg/shortid"
```

## Overview

An id that counts up tells whoever reads two of them how many records were made in between.
A service that shows an id to a client gives the record a short id instead and keeps its own
key to itself. Every service makes them here, so they all have the same form: 22 characters of
an alphabet of 57, without the characters read as one another (`0` and `O`, `1`, `I` and `l`).
An id is case sensitive and carries 122 random bits: it is not a secret, and access to the
record is still checked.

## Usage

```go
id := shortid.New()        // "mhvXdrZT4jP5T8vBxuvm75"
shortid.IsValid(id)        // true
shortid.IsValid("657")     // false: answer 400 before looking it up
```

A column that needs the id as its default makes the same id in PostgreSQL:

```sql
CREATE FUNCTION short_id() RETURNS TEXT
LANGUAGE plpgsql VOLATILE AS $$
DECLARE
    alphabet CONSTANT TEXT := '23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
    raw BYTEA := uuid_send(gen_random_uuid());
    n   NUMERIC := 0;
    out TEXT := '';
BEGIN
    FOR i IN 0..15 LOOP
        n := n * 256 + get_byte(raw, i);
    END LOOP;
    FOR i IN 1..22 LOOP
        out := substr(alphabet, (n % 57)::int + 1, 1) || out;
        n := div(n, 57);
    END LOOP;
    RETURN out;
END $$;
```

`shortid.Encode` and that function answer the same id for the same UUID; the package's tests
hold the vectors.

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `New() string` | Draws an id from a version 4 UUID |
| `Encode(u [16]byte) string` | Writes the 16 bytes of a UUID as an id |
| `IsValid(s string) bool` | Whether `s` has the form of an id; says nothing of whether a record has it |
| `Len` | The length of every id, 22 |

## Behavior

- An id is 22 characters, case sensitive, and never starts a meaning of its own: nothing in it
  says when or in what order the record was made.
- `New` reads the system's random source and panics if it has none: an id that is not random
  must never be handed out.
- `Encode` pads with the alphabet's first character (`2`), so every UUID gives 22 characters.
- `IsValid` is a check of form for input from outside, before a lookup. A valid id may name
  nothing: that is a 404, not a 400.
