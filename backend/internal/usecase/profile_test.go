package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
)

// TestFindMissingProfile は存在しないユーザーのプロフィール取得が失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestFindMissingProfile(t *testing.T) {
	// ユーザーを用意
	e := newEnv()
	u := e.user(t, "taro")

	// 存在しない対象は ErrNotFound
	if _, err := e.profiles.FindProfile(context.Background(), "nobody", u.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindProfile: %v", err)
	}
}
