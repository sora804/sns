package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
)

// TestUnlikeMissingPost は存在しない投稿のいいね解除が失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestUnlikeMissingPost(t *testing.T) {
	const missingPostID = 9999

	// ユーザーを用意
	e := newEnv()
	u := e.user(t, "taro")

	// 存在しない対象は ErrNotFound
	if err := e.likes.Unlike(context.Background(), u.ID, missingPostID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Unlike: %v", err)
	}
}
