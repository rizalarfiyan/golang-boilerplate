package pagination_test

import (
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
)

func TestPagination(t *testing.T) {
	q := pagination.Query{Page: 1, Limit: 10, SortBy: "created_at", SortOrder: "desc"}
	if q.Validate() != nil {
		t.Fatal("valid rejected")
	}
	for _, total := range []int64{0, 1, 10, 11} {
		meta := pagination.NewMeta(q, total)
		expected := map[int64]int64{0: 0, 1: 1, 10: 1, 11: 2}[total]
		if meta.TotalPages != expected {
			t.Fatal(meta)
		}
	}
	q.SortBy = "name; DROP TABLE users"
	if q.Validate() == nil {
		t.Fatal("untrusted sort accepted")
	}
}
