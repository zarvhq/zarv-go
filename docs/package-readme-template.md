# Package README template

Every package under `pkg/` that has Go code has a `README.md` with these sections, in this order. The
CI check (`scripts/check-docs.sh`) fails when one of the required headings is missing. Write in
American English (`color`, `behavior`, `canceled`).

````markdown
# <package name>

<One sentence: what the package does and for whom.>

```go
import "github.com/zarvhq/zarv-go/pkg/<path>"
```

## Overview

What problem it solves, in a short paragraph, and when not to use it. Link the neighboring packages
it works with.

## Usage

The smallest complete example that compiles. Then one example per common task, each with a
one-line lead-in.

## Configuration

Every environment variable and `Config` field in a table: name, meaning, default.
Write `None.` when the package needs no configuration.

| Name | Meaning | Default |
|---|---|---|

## API

The exported types and functions that matter, in a table: name, what it does. Link to
[pkg.go.dev](https://pkg.go.dev/github.com/zarvhq/zarv-go) for the full reference.

## Behavior

What a caller can rely on: errors it returns and when, what it retries, what is safe for
concurrent use, limits, and what it never does (for example, never logs a secret).

## Testing

How to test code that uses the package (fakes, helpers such as `redistest`). Optional.
````

Rules for all documentation in this repository:

- American English only: docs, code comments, examples and error messages.
- No customer names, internal host names, IP addresses, tokens or other private details: this
  repository is public. Examples use neutral names (`orders`, `acme`, `example.com`).
- Examples must compile. Prefer a real signature over a sketch.
- A behavior that surprises a reader (an error swallowed on purpose, a limit, a default that is not
  the library's own) is written down in **Behavior**, not left to the code.
