// Package middleware は handler の前後で共通に行う処理（CSRF対策、panic回復、ログ）。
// 認証は OpenAPI の security として ogen 側で扱う（internal/handler の HandleSessionCookie）。
package middleware

import (
	"log/slog"
	"net/http"
	"slices"
	"time"
)

const (
	SessionCookie = "session"
	// CSRFHeader は状態を変更するリクエストに必須のヘッダー。
	// 別オリジンのフォームからは付けられないため、CSRF対策になる。
	CSRFHeader = "X-Requested-With"
)

// RequireCSRFHeader は状態を変更するリクエストに CSRFHeader を要求する中継処理を作る。
// 引数: onFail (http.HandlerFunc) ヘッダーが無いときの応答
// 戻り値: (func(http.Handler) http.Handler) 次の処理を包む関数
func RequireCSRFHeader(onFail http.HandlerFunc) func(http.Handler) http.Handler {
	// 次の処理を包むミドルウェアを返す
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 状態を変えるのにヘッダーが無いリクエストを拒否
			if !isSafeMethod(r.Method) && r.Header.Get(CSRFHeader) == "" {
				onFail(w, r)
				return
			}

			// 次の処理へ渡す
			next.ServeHTTP(w, r)
		})
	}
}

// isSafeMethod は状態を変更しない HTTP メソッドか調べる。
// 引数: method (string) HTTP メソッド
// 戻り値: (bool) GET/HEAD/OPTIONS なら true
func isSafeMethod(method string) bool {
	return slices.Contains([]string{http.MethodGet, http.MethodHead, http.MethodOptions}, method)
}

// RecoverPanic は panic を 500 に変換してサーバーの停止を防ぐ。
// 引数: next (http.Handler) 包む対象
// 戻り値: (http.Handler) panic を回復する処理
func RecoverPanic(next http.Handler) http.Handler {
	// 次の処理を包むハンドラーを返す
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// panic 時の回復を予約
		defer respondToPanic(w, r)

		// 次の処理へ渡す
		next.ServeHTTP(w, r)
	})
}

// respondToPanic は panic を記録して 500 を返す。recover のため defer で直接呼ぶこと。
// 引数: w (http.ResponseWriter) 応答先, r (*http.Request) 処理中のリクエスト
// 戻り値: なし
func respondToPanic(w http.ResponseWriter, r *http.Request) {
	// panic が無ければ何もしない
	recovered := recover()
	if recovered == nil {
		return
	}

	// 記録して 500 を返す
	slog.Error("panic", "err", recovered, "path", r.URL.Path)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

// statusRecorder は応答のステータスを覚える。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader はステータスを記録してから送る。
// 引数: code (int) HTTP ステータス
// 戻り値: なし
func (w *statusRecorder) WriteHeader(code int) {
	// ログ用に控えてから本来の書き込み
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// LogRequest はリクエストを構造化ログに出す。
// 引数: next (http.Handler) 包む対象
// 戻り値: (http.Handler) ログを出す処理
func LogRequest(next http.Handler) http.Handler {
	// 次の処理を包むハンドラーを返す
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 処理時間とステータスの計測準備
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		// 次の処理を実行
		next.ServeHTTP(recorder, r)

		// 結果の記録
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "ms", time.Since(start).Milliseconds())
	})
}
