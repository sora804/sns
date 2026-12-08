package usecase_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/repository/memory"
	"github.com/sora804/sns/backend/internal/security"
	"github.com/sora804/sns/backend/internal/usecase"
)

type env struct {
	auth      *usecase.AuthUsecase
	posts     *usecase.PostUsecase
	timelines *usecase.TimelineUsecase
	profiles  *usecase.ProfileUsecase
	follows   *usecase.FollowUsecase
	likes     *usecase.LikeUsecase
}

// newEnv はメモリ実装でユースケース一式を作る。
// 引数: なし
// 戻り値: (*env) テスト環境
func newEnv() *env {
	// 軽い設定のハッシュ化とメモリ実装を用意
	s := memory.New()
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8})

	// ユースケースの組み立て
	return &env{
		auth:      usecase.NewAuthUsecase(s.Users, s.Sessions, hasher),
		posts:     usecase.NewPostUsecase(s.Posts),
		timelines: usecase.NewTimelineUsecase(s.Posts, s.Users),
		profiles:  usecase.NewProfileUsecase(s.Users),
		follows:   usecase.NewFollowUsecase(s.Users, s.Follows),
		likes:     usecase.NewLikeUsecase(s.Posts, s.Likes),
	}
}

// registerInput は正しい登録内容を作る。
// 引数: handle (string) ハンドル, email (string) メール
// 戻り値: (usecase.RegisterInput) 登録内容
func registerInput(handle, email string) usecase.RegisterInput {
	return usecase.RegisterInput{Handle: handle, DisplayName: handle, Email: email, Password: "password123"}
}

// user はテスト用ユーザーを登録する。
// 引数: t (*testing.T) テストの実行状態, handle (string) ハンドル
// 戻り値: (*domain.User) 登録したユーザー
func (e *env) user(t *testing.T, handle string) *domain.User {
	// 登録し、失敗したら打ち切り
	t.Helper()
	u, err := e.auth.Register(context.Background(), registerInput(handle, handle+"@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// TestRegisterDuplicate は重複登録の拒否を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestRegisterDuplicate(t *testing.T) {
	// 登録済みユーザーを用意
	e := newEnv()
	e.user(t, "taro")

	// ハンドルの重複
	_, err := e.auth.Register(context.Background(), registerInput("TARO", "other@example.com"))
	if !errors.Is(err, domain.ErrConflict) {
		t.Errorf("ハンドル重複(大文字小文字違い)が ErrConflict にならない: %v", err)
	}

	// メールの重複
	_, err = e.auth.Register(context.Background(), registerInput("jiro", "taro@example.com"))
	if !errors.Is(err, domain.ErrConflict) {
		t.Errorf("メール重複が ErrConflict にならない: %v", err)
	}
}

// TestRegisterWeakPassword は短いパスワードの拒否を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestRegisterWeakPassword(t *testing.T) {
	// 短いパスワードの登録は入力エラー
	input := registerInput("taro", "t@example.com")
	input.Password = "short"
	_, err := newEnv().auth.Register(context.Background(), input)
	if !errors.Is(err, domain.ErrValidation) {
		t.Errorf("err = %v", err)
	}
}

// TestLoginAndAuthenticate はログインからログアウトまでを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLoginAndAuthenticate(t *testing.T) {
	// ユーザーを用意
	e := newEnv()
	ctx := context.Background()
	u := e.user(t, "taro")

	// ログインして認証
	token, _, err := e.auth.Login(ctx, "TARO@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.auth.Authenticate(ctx, token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("Authenticate = %v, %v", got, err)
	}

	// 誤った認証情報は拒否
	if _, _, err := e.auth.Login(ctx, "taro@example.com", "wrong-password"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("誤ったパスワード: %v", err)
	}
	if _, _, err := e.auth.Login(ctx, "nobody@example.com", "password123"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("存在しないメール: %v", err)
	}

	// ログアウト後は認証できない
	if err := e.auth.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Authenticate(ctx, token); !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("ログアウト後も認証できた: %v", err)
	}
}

// TestDeletePostOnlyByOwner は本人だけが削除できることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestDeletePostOnlyByOwner(t *testing.T) {
	// alice の投稿を用意
	e := newEnv()
	ctx := context.Background()
	a, b := e.user(t, "alice"), e.user(t, "bob")
	p, err := e.posts.Create(ctx, a.ID, "hello")
	if err != nil {
		t.Fatal(err)
	}

	// 他人は削除できない
	if err := e.posts.Delete(ctx, b.ID, p.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("他人の投稿を削除できた: %v", err)
	}

	// 本人は削除でき、以後は取得できない
	if err := e.posts.Delete(ctx, a.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.posts.Get(ctx, p.ID, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("削除済みの投稿が取得できた: %v", err)
	}
}

// TestHomeTimelineShowsOnlyFollowed はホームの対象範囲を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestHomeTimelineShowsOnlyFollowed(t *testing.T) {
	// 3人のユーザーを用意
	e := newEnv()
	ctx := context.Background()
	me, followed, stranger := e.user(t, "myself"), e.user(t, "followed"), e.user(t, "stranger")

	// 各自が投稿し、1人だけフォロー
	mustPost := func(u *domain.User, body string) {
		t.Helper()
		if _, err := e.posts.Create(ctx, u.ID, body); err != nil {
			t.Fatal(err)
		}
	}
	mustPost(me, "mine")
	mustPost(followed, "followed-1")
	mustPost(stranger, "stranger-1")
	if err := e.follows.Follow(ctx, me.ID, "followed"); err != nil {
		t.Fatal(err)
	}

	// 本人とフォロー中の投稿だけが出ることを確認
	page, err := e.timelines.ListHome(ctx, usecase.ListInput{ViewerID: me.ID})
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	for _, p := range page.Items {
		bodies = append(bodies, p.Body)
	}
	want := []string{"followed-1", "mine"} // 新しい順
	if fmt.Sprint(bodies) != fmt.Sprint(want) {
		t.Errorf("timeline = %v, want %v", bodies, want)
	}

	// フォロー解除すると表示されなくなる
	_ = e.follows.Unfollow(ctx, me.ID, "followed")
	page, _ = e.timelines.ListHome(ctx, usecase.ListInput{ViewerID: me.ID})
	if len(page.Items) != 1 || page.Items[0].Body != "mine" {
		t.Errorf("フォロー解除後の timeline = %v", page.Items)
	}
}

// TestTimelinePagination はページ分割を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestTimelinePagination(t *testing.T) {
	// 投稿を5件用意
	e := newEnv()
	ctx := context.Background()
	u := e.user(t, "taro")
	for i := 1; i <= 5; i++ {
		if _, err := e.posts.Create(ctx, u.ID, fmt.Sprintf("post-%d", i)); err != nil {
			t.Fatal(err)
		}
	}

	// 1ページ目
	p1, _ := e.timelines.ListHome(ctx, usecase.ListInput{ViewerID: u.ID, Limit: 2})
	if len(p1.Items) != 2 || p1.NextCursor == 0 || p1.Items[0].Body != "post-5" {
		t.Fatalf("1ページ目 = %+v", p1)
	}

	// 2ページ目
	p2, _ := e.timelines.ListHome(ctx, usecase.ListInput{ViewerID: u.ID, Cursor: p1.NextCursor, Limit: 2})
	if len(p2.Items) != 2 || p2.Items[0].Body != "post-3" {
		t.Fatalf("2ページ目 = %+v", p2)
	}

	// 最終ページは続きなし
	p3, _ := e.timelines.ListHome(ctx, usecase.ListInput{ViewerID: u.ID, Cursor: p2.NextCursor, Limit: 2})
	if len(p3.Items) != 1 || p3.NextCursor != 0 || p3.Items[0].Body != "post-1" {
		t.Fatalf("3ページ目 = %+v", p3)
	}
}

// TestFollowSelfRejected はフォローできない相手を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestFollowSelfRejected(t *testing.T) {
	// ユーザーを用意
	e := newEnv()
	u := e.user(t, "taro")

	// 自分と存在しない相手はフォローできない
	if err := e.follows.Follow(context.Background(), u.ID, "taro"); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("自分をフォローできた: %v", err)
	}
	if err := e.follows.Follow(context.Background(), u.ID, "nobody"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しないユーザーをフォローできた: %v", err)
	}
}

// TestLikeIsIdempotentAndCounted はいいねの冪等性と件数を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLikeIsIdempotentAndCounted(t *testing.T) {
	// 投稿を用意
	e := newEnv()
	ctx := context.Background()
	a, b := e.user(t, "alice"), e.user(t, "bob")
	p, _ := e.posts.Create(ctx, a.ID, "hello")

	// いいねの件数と閲覧者ごとの状態を確認
	for i := 0; i < 2; i++ { // 2回押しても1件
		if err := e.likes.Like(ctx, b.ID, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := e.posts.Get(ctx, p.ID, b.ID)
	if got.LikeCount != 1 || !got.LikedByMe {
		t.Errorf("like = %d, likedByMe = %v", got.LikeCount, got.LikedByMe)
	}
	other, _ := e.posts.Get(ctx, p.ID, a.ID)
	if other.LikedByMe {
		t.Error("他人のいいねが自分のものとして見えている")
	}

	// 取り消しと存在しない投稿を確認
	_ = e.likes.Unlike(ctx, b.ID, p.ID)
	got, _ = e.posts.Get(ctx, p.ID, b.ID)
	if got.LikeCount != 0 {
		t.Errorf("取り消し後 like = %d", got.LikeCount)
	}
	if err := e.likes.Like(ctx, b.ID, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("存在しない投稿へのいいね: %v", err)
	}
}

// TestProfileCounts はプロフィールの集計を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestProfileCounts(t *testing.T) {
	// 投稿とフォローを用意
	e := newEnv()
	ctx := context.Background()
	a, b := e.user(t, "alice"), e.user(t, "bob")
	_, _ = e.posts.Create(ctx, a.ID, "x")
	_ = e.follows.Follow(ctx, b.ID, "alice")

	// 件数と関係を確認
	p, err := e.profiles.FindProfile(ctx, "alice", b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p.FollowerCount != 1 || p.PostCount != 1 || !p.IsFollowing {
		t.Errorf("profile = %+v", p)
	}
}
