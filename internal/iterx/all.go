// Package iterx holds small generic helpers for slices and iterators.
package iterx

func All[T any](slice []T, pred func(a T) bool) bool {
	for _, item := range slice {
		if !pred(item) {
			return false
		}
	}
	return true
}
