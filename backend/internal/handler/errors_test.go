package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
)

// TestNewError はエラーの種類ごとのステータスを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewError(t *testing.T) {
	// エラーと期待ステータスの一覧
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"入力不正", &domain.ValidationError{Field: "body", Message: "x"}, http.StatusBadRequest},
		{"未認証", domain.ErrUnauthorized, http.StatusUnauthorized},
		{"権限なし", domain.ErrForbidden, http.StatusForbidden},
		{"対象なし（包まれていても判定）", fmt.Errorf("wrap: %w", domain.ErrNotFound), http.StatusNotFound},
		{"重複", domain.ErrConflict, http.StatusConflict},
		{"想定外", errors.New("db down"), http.StatusInternalServerError},
	}

	// 変換後のステータスを確認
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (&ErrorResponder{}).NewError(context.Background(), tt.err)
			if got.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", got.StatusCode, tt.want)
			}
		})
	}
}
