// Package errgroup provides a more robust error group implementation
// that extends golang.org/x/sync/errgroup with panic recovery.
package errgroup

import (
	"fmt"
	"runtime/debug"
)

// A PanicError wraps an error recovered from an unhandled panic
// when calling a function passed to Go or TryGo.
//
// Its Error method includes the stack trace, so the text spans many lines and
// contains internal file paths and function names: do not send it to clients.
// Use Recovered for a one-line message.
type PanicError struct {
	// Recovered is the error value that was passed to panic.
	Recovered error
	// Stack is the stack trace captured at the point of the panic.
	Stack []byte
}

var _ error = PanicError{}

func (p PanicError) Error() string {
	// Include the stack: when Wait re-panics, the crash log otherwise points
	// only at Wait, not at the goroutine that panicked.
	if len(p.Stack) > 0 {
		return fmt.Sprintf("recovered from errgroup.Group: %v\n%s", p.Recovered, p.Stack)
	}

	return fmt.Sprintf("recovered from errgroup.Group: %v", p.Recovered)
}

func (p PanicError) Unwrap() error { return p.Recovered }

// A PanicValue wraps a value that does not implement the error interface,
// recovered from an unhandled panic when calling a function passed to Go or
// TryGo.
//
// Its String method includes the stack trace, so the text spans many lines and
// contains internal file paths and function names: do not send it to clients.
// Use Recovered for a one-line message.
type PanicValue struct {
	// Recovered is the value that was passed to panic.
	Recovered any
	// Stack is the stack trace captured at the point of the panic.
	Stack []byte
}

func (p PanicValue) String() string {
	if len(p.Stack) > 0 {
		return fmt.Sprintf("recovered from errgroup.Group: %v\n%s", p.Recovered, p.Stack)
	}

	return fmt.Sprintf("recovered from errgroup.Group: %v", p.Recovered)
}

func exception(recovered any) any {
	if recovered == nil {
		return nil
	}

	if p, ok := recovered.(PanicError); ok {
		return p
	}

	if p, ok := recovered.(PanicValue); ok {
		return p
	}

	if err, ok := recovered.(error); ok {
		return PanicError{
			Recovered: err,
			Stack:     debug.Stack(),
		}
	}

	return PanicValue{
		Recovered: recovered,
		Stack:     debug.Stack(),
	}
}
