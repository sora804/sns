// Package config は環境変数から設定を読む。
package config

import (
	"errors"
	"os"
)

type Config struct {
	Addr         string
	DatabaseURL  string
	CookieSecure bool
}

// Load は環境変数から設定を読む。
// 引数: なし
// 戻り値: (*Config) 設定, (error) DATABASE_URL が未設定
func Load() (*Config, error) {
	// 既定値の定義
	const defaultPort = "8080"

	// 設定値の読み込み
	loaded := &Config{
		Addr:        ":" + getEnvOrDefault("PORT", defaultPort),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		// 本番は HTTPS 前提なので Secure を既定で有効にする。ローカルの http で試すときだけ false にする。
		CookieSecure: getEnvOrDefault("COOKIE_SECURE", "true") != "false",
	}

	// 必須項目の確認
	if loaded.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL が設定されていません")
	}
	return loaded, nil
}

// getEnvOrDefault は環境変数を読み、空なら既定値を返す。
// 引数: key (string) 環境変数名, fallback (string) 既定値
// 戻り値: (string) 読んだ値か既定値
func getEnvOrDefault(key, fallback string) string {
	// 空でなければ環境変数の値、空なら既定値
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
