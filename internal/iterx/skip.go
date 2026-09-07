package iterx

import "iter"

func Skip[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		i := 0

		for v := range seq {
			if i < n {
				i += 1
				continue
			}

			if !yield(v) {
				return
			}
		}
	}
}
