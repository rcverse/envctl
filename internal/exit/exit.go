package exit

import (
	"fmt"
	"strings"
)

// Error carries the exit code a failure maps to. Messages must be
// names-only: they name the offending command or credential, never a value.
type Error struct {
	Code    int
	Message string

	// Format and Args are what an attended screen says in the message's place. They stay apart so
	// that words can change while names and paths cannot.
	Format string
	Args   []any
	Said   bool // Format is a finished sentence, from Say
}

func (e *Error) Error() string { return e.Message }

func New(code int, format string, args ...any) *Error {
	return &Error{Code: code, Message: "envctl: " + fmt.Sprintf(format, args...), Format: format, Args: args}
}

// Say sets the attended words. The plain message, which scripts read, stays as it is.
func (e *Error) Say(format string, args ...any) *Error {
	e.Format, e.Args, e.Said = format, args, true
	return e
}

// Inner is an error quoted inside another's message, without its "envctl: ".
type Inner struct{ Err error }

func (i Inner) String() string { return strings.TrimPrefix(i.Err.Error(), "envctl: ") }

// List is a list of names or paths in a message.
type List []string

func (l List) String() string { return strings.Join(l, ", ") }

const (
	Usage  = 1
	System = 2
)
