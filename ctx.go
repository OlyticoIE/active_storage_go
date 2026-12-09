package active_storage

import "context"

var ctxkey = &struct{ n string }{"active_storage_go"}

// With returns a copy of the context with ActiveStorage instance.
func With(ctx context.Context, c ActiveStorage) context.Context {
	return context.WithValue(ctx, ctxkey, c)
}

// Get the ActiveStorage from the context.
func Get(ctx context.Context) (ActiveStorage, bool) {
	c, ok := ctx.Value(ctxkey).(ActiveStorage)
	return c, ok
}

// MustGet gets the ActiveStorage from the context, panicking if it doesn't
// exist.
func MustGet(ctx context.Context) ActiveStorage {
	c, ok := Get(ctx)
	if !ok {
		panic("active_storage_go.MustGet: not set")
	}
	return c
}
