package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// serve は handler に1回リクエストを送ってステータスを返す。
// 引数: handler (http.Handler) 対象, request (*http.Request) 送るリクエスト
// 戻り値: (int) HTTP ステータス
func serve(handler http.Handler, request *http.Request) int {
	// 実行してステータスを返す
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

// TestRequireCSRFHeader は通す場合と拒否する場合を確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestRequireCSRFHeader(t *testing.T) {
	// 拒否時に 403 を返す対象を用意
	handler := RequireCSRFHeader(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))

	// メソッド、ヘッダー、期待ステータスの一覧
	tests := []struct {
		name, method, header string
		want                 int
	}{
		{"GET はヘッダー不要", http.MethodGet, "", http.StatusOK},
		{"POST はヘッダーがあれば通る", http.MethodPost, "web", http.StatusOK},
		{"POST はヘッダーが無いと拒否", http.MethodPost, "", http.StatusForbidden},
		{"DELETE はヘッダーが無いと拒否", http.MethodDelete, "", http.StatusForbidden},
	}

	// 各条件のステータスを確認
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "/", nil)
			request.Header.Set(CSRFHeader, tt.header)
			if got := serve(handler, request); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestRecoverPanic は panic が 500 になり、正常時は素通しすることを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestRecoverPanic(t *testing.T) {
	// panic は 500 になる
	panicking := RecoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	if got := serve(panicking, httptest.NewRequest(http.MethodGet, "/", nil)); got != http.StatusInternalServerError {
		t.Errorf("panic 時 status = %d", got)
	}

	// 正常時は影響しない
	normal := RecoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	if got := serve(normal, httptest.NewRequest(http.MethodGet, "/", nil)); got != http.StatusOK {
		t.Errorf("正常時 status = %d", got)
	}
}

// TestLogRequestKeepsStatus は成功と失敗のステータスを変えないことを確認する。
// 引数: t (*testing.T) テストの実行状態
// 戻り値: なし
func TestLogRequestKeepsStatus(t *testing.T) {
	// 記録を挟んでもステータスが変わらないことを確認
	for _, status := range []int{http.StatusCreated, http.StatusNotFound} {
		handler := LogRequest(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		if got := serve(handler, httptest.NewRequest(http.MethodGet, "/", nil)); got != status {
			t.Errorf("status = %d, want %d", got, status)
		}
	}
}
