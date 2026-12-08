package memory

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/sora804/sns/backend/internal/domain"
)

type PostRepo struct{ store *Store }

// Create は投稿を保存し、ID と作成日時を設定する。
// 引数: _ (context.Context) 未使用, post (*domain.Post) 保存対象
// 戻り値: (error) 常に nil
func (r *PostRepo) Create(_ context.Context, post *domain.Post) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// ID の採番
	r.store.nextPost++
	post.ID = r.store.nextPost
	post.CreatedAt = time.Now()

	// 複製して保存
	saved := *post
	r.store.posts[post.ID] = &saved
	return nil
}

// buildPostView は投稿に投稿者といいね情報を付ける。呼び出し側で mu を保持していること。
// 引数: post (*domain.Post) 投稿, viewerID (int64) 閲覧者
// 戻り値: (domain.PostView) 表示データ
func (s *Store) buildPostView(post *domain.Post, viewerID int64) domain.PostView {
	// 投稿者の情報
	view := domain.PostView{Post: *post}
	if author := s.users[post.UserID]; author != nil {
		view.AuthorHandle, view.AuthorDisplayName = author.Handle, author.DisplayName
	}

	// いいねの情報
	view.LikeCount = s.countLikes(post.ID)
	view.LikedByMe = s.likes[likeKey{viewerID, post.ID}]
	return view
}

// countLikes は投稿のいいね数を数える。呼び出し側で mu を保持していること。
// 引数: postID (int64) 投稿
// 戻り値: (int) いいね数
func (s *Store) countLikes(postID int64) int {
	// 対象の投稿へのいいねを数える
	count := 0
	for key := range s.likes {
		if key.postID == postID {
			count++
		}
	}
	return count
}

// isVisible は投稿が存在し、削除されていないか調べる。呼び出し側で mu を保持していること。
// 引数: id (int64) 投稿ID
// 戻り値: (bool) 表示できれば true
func (s *Store) isVisible(id int64) bool {
	return s.posts[id] != nil && !s.deleted[id]
}

// Get は削除されていない投稿を取得する。
// 引数: _ (context.Context) 未使用, id (int64) 投稿ID, viewerID (int64) 閲覧者
// 戻り値: (*domain.PostView) 投稿, (error) 無ければ ErrNotFound
func (r *PostRepo) Get(_ context.Context, id, viewerID int64) (*domain.PostView, error) {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 存在の確認
	if !r.store.isVisible(id) {
		return nil, domain.ErrNotFound
	}

	// 表示データの組み立て
	view := r.store.buildPostView(r.store.posts[id], viewerID)
	return &view, nil
}

// Delete は投稿を論理削除する。
// 引数: _ (context.Context) 未使用, id (int64) 投稿ID
// 戻り値: (error) 対象が無ければ ErrNotFound
func (r *PostRepo) Delete(_ context.Context, id int64) error {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 存在の確認
	if !r.store.isVisible(id) {
		return domain.ErrNotFound
	}

	// 削除の印を付ける
	r.store.deleted[id] = true
	return nil
}

// listViews は条件に合う投稿を新しい順に返す。
// 引数: query (domain.PostQuery) 取得条件, include (func(*domain.Post) bool) 対象の判定
// 戻り値: ([]domain.PostView) 投稿一覧
func (r *PostRepo) listViews(query domain.PostQuery, include func(*domain.Post) bool) []domain.PostView {
	// 排他制御
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	// 対象の抽出
	var matched []*domain.Post
	for id, post := range r.store.posts {
		isOlder := query.Before == 0 || id < query.Before
		if r.store.isVisible(id) && isOlder && include(post) {
			matched = append(matched, post)
		}
	}

	// 新しい順にして件数を制限
	slices.SortFunc(matched, func(a, b *domain.Post) int { return cmp.Compare(b.ID, a.ID) })
	matched = matched[:min(len(matched), query.Limit)]

	// 表示データに変換
	views := make([]domain.PostView, 0, len(matched))
	for _, post := range matched {
		views = append(views, r.store.buildPostView(post, query.ViewerID))
	}
	return views
}

// ListHome は本人とフォロー中ユーザーの投稿を返す。
// 引数: _ (context.Context) 未使用, query (domain.PostQuery) 取得条件
// 戻り値: ([]domain.PostView) 投稿一覧, (error) 常に nil
func (r *PostRepo) ListHome(_ context.Context, query domain.PostQuery) ([]domain.PostView, error) {
	// 本人とフォロー中の投稿に絞る
	return r.listViews(query, func(post *domain.Post) bool {
		return post.UserID == query.ViewerID || r.store.follows[followKey{query.ViewerID, post.UserID}]
	}), nil
}

// ListByUser は指定した投稿者の投稿を返す。
// 引数: _ (context.Context) 未使用, query (domain.PostQuery) 取得条件
// 戻り値: ([]domain.PostView) 投稿一覧, (error) 常に nil
func (r *PostRepo) ListByUser(_ context.Context, query domain.PostQuery) ([]domain.PostView, error) {
	return r.listViews(query, func(post *domain.Post) bool { return post.UserID == query.AuthorID }), nil
}
