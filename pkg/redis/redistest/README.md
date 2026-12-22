# redistest

An in-memory Redis for tests, with a client built the way production builds it.

```go
import "github.com/zarvhq/zarv-go/pkg/redis/redistest"
```

## Overview

Wraps [miniredis](https://github.com/alicebob/miniredis) so a test gets a real `*redis.Client` (the one `redis.New` returns) with no server to run. Import it from tests only.

## Usage

```go
func TestSomething(t *testing.T) {
    rdb, mr := redistest.New(t) // closed when the test ends

    // use rdb like production code does, and mr to inspect or move time:
    mr.FastForward(2 * time.Minute) // expire keys
    _ = mr.Exists("orders:lock:42")
}
```

## Configuration

None.

## API

| Name | What it does |
|---|---|
| `New(t)` | Starts miniredis and returns the go-redis client and the `*miniredis.Miniredis`; both are closed with the test. |

## Behavior

miniredis implements most of Redis (strings, hashes, sorted sets, HyperLogLog, Lua scripts), not all of it, and has no latency or failover. Test the unhappy path with `mr.Close()` (a dead server) rather than expecting a real outage's timing.
