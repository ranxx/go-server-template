package functional

import "github.com/ranxx/go-server-template/internal/router"

type option struct {
	router router.Router
}

// Option opt
type Option func(*option)

// WithRouter router
func WithRouter(r router.Router) Option {
	return func(o *option) {
		o.router = r
	}
}
