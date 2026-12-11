package datetime

import "time"

func Parse(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, value)
	return t.UTC(), err
}
func Format(value time.Time) string { return value.UTC().Format(time.RFC3339) }
