package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
)

type SessionRepo struct{ db *pgxpool.Pool }

// Create はセッションを保存する。
// 引数: ctx (context.Context) 中断と期限, session (domain.Session) 保存内容
// 戻り値: (error) 保存の失敗
func (r *SessionRepo) Create(ctx context.Context, session domain.Session) error {
	// セッションの挿入
	_, err := r.db.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		session.TokenHash, session.UserID, session.ExpiresAt)
	return convertError(err)
}

// FindUserID は期限内のセッションのユーザー ID を返す。
// 引数: ctx (context.Context) 中断と期限, tokenHash (string) トークンのハッシュ, now (time.Time) 現在時刻
// 戻り値: (int64) ユーザーID, (error) 無ければ ErrNotFound
func (r *SessionRepo) FindUserID(ctx context.Context, tokenHash string, now time.Time) (int64, error) {
	// 期限内のセッションだけを検索
	var userID int64
	err := r.db.QueryRow(ctx, `SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > $2`, tokenHash, now).Scan(&userID)
	return userID, convertError(err)
}

// Delete はセッションを削除する。
// 引数: ctx (context.Context) 中断と期限, tokenHash (string) トークンのハッシュ
// 戻り値: (error) 削除の失敗
func (r *SessionRepo) Delete(ctx context.Context, tokenHash string) error {
	// セッションの削除
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}
