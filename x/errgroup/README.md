# errgroup/x/errgroup
[![Go Reference](https://pkg.go.dev/badge/github.com/min0625/errgroup/x/errgroup.svg)](https://pkg.go.dev/github.com/min0625/errgroup/x/errgroup)
[![codecov](https://codecov.io/gh/min0625/errgroup/branch/main/graph/badge.svg)](https://codecov.io/gh/min0625/errgroup)

**English** | [繁體中文](README.zh-TW.md)

A context-aware variant of [`github.com/min0625/errgroup`](../../README.md) that passes a derived `context.Context` directly into each goroutine function, eliminating the need to capture the context via closure.

## Differences from the root package

| | `github.com/min0625/errgroup` | `github.com/min0625/errgroup/x/errgroup` |
|---|---|---|
| Goroutine signature | `func() error` | `func(context.Context) error` |
| Context access | capture via closure | passed as argument |
| Constructor | `WithContext(ctx)` returns `(*Group, context.Context)` | `New(ctx)` returns `*Group` |
| Zero value | valid, no context cancellation | valid, context derived from `context.Background()`, still canceled on error |

## Installation

```sh
go get github.com/min0625/errgroup/x/errgroup
```

## Example

```go
package main

import (
	"context"
	"fmt"

	"github.com/min0625/errgroup/x/errgroup"
)

func main() {
	// This case uses "github.com/min0625/errgroup/x/errgroup" which will catch panics.
	// If you import "golang.org/x/sync/errgroup" instead, it won't catch panics.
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

	g.Go(func(_ context.Context) error {
		// Do something
		return nil
	})

	g.Go(func(_ context.Context) error {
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

`Wait` re-panics only after every goroutine in the group has returned. The context passed to each function is canceled as soon as a goroutine panics; functions should watch `ctx.Done()`, otherwise `Wait`, and the panic, is delayed until they finish. If a function waits for the one that panicked (on a channel, lock or `sync.WaitGroup`) and does not watch `ctx.Done()`, `Wait` blocks forever and the panic never appears. If `Wait` is never called or never reached, the panic is lost. See [Relation to the Go proposal](../../README.md#relation-to-the-go-proposal) for the trade-offs.

## Zero value caveat

A zero-value `Group` (not created with `New`) is valid and automatically initialises itself on the first call to `Go`, `TryGo`, `SetLimit`, or `Wait`. However, its context is derived from `context.Background()`; it is still canceled on the first error. To derive it from your own context (for example, a request context), create the group with `New(ctx)`.
