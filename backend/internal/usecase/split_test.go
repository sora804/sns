package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/usecase"
)

// TestListByUser は投稿者別の一覧と、存在しない投稿者を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestListByUser(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	u := e.user(t, "taro")
	if _, err := e.posts.Create(ctx, u.ID, "hello"); err != nil {
		t.Fatal(err)
	}

	page, err := e.posts.ListByUser(ctx, "taro", usecase.ListInput{})
	if err != nil || len(page.Items) != 1 || page.NextCursor != 0 {
		t.Fatalf("ListByUser = %+v, %v", page, err)
	}
	if _, err := e.posts.ListByUser(ctx, "nobody", usecase.ListInput{}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しない投稿者: %v", err)
	}
}

// TestMissingTargets は対象が無いときの解除系と取得系の失敗を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestMissingTargets(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	u := e.user(t, "taro")

	if err := e.follows.Unfollow(ctx, u.ID, "nobody"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Unfollow: %v", err)
	}
	if err := e.likes.Unlike(ctx, u.ID, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Unlike: %v", err)
	}
	if _, err := e.profiles.FindProfile(ctx, "nobody", u.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindProfile: %v", err)
	}
}
