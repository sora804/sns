package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// TestNewError はエラーの種類ごとのステータスを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewError(t *testing.T) {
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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (&ErrorResponder{}).NewError(context.Background(), tt.err)
			if got.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", got.StatusCode, tt.want)
			}
		})
	}
}

// TestParseCursor は正しいカーソルと不正なカーソルを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestParseCursor(t *testing.T) {
	if got, err := parseCursor(gen.OptString{}); err != nil || got != 0 {
		t.Errorf("省略 = %d, %v", got, err)
	}
	if got, err := parseCursor(gen.NewOptString("42")); err != nil || got != 42 {
		t.Errorf("数値 = %d, %v", got, err)
	}
	for _, invalid := range []string{"abc", "-1"} {
		if _, err := parseCursor(gen.NewOptString(invalid)); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("%q: err = %v", invalid, err)
		}
	}
}

// TestConvertPage は続きがある場合と無い場合のカーソルを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestConvertPage(t *testing.T) {
	if got := convertPage(&usecase.Page{}); !got.NextCursor.Null || got.Items == nil {
		t.Errorf("続きなし = %+v", got)
	}
	if got := convertPage(&usecase.Page{NextCursor: 5}); got.NextCursor.Null || got.NextCursor.Value != "5" {
		t.Errorf("続きあり = %+v", got.NextCursor)
	}
}
