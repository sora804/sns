package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
)

// TestUnfollowMissingUser は存在しない相手のフォロー解除が失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestUnfollowMissingUser(t *testing.T) {
	// ユーザーを用意
	e := newEnv()
	u := e.user(t, "taro")

	// 存在しない対象は ErrNotFound
	if err := e.follows.Unfollow(context.Background(), u.ID, "nobody"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Unfollow: %v", err)
	}
}
