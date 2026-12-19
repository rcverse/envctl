package exit

import (
	"fmt"
)

// Error carries the exit code a failure maps to. Messages must be
// names-only: they name the offending command or credential, never a value.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

func New(code int, format string, args ...any) *Error {
	return &Error{Code: code, Message: "envctl: " + fmt.Sprintf(format, args...)}
}

const (
	Usage  = 1
	System = 2
)
