package sliceutil

// Map preserves order and returns an empty slice for empty input.
func Map[T, U any](values []T, transform func(T) U) []U {
	result := make([]U, 0, len(values))
	for _, value := range values {
		result = append(result, transform(value))
	}
	return result
}
