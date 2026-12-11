package pagination

import "github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"

type Query struct {
	Page, Limit                     int
	Search, Role, SortBy, SortOrder string
}
type Meta struct{ Page, Limit, Total, TotalPages int64 }

func (q Query) Validate() error {
	if q.Page < 1 || q.Limit < 1 || q.Limit > 100 || q.Page > 2147483647/q.Limit {
		return apperror.Invalid("page", "Invalid pagination")
	}
	switch q.SortBy {
	case "name", "email", "created_at":
	default:
		return apperror.Invalid("sort_by", "Unsupported sort field")
	}
	switch q.SortOrder {
	case "asc", "desc":
	default:
		return apperror.Invalid("sort_order", "Unsupported sort direction")
	}
	if q.Role != "" && q.Role != "user" && q.Role != "admin" {
		return apperror.Invalid("role", "Unsupported role")
	}
	return nil
}
func NewMeta(q Query, total int64) Meta {
	pages := total / int64(q.Limit)
	if total%int64(q.Limit) > 0 {
		pages++
	}
	return Meta{int64(q.Page), int64(q.Limit), total, pages}
}
