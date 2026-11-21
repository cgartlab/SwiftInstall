package cli

import "fmt"

// ExitError 让命令能指定退出码：内容问题用 1，核验未完成用 2。
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string { return e.Err.Error() }
func (e *ExitError) Unwrap() error { return e.Err }

// exitWith 构造带退出码的错误。
func exitWith(code int, format string, args ...any) error {
	return &ExitError{Code: code, Err: fmt.Errorf(format, args...)}
}
