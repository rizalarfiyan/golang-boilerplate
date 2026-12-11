package sliceutil_test

import (
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/sliceutil"
)

func TestMap(t *testing.T) {
	result := sliceutil.Map([]int{1, 2}, func(v int) int { return v * 2 })
	if len(result) != 2 || result[0] != 2 || result[1] != 4 {
		t.Fatal(result)
	}
	if sliceutil.Map([]int(nil), func(v int) int { return v }) == nil {
		t.Fatal("empty result is nil")
	}
}
