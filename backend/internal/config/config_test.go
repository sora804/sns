package config

import "testing"

// TestLoad は指定値と既定値が反映されることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		port, secure string
		want         Config
	}{
		{"既定値", "", "", Config{Addr: ":8080", DatabaseURL: "postgres://x", CookieSecure: true}},
		{"指定値", "9000", "false", Config{Addr: ":9000", DatabaseURL: "postgres://x", CookieSecure: false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "postgres://x")
			t.Setenv("PORT", tt.port)
			t.Setenv("COOKIE_SECURE", tt.secure)
			got, err := Load()
			if err != nil || *got != tt.want {
				t.Fatalf("Load() = %+v, %v", got, err)
			}
		})
	}
}

// TestLoadRequiresDatabaseURL は接続先が無いと失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Error("DATABASE_URL が空でも成功した")
	}
}
