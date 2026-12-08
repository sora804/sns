// Package handler は ogen が生成したインターフェース（internal/gen）を実装し、HTTPの入出力を担う。
// 業務ルールはここに書かない。
package handler

import (
	"net/http"

	"github.com/sora804/sns/backend/internal/domain"
	"github.com/sora804/sns/backend/internal/gen"
	"github.com/sora804/sns/backend/internal/middleware"
	"github.com/sora804/sns/backend/internal/usecase"
)

// Deps は handler が使うユースケースと設定。
type Deps struct {
	Auth         *usecase.AuthUsecase
	Posts        *usecase.PostUsecase
	Timelines    *usecase.TimelineUsecase
	Profiles     *usecase.ProfileUsecase
	Follows      *usecase.FollowUsecase
	Likes        *usecase.LikeUsecase
	CookieSecure bool
}

// API は目的別の handler を束ねて gen.Handler と gen.SecurityHandler を実装する。
type API struct {
	*AuthHandler
	*UserHandler
	*PostHandler
	*LikeHandler
	*TimelineHandler
	*ErrorResponder
}

var (
	_ gen.Handler         = (*API)(nil)
	_ gen.SecurityHandler = (*API)(nil)
)

// newAPI は依存を目的別の handler に配る。
// 引数: deps (Deps) ユースケースと設定
// 戻り値: (*API) 組み立てた handler
func newAPI(deps Deps) *API {
	// 担当ごとのハンドラーを組み立て
	return &API{
		AuthHandler:     &AuthHandler{auth: deps.Auth, cookieSecure: deps.CookieSecure},
		UserHandler:     &UserHandler{profiles: deps.Profiles, follows: deps.Follows},
		PostHandler:     &PostHandler{posts: deps.Posts},
		LikeHandler:     &LikeHandler{likes: deps.Likes},
		TimelineHandler: &TimelineHandler{timelines: deps.Timelines},
		ErrorResponder:  &ErrorResponder{},
	}
}

// NewRouter はルーティングと共通処理を組み立てる。
// 引数: deps (Deps) ユースケースと設定
// 戻り値: (http.Handler) サーバーに渡す処理, (error) 生成コードの初期化失敗
func NewRouter(deps Deps) (http.Handler, error) {
	// API の共通パス
	const apiPrefix = "/api/v1"

	// API サーバーの作成
	apiServer, err := newAPIServer(newAPI(deps), apiPrefix)
	if err != nil {
		return nil, err
	}

	// 経路の登録
	mux := http.NewServeMux()
	mux.Handle(apiPrefix+"/", apiServer)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	// 共通処理で包む
	return applyMiddleware(mux), nil
}

// newAPIServer は生成されたサーバーに、エラー時の応答をそろえて設定する。
// 引数: api (*API) handler, prefix (string) パスの接頭辞
// 戻り値: (http.Handler) API サーバー, (error) 初期化の失敗
func newAPIServer(api *API, prefix string) (http.Handler, error) {
	// 404 と 405 も API 共通のエラー形式で返す設定
	return gen.NewServer(api, api,
		gen.WithPathPrefix(prefix),
		gen.WithErrorHandler(api.handleError),
		gen.WithNotFound(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, api.NewError(r.Context(), domain.ErrNotFound))
		}),
		gen.WithMethodNotAllowed(func(w http.ResponseWriter, _ *http.Request, _ string) {
			writeError(w, buildError(errorDetail{status: http.StatusMethodNotAllowed, code: "method_not_allowed", message: "許可されていないメソッドです"}))
		}),
	)
}

// applyMiddleware は横断的な処理を重ねる。外側から panic 回復、ログ、CSRF の順。
// 引数: next (http.Handler) 包む対象
// 戻り値: (http.Handler) 包んだ処理
func applyMiddleware(next http.Handler) http.Handler {
	// CSRF 対策
	protected := middleware.RequireCSRFHeader(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, buildError(errorDetail{status: http.StatusForbidden, code: "csrf", message: "リクエストが不正です"}))
	})(next)

	// ログと panic 回復
	return middleware.RecoverPanic(middleware.LogRequest(protected))
}
