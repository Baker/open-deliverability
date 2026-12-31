package actions

import "context"

type listingSyncFailKey struct{}

// WithListingSyncFail marks ctx so the next SyncListingEvents call fails. Tests only.
func WithListingSyncFail(ctx context.Context) context.Context {
	return context.WithValue(ctx, listingSyncFailKey{}, true)
}

func listingSyncShouldFail(ctx context.Context) bool {
	v, _ := ctx.Value(listingSyncFailKey{}).(bool)
	return v
}
