package domain

import "errors"

// 業務エラー。handler で HTTP ステータスに変換する。
// errors.Is で比較する基準値なので、パッケージ変数にしている。
var (
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("forbidden")
	ErrUnauthorized = errors.New("unauthorized")
	ErrConflict     = errors.New("conflict")
	ErrValidation   = errors.New("validation error")
)

// ValidationError は入力値が不正なときのエラー。errors.Is(err, ErrValidation) で判定できる。
type ValidationError struct {
	Field   string
	Message string
}

// Error はエラー内容を文字列にする。
// 引数: なし
// 戻り値: (string) "項目名: 理由"
func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

// Is は errors.Is で ErrValidation と一致させる。
// 引数: target (error) 比較対象のエラー
// 戻り値: (bool) target が ErrValidation なら true
func (e *ValidationError) Is(target error) bool { return target == ErrValidation }

// buildValidationError は入力値の不正を表すエラーを作る。
// 引数: field (string) 項目名, message (string) 利用者向けの理由
// 戻り値: (error) *ValidationError
func buildValidationError(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}
