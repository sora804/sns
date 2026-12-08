package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sora804/sns/backend/internal/domain"
)

// TestUserRepo は保存、重複、検索の失敗を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestUserRepo(t *testing.T) {
	// 登録して ID が付くことを確認
	ctx := context.Background()
	store := New()
	user := &domain.User{Handle: "alice", Email: "alice@example.com"}
	if err := store.Users.Create(ctx, user); err != nil || user.ID == 0 {
		t.Fatalf("Create = %v, id = %d", err, user.ID)
	}

	// 大文字小文字違いのハンドルは重複
	if err := store.Users.Create(ctx, &domain.User{Handle: "ALICE", Email: "b@example.com"}); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("重複: %v", err)
	}

	// メール検索は大文字小文字を区別しない
	if _, err := store.Users.FindByEmail(ctx, "ALICE@example.com"); err != nil {
		t.Errorf("メール検索: %v", err)
	}

	// 存在しないユーザーは見つからない
	if _, err := store.Users.FindProfile(ctx, "nobody", 0); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しないプロフィール: %v", err)
	}
}

// TestSessionRepo は有効、期限切れ、削除後を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestSessionRepo(t *testing.T) {
	// セッションを保存
	ctx := context.Background()
	store := New()
	now := time.Now()
	_ = store.Sessions.Create(ctx, domain.Session{TokenHash: "tok", UserID: 7, ExpiresAt: now.Add(time.Hour)})

	// 期限内は取得できる
	if id, err := store.Sessions.FindUserID(ctx, "tok", now); err != nil || id != 7 {
		t.Fatalf("id = %d, err = %v", id, err)
	}

	// 期限ちょうどは無効
	if _, err := store.Sessions.FindUserID(ctx, "tok", now.Add(time.Hour)); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("期限ちょうど: %v", err)
	}

	// 削除後は取得できない
	_ = store.Sessions.Delete(ctx, "tok")
	if _, err := store.Sessions.FindUserID(ctx, "tok", now); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("削除後: %v", err)
	}
}

// TestPostRepo は一覧の順序と件数、削除の失敗を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestPostRepo(t *testing.T) {
	// 投稿を3件用意
	ctx := context.Background()
	store := New()
	for _, body := range []string{"first", "second", "third"} {
		_ = store.Posts.Create(ctx, &domain.Post{UserID: 1, Body: body})
	}

	// 新しい順に件数制限して取得
	views, err := store.Posts.ListByUser(ctx, domain.PostQuery{AuthorID: 1, Limit: 2})
	if err != nil || len(views) != 2 || views[0].Body != "third" {
		t.Fatalf("ListByUser = %+v, %v", views, err)
	}

	// 削除と二重削除
	if err := store.Posts.Delete(ctx, views[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Posts.Delete(ctx, views[0].ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("二重削除: %v", err)
	}

	// 存在しない投稿は見つからない
	if _, err := store.Posts.Get(ctx, 999, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しない投稿: %v", err)
	}
}
