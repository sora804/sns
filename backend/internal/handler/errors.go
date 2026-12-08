package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
)

// ErrorResponder はエラーを HTTP の応答に変換する。
type ErrorResponder struct{}

// errorDetail はエラー応答の内容。
type errorDetail struct {
	status  int
	code    string
	message string
	field   string // 入力項目に関するエラーのときだけ設定
}

// buildError は生成型のエラー応答を作る。
// 引数: detail (errorDetail) 応答の内容
// 戻り値: (*gen.ErrorStatusCode) ステータス付きのエラー本文
func buildError(detail errorDetail) *gen.ErrorStatusCode {
	// 本文の組み立て
	body := gen.Error{Code: detail.code, Message: detail.message}
	if detail.field != "" {
		body.Field = gen.NewOptString(detail.field)
	}

	// ステータスを付ける
	return &gen.ErrorStatusCode{StatusCode: detail.status, Response: body}
}

// NewError は業務エラーなどを HTTP ステータスとエラー本文に変換する。想定外のエラーは詳細を隠す。
// 引数: _ (context.Context) 未使用, err (error) 起きたエラー
// 戻り値: (*gen.ErrorStatusCode) エラー応答
func (e *ErrorResponder) NewError(_ context.Context, err error) *gen.ErrorStatusCode {
	// 入力値の不正
	var invalid *domain.ValidationError
	if errors.As(err, &invalid) {
		return buildError(errorDetail{status: http.StatusBadRequest, code: "validation_error", message: invalid.Message, field: invalid.Field})
	}

	// 業務エラー
	if detail, ok := findBusinessError(err); ok {
		return buildError(detail)
	}

	// ogen がリクエストの解析・検証で返すエラー（JSON形式の誤り、制約違反など）
	if ogenerrors.ErrorCode(err) == http.StatusBadRequest {
		return buildError(errorDetail{status: http.StatusBadRequest, code: "validation_error", message: "入力が正しくありません"})
	}

	// 想定外
	slog.Error("unhandled", "err", err)
	return buildError(errorDetail{status: http.StatusInternalServerError, code: "internal_error", message: "サーバーエラーが発生しました"})
}

// findBusinessError は業務エラーに対応する応答内容を表から探す。
// 引数: err (error) 起きたエラー
// 戻り値: (errorDetail) 応答内容, (bool) 該当があれば true
func findBusinessError(err error) (errorDetail, bool) {
	// 認証エラーは2か所で使うので先に定義
	unauthorized := errorDetail{status: http.StatusUnauthorized, code: "unauthorized", message: "ログインが必要です"}

	// ogen の認証エラーは型で判定
	var securityErr *ogenerrors.SecurityError
	if errors.As(err, &securityErr) {
		return unauthorized, true
	}

	// 対応表の照合
	table := []struct {
		target error
		detail errorDetail
	}{
		{domain.ErrUnauthorized, unauthorized},
		{domain.ErrForbidden, errorDetail{status: http.StatusForbidden, code: "forbidden", message: "この操作は許可されていません"}},
		{domain.ErrNotFound, errorDetail{status: http.StatusNotFound, code: "not_found", message: "見つかりません"}},
		{domain.ErrConflict, errorDetail{status: http.StatusConflict, code: "conflict", message: "すでに使われています"}},
	}
	for _, entry := range table {
		if errors.Is(err, entry.target) {
			return entry.detail, true
		}
	}
	return errorDetail{}, false
}

// handleError は ogen 内部で起きたエラー（認証・解析・検証）を同じ形式で返す。
// 引数が4つあるのは、ogen の ErrorHandler 型で決まっているため。
// 引数: ctx (context.Context) 中断と期限, w (http.ResponseWriter) 応答先, _ (*http.Request) 未使用, err (error) 起きたエラー
// 戻り値: なし
func (e *ErrorResponder) handleError(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	writeError(w, e.NewError(ctx, err))
}

// writeError はエラー応答を JSON で書き出す。
// 引数: w (http.ResponseWriter) 応答先, response (*gen.ErrorStatusCode) エラー内容
// 戻り値: なし
func writeError(w http.ResponseWriter, response *gen.ErrorStatusCode) {
	// 生成された MarshalJSON を使うため、ポインタで渡す（Field が未設定のときも正しく出力される）
	body, err := json.Marshal(&response.Response)
	if err != nil {
		slog.Error("encode error response", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// 書き出し
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(response.StatusCode)
	_, _ = w.Write(body)
}
