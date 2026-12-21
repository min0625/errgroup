// Package errgroup provides a more robust error group implementation
// that extends golang.org/x/sync/errgroup with panic recovery.
package errgroup

import (
	"github.com/min0625/errgroup"
)

// A PanicError wraps an error recovered from an unhandled panic
// when calling a function passed to Go or TryGo.
//
// Its Error method includes the stack trace, so the text spans many lines and
// contains internal file paths and function names: do not send it to clients.
// Use Recovered for a one-line message.
type PanicError = errgroup.PanicError

// A PanicValue wraps a value that does not implement the error interface,
// recovered from an unhandled panic when calling a function passed to Go or
// TryGo.
//
// Its String method includes the stack trace, so the text spans many lines and
// contains internal file paths and function names: do not send it to clients.
// Use Recovered for a one-line message.
type PanicValue = errgroup.PanicValue
