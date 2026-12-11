package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/henvic/pgq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizalarfiyan/golang-boilerplate/internal/modules/user/domain"
	db "github.com/rizalarfiyan/golang-boilerplate/internal/platform/database/postgres"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/pagination"
)

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool} }

const columns = "id, name, email, role, created_at, updated_at"

func scan(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	return u, db.Translate(err)
}
func (r *Repository) Create(ctx context.Context, u domain.User, hash string) error {
	_, err := r.pool.Exec(ctx, "INSERT INTO users (id,name,email,role,created_at,updated_at,password_hash) VALUES ($1,$2,$3,$4,$5,$6,$7)", u.ID, u.Name, u.Email, u.Role, u.CreatedAt, u.UpdatedAt, hash)
	return db.Translate(err)
}
func (r *Repository) Get(ctx context.Context, id string) (domain.User, error) {
	return scan(r.pool.QueryRow(ctx, "SELECT "+columns+" FROM users WHERE id=$1", id))
}
func (r *Repository) Credentials(ctx context.Context, email string) (domain.User, string, error) {
	var u domain.User
	var hash string
	err := r.pool.QueryRow(ctx, "SELECT "+columns+",password_hash FROM users WHERE email=$1", email).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt, &hash)
	return u, hash, db.Translate(err)
}
func (r *Repository) Update(ctx context.Context, id, name string) (domain.User, error) {
	return scan(r.pool.QueryRow(ctx, "UPDATE users SET name=$2,updated_at=$3 WHERE id=$1 RETURNING "+columns, id, name, time.Now().UTC()))
}
func (r *Repository) List(ctx context.Context, q pagination.Query) ([]domain.User, int64, error) {
	if err := q.Validate(); err != nil {
		return nil, 0, err
	}
	builder := pgq.Select(columns).From("users")
	if q.Search != "" {
		escaped := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(q.Search)
		builder = builder.Where("(name ILIKE ? OR email ILIKE ?)", "%"+escaped+"%", "%"+escaped+"%")
	}
	if q.Role != "" {
		builder = builder.Where(pgq.Eq{"role": q.Role})
	}
	countSQL, args, err := builder.RemoveColumns().Columns("COUNT(*)").SQL()
	if err != nil {
		return nil, 0, err
	}
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, db.Translate(err)
	}
	defer tx.Rollback(context.Background())
	var total int64
	if err = tx.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, db.Translate(err)
	}
	query, args, err := builder.OrderBy(q.SortBy+" "+q.SortOrder, "id "+q.SortOrder).Limit(uint64(q.Limit)).Offset(uint64((q.Page - 1) * q.Limit)).SQL()
	if err != nil {
		return nil, 0, err
	}
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, db.Translate(err)
	}
	users := make([]domain.User, 0)
	for rows.Next() {
		u, err := scan(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		users = append(users, u)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, 0, db.Translate(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, 0, db.Translate(err)
	}
	return users, total, nil
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.Translate(err)
	}
	defer tx.Rollback(context.Background())
	// Serialize deletion and provisioning to preserve the last-admin invariant.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(564789)"); err != nil {
		return db.Translate(err)
	}
	var role string
	if err = tx.QueryRow(ctx, "SELECT role FROM users WHERE id=$1 FOR UPDATE", id).Scan(&role); err != nil {
		return db.Translate(err)
	}
	if role == "admin" {
		var total int
		if err = tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='admin'").Scan(&total); err != nil {
			return db.Translate(err)
		}
		if total <= 1 {
			return apperror.New(apperror.Conflict, "LAST_ADMIN", "Cannot delete the last admin")
		}
	}
	if _, err = tx.Exec(ctx, "DELETE FROM users WHERE id=$1", id); err != nil {
		return db.Translate(err)
	}
	return db.Translate(tx.Commit(ctx))
}
