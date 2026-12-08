package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LikeRepo struct{ db *pgxpool.Pool }

// Like はいいねを保存する。済みでもエラーにしない。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 押した人, postID (int64) 投稿
// 戻り値: (error) 保存の失敗
func (r *LikeRepo) Like(ctx context.Context, userID, postID int64) error {
	// 登録済みでも成功させる
	_, err := r.db.Exec(ctx, `INSERT INTO likes (user_id, post_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, postID)
	return err
}

// Unlike はいいねを削除する。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 押した人, postID (int64) 投稿
// 戻り値: (error) 削除の失敗
func (r *LikeRepo) Unlike(ctx context.Context, userID, postID int64) error {
	// いいねの削除
	_, err := r.db.Exec(ctx, `DELETE FROM likes WHERE user_id = $1 AND post_id = $2`, userID, postID)
	return err
}
