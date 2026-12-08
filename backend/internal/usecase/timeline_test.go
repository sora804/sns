package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/repository/memory"
	"github.com/sora804/sns/backend/internal/usecase"
)

var errListFailed = errors.New("list failed")

// failingPostList は一覧取得だけが失敗する投稿保存先。
type failingPostList struct{ domain.PostRepository }

// ListHome は常に失敗する。
// 引数: context.Context 未使用, domain.PostQuery 未使用
// 戻り値: ([]domain.PostView) nil, (error) errListFailed
func (failingPostList) ListHome(context.Context, domain.PostQuery) ([]domain.PostView, error) {
	return nil, errListFailed
}

// ListByUser は常に失敗する。
// 引数: context.Context 未使用, domain.PostQuery 未使用
// 戻り値: ([]domain.PostView) nil, (error) errListFailed
func (failingPostList) ListByUser(context.Context, domain.PostQuery) ([]domain.PostView, error) {
	return nil, errListFailed
}

// TestListByUser は投稿者別の一覧と、存在しない投稿者を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestListByUser(t *testing.T) {
	// 投稿を1件用意
	e := newEnv()
	ctx := context.Background()
	u := e.user(t, "taro")
	if _, err := e.posts.Create(ctx, u.ID, "hello"); err != nil {
		t.Fatal(err)
	}

	// 一覧の取得と存在しない投稿者を確認
	page, err := e.timelines.ListByUser(ctx, "taro", usecase.ListInput{})
	if err != nil || len(page.Items) != 1 || page.NextCursor != 0 {
		t.Fatalf("ListByUser = %+v, %v", page, err)
	}
	if _, err := e.timelines.ListByUser(ctx, "nobody", usecase.ListInput{}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しない投稿者: %v", err)
	}
}

// TestTimelineRepositoryFailure は保存先の失敗がそのまま返ることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestTimelineRepositoryFailure(t *testing.T) {
	// 投稿者を登録し、一覧取得が失敗する手順を作る
	store := memory.New()
	ctx := context.Background()
	if err := store.Users.Create(ctx, &domain.User{Handle: "taro", Email: "taro@example.com"}); err != nil {
		t.Fatal(err)
	}
	timelines := usecase.NewTimelineUsecase(failingPostList{store.Posts}, store.Users)

	// 両方の一覧で失敗を確認
	if page, err := timelines.ListHome(ctx, usecase.ListInput{}); page != nil || !errors.Is(err, errListFailed) {
		t.Errorf("ListHome = %+v, %v", page, err)
	}
	if page, err := timelines.ListByUser(ctx, "taro", usecase.ListInput{}); page != nil || !errors.Is(err, errListFailed) {
		t.Errorf("ListByUser = %+v, %v", page, err)
	}
}
