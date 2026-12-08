package handler

import (
	"errors"
	"testing"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/usecase"
)

// TestParseCursor は正しいカーソルと不正なカーソルを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestParseCursor(t *testing.T) {
	// 省略は 0
	if got, err := parseCursor(gen.OptString{}); err != nil || got != 0 {
		t.Errorf("省略 = %d, %v", got, err)
	}

	// 数値はそのまま変換
	if got, err := parseCursor(gen.NewOptString("42")); err != nil || got != 42 {
		t.Errorf("数値 = %d, %v", got, err)
	}

	// 不正な値は入力エラー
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
	// 続きがなければ null と空配列
	if got := convertPage(&usecase.Page{}); !got.NextCursor.Null || got.Items == nil {
		t.Errorf("続きなし = %+v", got)
	}

	// 続きがあれば文字列のカーソル
	if got := convertPage(&usecase.Page{NextCursor: 5}); got.NextCursor.Null || got.NextCursor.Value != "5" {
		t.Errorf("続きあり = %+v", got.NextCursor)
	}
}
