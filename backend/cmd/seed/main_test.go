package main

import (
	"context"
	"testing"

	"github.com/sora804/sns/backend/internal/repository/memory"
	"github.com/sora804/sns/backend/internal/security"
	"github.com/sora804/sns/backend/internal/usecase"
)

// newTestSeeder はメモリ実装を使う投入担当を作る。
// 引数: store (*memory.Store) データ置き場
// 戻り値: (*seeder) 投入担当
func newTestSeeder(store *memory.Store) *seeder {
	// 軽い設定のハッシュ化とメモリ実装で組み立て
	hasher := security.NewArgon2Hasher(security.Argon2Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8})
	stores := seedStores{users: store.Users, sessions: store.Sessions, posts: store.Posts, follows: store.Follows}
	return newSeeder(stores, hasher)
}

// TestSeedTwiceDoesNotDuplicate は2回投入しても件数が変わらないことを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestSeedTwiceDoesNotDuplicate(t *testing.T) {
	// 2回投入
	ctx := context.Background()
	store := memory.New()
	worker := newTestSeeder(store)
	for range 2 {
		if err := worker.seed(ctx, newSeedData()); err != nil {
			t.Fatal(err)
		}
	}

	// alice の件数が増えていないことを確認
	profile, err := store.Users.FindProfile(ctx, "alice", 0)
	if err != nil {
		t.Fatal(err)
	}
	if profile.PostCount != 2 || profile.FollowerCount != 1 || profile.FollowingCount != 1 {
		t.Errorf("profile = %+v", profile)
	}

	// carol の投稿が1件のままであることを確認
	page, err := worker.timelines.ListByUser(ctx, "carol", usecase.ListInput{})
	if err != nil || len(page.Items) != 1 {
		t.Errorf("carol の投稿 = %+v, %v", page, err)
	}
}

// TestSeedFailsOnInvalidData は不正なデータで失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestSeedFailsOnInvalidData(t *testing.T) {
	// 短すぎるハンドルで投入して失敗を確認
	data := seedData{users: []seedUser{{"x", "短すぎる"}}}
	if err := newTestSeeder(memory.New()).seed(context.Background(), data); err == nil {
		t.Error("不正なハンドルが成功した")
	}
}

// TestValidateLocalDatabaseURL はローカルだけを許可することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestValidateLocalDatabaseURL(t *testing.T) {
	// 接続先と期待結果の一覧
	tests := []struct {
		url     string
		wantErr bool
	}{
		{"postgres://sns@127.0.0.1:5433/sns", false},
		{"postgres://sns@localhost/sns", false},
		{"postgres://sns@[::1]:5432/sns", false},
		{"postgres://sns@db.example.com/sns", true},
		{"", true},
		{"://broken", true},
	}

	// 各接続先の判定を確認
	for _, tt := range tests {
		if err := validateLocalDatabaseURL(tt.url); (err != nil) != tt.wantErr {
			t.Errorf("%q: err = %v", tt.url, err)
		}
	}
}
