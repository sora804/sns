package main

import (
	"context"
	"net/http"
	"testing"
)

// TestNewHTTPServerSetsTimeouts は時間制限が設定されることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestNewHTTPServerSetsTimeouts(t *testing.T) {
	server := newHTTPServer(":0", http.NewServeMux())
	if server.ReadHeaderTimeout == 0 || server.ReadTimeout == 0 || server.WriteTimeout == 0 || server.IdleTimeout == 0 {
		t.Errorf("server = %+v", server)
	}
}

// TestServeUntilStopped は停止の合図で正常終了し、待ち受け失敗はエラーになることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestServeUntilStopped(t *testing.T) {
	stopped, cancel := context.WithCancel(context.Background())
	cancel()
	if err := serveUntilStopped(stopped, newHTTPServer("127.0.0.1:0", http.NewServeMux())); err != nil {
		t.Errorf("停止: %v", err)
	}
	if err := serveUntilStopped(context.Background(), newHTTPServer("invalid-address", http.NewServeMux())); err == nil {
		t.Error("不正な待ち受け先が成功した")
	}
}

// TestConnectDatabaseRejectsInvalidURL は不正な接続文字列で失敗することを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestConnectDatabaseRejectsInvalidURL(t *testing.T) {
	if _, err := connectDatabase(context.Background(), "://broken"); err == nil {
		t.Error("不正な接続文字列が成功した")
	}
}
