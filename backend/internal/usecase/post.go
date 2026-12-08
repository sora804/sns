package usecase

import (
	"context"

	"github.com/sora804/sns/backend/internal/domain"
)

// Page は一覧の1ページ分。NextCursor が 0 なら続きはない。
type Page struct {
	Items      []domain.PostView
	NextCursor int64
}

// ListInput は一覧取得の入力値。
type ListInput struct {
	ViewerID int64 // 未ログインなら 0
	Cursor   int64 // 0 なら先頭から
	Limit    int   // 0 以下なら既定の件数
}

type PostUsecase struct {
	posts domain.PostRepository
	users domain.UserRepository
}

// NewPostUsecase は投稿の手順を作る。
// 引数: posts (domain.PostRepository) 投稿保存先, users (domain.UserRepository) ユーザー保存先
// 戻り値: (*PostUsecase) 作った手順
func NewPostUsecase(posts domain.PostRepository, users domain.UserRepository) *PostUsecase {
	return &PostUsecase{posts: posts, users: users}
}

// Create は投稿を保存し、表示用の形で返す。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 投稿者, body (string) 本文
// 戻り値: (*domain.PostView) 投稿, (error) 入力不正か保存の失敗
func (u *PostUsecase) Create(ctx context.Context, userID int64, body string) (*domain.PostView, error) {
	// 投稿の作成
	post, err := domain.NewPost(userID, body)
	if err != nil {
		return nil, err
	}

	// 保存
	if err := u.posts.Create(ctx, post); err != nil {
		return nil, err
	}

	// 表示用の取得
	return u.posts.Get(ctx, post.ID, userID)
}

// Get は投稿を取得する。
// 引数: ctx (context.Context) 中断と期限, id (int64) 投稿ID, viewerID (int64) 閲覧者（未ログインなら 0）
// 戻り値: (*domain.PostView) 投稿, (error) 無ければ ErrNotFound
func (u *PostUsecase) Get(ctx context.Context, id, viewerID int64) (*domain.PostView, error) {
	return u.posts.Get(ctx, id, viewerID)
}

// Delete は投稿を削除する。投稿者本人だけが行える。
// 引数: ctx (context.Context) 中断と期限, userID (int64) 操作する人, id (int64) 投稿ID
// 戻り値: (error) 他人なら ErrForbidden、無ければ ErrNotFound
func (u *PostUsecase) Delete(ctx context.Context, userID, id int64) error {
	// 対象の取得
	post, err := u.posts.Get(ctx, id, userID)
	if err != nil {
		return err
	}

	// 権限の確認
	if post.UserID != userID {
		return domain.ErrForbidden
	}

	// 削除
	return u.posts.Delete(ctx, id)
}

// ListHome はホームのタイムラインを1ページ分返す。
// 引数: ctx (context.Context) 中断と期限, input (ListInput) 閲覧者と位置
// 戻り値: (*Page) 1ページ分, (error) 取得の失敗
func (u *PostUsecase) ListHome(ctx context.Context, input ListInput) (*Page, error) {
	// 次ページ判定のため1件多く取得
	query := buildPostQuery(input)
	items, err := u.posts.ListHome(ctx, query)
	if err != nil {
		return nil, err
	}

	// ページに分割
	return paginatePosts(items, query.Limit-1), nil
}

// ListByUser は指定ユーザーの投稿を1ページ分返す。
// 引数: ctx (context.Context) 中断と期限, handle (string) 投稿者のハンドル, input (ListInput) 閲覧者と位置
// 戻り値: (*Page) 1ページ分, (error) 投稿者が無ければ ErrNotFound
func (u *PostUsecase) ListByUser(ctx context.Context, handle string, input ListInput) (*Page, error) {
	// 投稿者の特定
	author, err := u.users.FindByHandle(ctx, handle)
	if err != nil {
		return nil, err
	}

	// 次ページ判定のため1件多く取得
	query := buildPostQuery(input)
	query.AuthorID = author.ID
	items, err := u.posts.ListByUser(ctx, query)
	if err != nil {
		return nil, err
	}

	// ページに分割
	return paginatePosts(items, query.Limit-1), nil
}

// buildPostQuery は入力から取得条件を作る。Limit は次ページ判定用に1件多い。
// 引数: input (ListInput) 閲覧者と位置
// 戻り値: (domain.PostQuery) 取得条件
func buildPostQuery(input ListInput) domain.PostQuery {
	return domain.PostQuery{ViewerID: input.ViewerID, Before: input.Cursor, Limit: clampLimit(input.Limit) + 1}
}

// clampLimit は1ページの件数を許可範囲に収める。
// 引数: requested (int) 要求された件数
// 戻り値: (int) 実際に使う件数
func clampLimit(requested int) int {
	const (
		defaultLimit = 20
		maxLimit     = 50
	)

	// 未指定は既定値
	if requested <= 0 {
		return defaultLimit
	}

	// 上限で打ち切り
	return min(requested, maxLimit)
}

// paginatePosts は limit+1 件取得した結果から、次ページの有無を判定する。
// 引数: items ([]domain.PostView) 取得結果, limit (int) 1ページの件数
// 戻り値: (*Page) 1ページ分
func paginatePosts(items []domain.PostView, limit int) *Page {
	// 続きが無い場合
	if len(items) <= limit {
		return &Page{Items: items}
	}

	// 続きがある場合は切り詰めてカーソルを設定
	return &Page{Items: items[:limit], NextCursor: items[limit-1].ID}
}
