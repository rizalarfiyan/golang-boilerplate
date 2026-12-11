package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/rizalarfiyan/golang-boilerplate/internal/platform/database/postgres"
)

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool} }
func (r *Repository) Create(ctx context.Context, id, userID, hash string, expiry time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.Translate(err)
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, "INSERT INTO sessions (id,user_id,expires_at,created_at) VALUES ($1,$2,$3,now())", id, userID, expiry); err != nil {
		return db.Translate(err)
	}
	if _, err = tx.Exec(ctx, "INSERT INTO session_refresh_tokens (id,session_id,token_hash,created_at) VALUES ($1,$2,$3,now())", uuid.NewString(), id, hash); err != nil {
		return db.Translate(err)
	}
	return db.Translate(tx.Commit(ctx))
}
func (r *Repository) Rotate(ctx context.Context, id, userID, oldHash, newHash string) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, db.Translate(err)
	}
	defer tx.Rollback(context.Background())
	var revoked *time.Time
	var expires time.Time
	err = tx.QueryRow(ctx, "SELECT revoked_at,expires_at FROM sessions WHERE id=$1 AND user_id=$2 FOR UPDATE", id, userID).Scan(&revoked, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, db.Translate(err)
	}
	if revoked != nil || !time.Now().Before(expires) {
		return false, nil
	}
	var used *time.Time
	err = tx.QueryRow(ctx, "SELECT used_at FROM session_refresh_tokens WHERE session_id=$1 AND token_hash=$2", id, oldHash).Scan(&used)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, db.Translate(err)
	}
	if used != nil {
		if _, err = tx.Exec(ctx, "UPDATE sessions SET revoked_at=now() WHERE id=$1", id); err != nil {
			return false, db.Translate(err)
		}
		return false, db.Translate(tx.Commit(ctx))
	}
	if _, err = tx.Exec(ctx, "UPDATE session_refresh_tokens SET used_at=now() WHERE session_id=$1 AND token_hash=$2", id, oldHash); err != nil {
		return false, db.Translate(err)
	}
	if _, err = tx.Exec(ctx, "INSERT INTO session_refresh_tokens (id,session_id,token_hash,created_at) VALUES ($1,$2,$3,now())", uuid.NewString(), id, newHash); err != nil {
		return false, db.Translate(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return false, db.Translate(err)
	}
	return true, nil
}
func (r *Repository) Revoke(ctx context.Context, id, userID string) error {
	_, err := r.pool.Exec(ctx, "UPDATE sessions SET revoked_at=COALESCE(revoked_at,now()) WHERE id=$1 AND user_id=$2", id, userID)
	return db.Translate(err)
}
func (r *Repository) Prune(ctx context.Context, batch int) (int64, error) {
	if batch < 1 || batch > 1000 {
		batch = 1000
	}
	result, err := r.pool.Exec(ctx, "DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() ORDER BY expires_at LIMIT $1 FOR UPDATE SKIP LOCKED)", batch)
	return result.RowsAffected(), db.Translate(err)
}
