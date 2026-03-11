package utils

import "slices"

// Reverse slices.Reverse
func Reverse[S ~[]E, E any](s S) S {
	slices.Reverse(s)
	return s
}
