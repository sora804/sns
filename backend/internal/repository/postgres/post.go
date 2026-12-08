package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sora804/sns/backend/internal/domain"
)

type PostRepo struct{ db *pgxpool.Pool }

// buildPostViewSelect は投稿に投稿者・いいね情報を付ける SELECT を返す。$1 は閲覧者ID。
// 引数: なし
// 戻り値: (string) 条件を追記できる SQL
func buildPostViewSelect() string {
	// $1 は閲覧者の ID。削除済みは除く
	return `
	SELECT p.id, p.user_id, p.body, p.created_at, u.handle, u.display_name,
	  (SELECT count(*) FROM likes l WHERE l.post_id = p.id),
	  EXISTS (SELECT 1 FROM likes l WHERE l.post_id = p.id AND l.user_id = $1)
	FROM posts p JOIN users u ON u.id = p.user_id
	WHERE p.deleted_at IS NULL `
}

// scanPostView は1行を投稿の表示データに読み取る。
// 引数: row (pgx.Row) 結果の1行, view (*domain.PostView) 書き込み先
// 戻り値: (error) 読み取りの失敗
func scanPostView(row pgx.Row, view *domain.PostView) error {
	// SELECT の列順に読み込む
	return row.Scan(&view.ID, &view.UserID, &view.Body, &view.CreatedAt,
		&view.AuthorHandle, &view.AuthorDisplayName, &view.LikeCount, &view.LikedByMe)
}

// Create は投稿を保存し、ID と作成日時を設定する。
// 引数: ctx (context.Context) 中断と期限, post (*domain.Post) 保存対象
// 戻り値: (error) 保存の失敗
func (r *PostRepo) Create(ctx context.Context, post *domain.Post) error {
	// 挿入して採番値を受け取る
	err := r.db.QueryRow(ctx, `INSERT INTO posts (user_id, body) VALUES ($1, $2) RETURNING id, created_at`, post.UserID, post.Body).
		Scan(&post.ID, &post.CreatedAt)
	return convertError(err)
}

// Get は削除されていない投稿を取得する。
// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID, viewerID (int64) 閲覧者
// 戻り値: (*domain.PostView) 投稿, (error) 無ければ ErrNotFound
func (r *PostRepo) Get(ctx context.Context, id, viewerID int64) (*domain.PostView, error) {
	// 問い合わせ
	row := r.db.QueryRow(ctx, buildPostViewSelect()+`AND p.id = $2`, viewerID, id)

	// 読み取り
	var view domain.PostView
	if err := scanPostView(row, &view); err != nil {
		return nil, convertError(err)
	}
	return &view, nil
}

// Delete は投稿を論理削除する。
// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID
// 戻り値: (error) 対象が無ければ ErrNotFound
func (r *PostRepo) Delete(ctx context.Context, id int64) error {
	// 削除日時の記録
	tag, err := r.db.Exec(ctx, `UPDATE posts SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}

	// 対象の有無の確認
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// listViews は SQL の結果を投稿一覧にする。
// 引数: ctx (context.Context) 中断と期限, sql (string) 問い合わせ, args (...any) 埋め込む値
// 戻り値: ([]domain.PostView) 投稿一覧（0件でも nil でない）, (error) 取得の失敗
func (r *PostRepo) listViews(ctx context.Context, sql string, args ...any) ([]domain.PostView, error) {
	// 問い合わせ
	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 1行ずつ読み取り
	views := []domain.PostView{}
	for rows.Next() {
		var view domain.PostView
		if err := scanPostView(rows, &view); err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, rows.Err()
}

// ListHome は本人とフォロー中ユーザーの投稿を新しい順に返す。
// 引数: ctx (context.Context) 中断と期限, query (domain.PostQuery) 取得条件
// 戻り値: ([]domain.PostView) 投稿一覧, (error) 取得の失敗
func (r *PostRepo) ListHome(ctx context.Context, query domain.PostQuery) ([]domain.PostView, error) {
	// 本人とフォロー中の投稿を新しい順に取得
	return r.listViews(ctx, buildPostViewSelect()+`
		AND ($2::bigint = 0 OR p.id < $2::bigint)
		AND (p.user_id = $1 OR p.user_id IN (SELECT followee_id FROM follows WHERE follower_id = $1))
		ORDER BY p.id DESC LIMIT $3`, query.ViewerID, query.Before, query.Limit)
}

// ListByUser は指定した投稿者の投稿を新しい順に返す。
// 引数: ctx (context.Context) 中断と期限, query (domain.PostQuery) 取得条件
// 戻り値: ([]domain.PostView) 投稿一覧, (error) 取得の失敗
func (r *PostRepo) ListByUser(ctx context.Context, query domain.PostQuery) ([]domain.PostView, error) {
	// 指定した投稿者の投稿を新しい順に取得
	return r.listViews(ctx, buildPostViewSelect()+`
		AND ($2::bigint = 0 OR p.id < $2::bigint) AND p.user_id = $4
		ORDER BY p.id DESC LIMIT $3`, query.ViewerID, query.Before, query.Limit, query.AuthorID)
}
