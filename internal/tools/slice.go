package tools

func Filter[T any](src []T, predicate func(T) bool) []T {
	dst := make([]T, 0, len(src))

	for _, item := range src {
		if predicate(item) {
			dst = append(dst, item)
		}
	}

	return dst
}
