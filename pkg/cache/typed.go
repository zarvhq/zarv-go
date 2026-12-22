package cache

import "context"

// Get is c.Get with the value typed: the zero T and false on a miss.
func Get[T any](ctx context.Context, c Cache, key string) (T, bool, error) {
	var v T
	ok, err := c.Get(ctx, key, &v)
	if err != nil || !ok {
		var zero T
		return zero, false, err
	}
	return v, true, nil
}
