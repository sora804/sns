package domain

import (
	"errors"
	"strings"
	"testing"
)

// TestNewPost は本文の検証を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewPost(t *testing.T) {
	// 本文と期待結果の一覧
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{"通常", "こんにちは", false},
		{"ちょうど140文字", strings.Repeat("あ", 140), false},
		{"141文字", strings.Repeat("あ", 141), true},
		{"空", "", true},
		{"空白のみ", " \n\t ", true},
	}

	// 成否とエラーの種類を確認
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPost(1, tt.body)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrValidation) {
				t.Errorf("ErrValidation ではない: %v", err)
			}
		})
	}
}

// TestNewUser は登録内容の検証を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewUser(t *testing.T) {
	// 入力と期待結果の一覧
	tests := []struct {
		name                  string
		handle, display, mail string
		wantErr               bool
	}{
		{"正常", "taro_1", "太郎", "taro@example.com", false},
		{"ハンドルが短い", "ab", "太郎", "taro@example.com", true},
		{"ハンドルが長い", "abcdefghijklmnop", "太郎", "taro@example.com", true},
		{"ハンドルに不正文字", "taro-1", "太郎", "taro@example.com", true},
		{"表示名が空", "taro", "  ", "taro@example.com", true},
		{"メール形式が不正", "taro", "太郎", "not-an-email", true},
		{"名前付きメールは不可", "taro", "太郎", "Taro <taro@example.com>", true},
	}

	// 成否を確認
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewUser(NewUserInput{Handle: tt.handle, DisplayName: tt.display, Email: tt.mail, PasswordHash: "hash"})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

// TestNewUserLowercasesEmail はメールの小文字化を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewUserLowercasesEmail(t *testing.T) {
	// 大文字を含むメールで作成
	u, err := NewUser(NewUserInput{Handle: "taro", DisplayName: "太郎", Email: "Taro@Example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}

	// 小文字に揃うことを確認
	if u.Email != "taro@example.com" {
		t.Errorf("email = %q", u.Email)
	}
}

// TestValidatePassword はパスワード長の検証を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestValidatePassword(t *testing.T) {
	// 短いパスワードは拒否
	if ValidatePassword("short") == nil {
		t.Error("短いパスワードが通った")
	}

	// 十分な長さは許可
	if ValidatePassword("long-enough-password") != nil {
		t.Error("正しいパスワードが拒否された")
	}
}
