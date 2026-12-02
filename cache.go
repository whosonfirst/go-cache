package cache

import (
	"context"
	"io"

	"github.com/aaronland/go-roster/v2"
)

type Cache interface {
	Close(context.Context) error
	Name() string
	Get(context.Context, string) (io.ReadSeekCloser, error)
	Set(context.Context, string, io.ReadSeekCloser) (io.ReadSeekCloser, error)
	Unset(context.Context, string) error
	Hits() int64
	Misses() int64
	Evictions() int64
	Size() int64
	SizeWithContext(context.Context) int64
}

// registry maps URI schemes to Cache initialization functions.
var registry = roster.NewRegistry[Cache]()

// CacheInitializationFunc is a function used to create a Cache from a URI.
type CacheInitializationFunc = roster.Factory[Cache]

// MustRegisterCache is like RegisterCache but panics if registration fails.
func MustRegisterCache(ctx context.Context, scheme string, fn CacheInitializationFunc) {

	err := RegisterCache(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterCache registers 'fn' as the function used to create Cache instances for 'scheme'.
func RegisterCache(ctx context.Context, scheme string, fn CacheInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewCache returns a new Cache for 'uri', using the initialization function registered for its scheme.
func NewCache(ctx context.Context, uri string) (Cache, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered cache schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
