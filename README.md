# errgroup
[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/errgroup.svg)](https://pkg.go.dev/github.com/min0625/errgroup)
[![codecov](https://codecov.io/gh/min0625/errgroup/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/errgroup)

**English** | [繁體中文](README.zh-TW.md)

A drop-in `golang.org/x/sync/errgroup` replacement that recovers panics in goroutines and re-panics them inside the `Wait` call. It behaves like the original except when a goroutine panics; see [Panic behaviour](#panic-behaviour).

Ref: https://github.com/golang/go/issues/53757

## Packages

| Package | Description |
|---|---|
| `github.com/min0625/errgroup` | Drop-in replacement for `golang.org/x/sync/errgroup` with panic recovery |
| [`github.com/min0625/errgroup/x/errgroup`](x/errgroup/README.md) | Context-aware variant — passes `context.Context` directly into each goroutine function |

## Installation
```sh
go get github.com/min0625/errgroup
```

## Example
```go
package main

import (
	"fmt"

	"github.com/min0625/errgroup"
)

func main() {
	// This case uses "github.com/min0625/errgroup" which will catch panics.
	// If you import "golang.org/x/sync/errgroup" instead, it won't catch panics.
	// You can try this in the Go Playground: https://go.dev/play/p/7pUX6uQ2mCH
	var g errgroup.Group

	defer func() {
		// Will catch the panic.
		if p := recover(); p != nil {
			switch t := p.(type) {
			case errgroup.PanicValue:
				fmt.Println(t.Recovered)
			case errgroup.PanicError:
				fmt.Println(t.Recovered)
			}
		}
	}()

	g.Go(func() error {
		// Do something
		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	if err := g.Wait(); err != nil {
		// Handle error
		fmt.Println(err)
		return
	}

	// Output: oops
}
```

## Panic behaviour

Panics in goroutines started by `Go` or `TryGo` are caught and re-panicked inside `Wait`, wrapped as:

- `PanicError` — when the panicked value implements `error`
- `PanicValue` — for all other values

Both types expose a `Stack` field containing the stack trace captured at the point of the panic. Their text (`PanicError.Error()`, `PanicValue.String()`) includes this stack, so it spans many lines and contains internal file paths and function names: do not send it to clients. Use `Recovered` for a one-line message.

If multiple goroutines panic concurrently, only the first panic is propagated; the rest are silently discarded.

`Wait` re-panics only after every goroutine in the group has returned, so recovering the panic never leaves goroutines running. With `WithContext`, the context is canceled as soon as a goroutine panics; goroutines should watch `ctx.Done()`, otherwise `Wait`, and the panic, is delayed until they finish. If a goroutine waits for the one that panicked (on a channel, lock or `sync.WaitGroup`) and does not watch `ctx.Done()` (a zero `Group` has no context), `Wait` blocks forever and the panic never appears.

`Wait` is the only place a panic is reported: if `Wait` is never called or never reached, the panic is lost. This is the main difference from `golang.org/x/sync/errgroup`, where a panic crashes the program immediately. `runtime.Goexit` is not propagated.

### Relation to the Go proposal

[golang/go#53757](https://github.com/golang/go/issues/53757) proposed this behaviour, and `golang.org/x/sync` v0.14.0 implemented it, but v0.16.0 reverted it and the Go team no longer plans to implement it. The reasons given, citing [#74275](https://github.com/golang/go/issues/74275), [#74304](https://github.com/golang/go/issues/74304) and [#74306](https://github.com/golang/go/issues/74306), were:

- the panic is delayed until `Wait`, possibly long after it happened;
- the stack of the panicking goroutine becomes a value, hidden from crash-monitoring tools that read goroutine stacks;
- it risks deadlocks that hide the panic entirely: the panic can leave the program in a state where `Wait` is never reached.

These trade-offs apply to this package too. `PanicError` and `PanicValue` include the stack in their text, so crash logs show where the panic happened. If you want a panic to crash the program immediately, use `golang.org/x/sync/errgroup` and `recover` inside your functions where needed.
