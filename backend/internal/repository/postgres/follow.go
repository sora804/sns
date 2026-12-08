package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FollowRepo struct{ db *pgxpool.Pool }

// Follow はフォロー関係を保存する。済みでもエラーにしない。
// 引数: ctx (context.Context) 中断と期限, followerID (int64) する側, followeeID (int64) される側
// 戻り値: (error) 保存の失敗
func (r *FollowRepo) Follow(ctx context.Context, followerID, followeeID int64) error {
	// 登録済みでも成功させる
	_, err := r.db.Exec(ctx, `INSERT INTO follows (follower_id, followee_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, followerID, followeeID)
	return err
}

// Unfollow はフォロー関係を削除する。
// 引数: ctx (context.Context) 中断と期限, followerID (int64) する側, followeeID (int64) される側
// 戻り値: (error) 削除の失敗
func (r *FollowRepo) Unfollow(ctx context.Context, followerID, followeeID int64) error {
	// 関係の削除
	_, err := r.db.Exec(ctx, `DELETE FROM follows WHERE follower_id = $1 AND followee_id = $2`, followerID, followeeID)
	return err
}
