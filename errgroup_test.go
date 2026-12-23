package errgroup_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/min0625/errgroup"
)

// waitPanic calls g.Wait and returns the value it panics with. The test fails
// if Wait returns or panics with a value that is not a T.
func waitPanic[T any](t *testing.T, g *errgroup.Group) (v T) {
	t.Helper()

	defer func() {
		t.Helper()

		p := recover()

		var ok bool
		if v, ok = p.(T); !ok {
			t.Fatalf("Wait panic value = %T (%v), want %v", p, p, reflect.TypeFor[T]())
		}
	}()

	_ = g.Wait()

	return v
}

func Test_Group(t *testing.T) {
	t.Parallel()

	var (
		jobXIsDone bool
		jobYIsDone bool
	)

	var g errgroup.Group

	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)

		jobXIsDone = true

		return nil
	})

	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)

		jobYIsDone = true

		return nil
	})

	if err := g.Wait(); err != nil {
		t.Fatalf("Wait() = %v, want nil", err)
	}

	if !jobXIsDone || !jobYIsDone {
		t.Errorf("jobs done = %t, %t, want both true", jobXIsDone, jobYIsDone)
	}
}

func Test_WithContext(t *testing.T) {
	t.Parallel()

	myErr := errors.New("oops")

	var jobIsCanceled bool

	g, ctx := errgroup.WithContext(context.Background())

	g.Go(func() error {
		return myErr
	})

	g.Go(func() error {
		select {
		case <-ctx.Done():
			jobIsCanceled = true
		case <-time.After(3 * time.Second):
			t.Error("context should be canceled")
		}

		return nil
	})

	if err := g.Wait(); !errors.Is(err, myErr) {
		t.Fatalf("Wait() = %v, want %v", err, myErr)
	}

	if !jobIsCanceled {
		t.Error("job was not canceled")
	}
}

func Test_WithContext_Panic(t *testing.T) {
	t.Parallel()

	var jobIsCanceled bool

	g, ctx := errgroup.WithContext(context.Background())

	g.Go(func() error {
		select {
		case <-ctx.Done():
			jobIsCanceled = true
		case <-time.After(3 * time.Second):
			t.Error("context should be canceled when a goroutine panics")
		}

		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	waitPanic[errgroup.PanicValue](t, g)

	if !jobIsCanceled {
		t.Error("job was not canceled")
	}
}

func Test_Group_Error(t *testing.T) {
	t.Parallel()

	myErr := errors.New("oops")

	var (
		jobXIsDone bool
		jobYIsDone bool
	)

	var g errgroup.Group

	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)

		jobXIsDone = true

		return nil
	})

	g.Go(func() error {
		time.Sleep(100 * time.Millisecond)

		jobYIsDone = true

		return myErr
	})

	if err := g.Wait(); !errors.Is(err, myErr) {
		t.Fatalf("Wait() = %v, want %v", err, myErr)
	}

	if !jobXIsDone || !jobYIsDone {
		t.Errorf("jobs done = %t, %t, want both true", jobXIsDone, jobYIsDone)
	}
}

func Test_Group_Panic(t *testing.T) {
	t.Parallel()

	var g errgroup.Group

	g.Go(func() error {
		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	waitPanic[errgroup.PanicValue](t, &g)
}

func Test_Group_PanicValue(t *testing.T) {
	t.Parallel()

	var g errgroup.Group

	g.Go(func() error {
		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	pv := waitPanic[errgroup.PanicValue](t, &g)

	if pv.Recovered != "oops" {
		t.Errorf("Recovered = %v, want oops", pv.Recovered)
	}

	if len(pv.Stack) == 0 {
		t.Error("Stack is empty")
	}
}

func Test_Group_PanicError(t *testing.T) {
	t.Parallel()

	panicValue := errors.New("oops")

	var g errgroup.Group

	g.Go(func() error {
		return nil
	})

	g.Go(func() error {
		panic(panicValue)
	})

	pe := waitPanic[errgroup.PanicError](t, &g)

	if pe.Recovered != panicValue { //nolint:errorlint // must be the same value, not a wrapper
		t.Errorf("Recovered = %v, want %v", pe.Recovered, panicValue)
	}

	if len(pe.Stack) == 0 {
		t.Error("Stack is empty")
	}

	if !strings.Contains(pe.Error(), "Test_Group_PanicError.func") {
		t.Errorf("Error must include the stack of the panicking goroutine, got %q", pe.Error())
	}
}

func Test_Group_TryGo(t *testing.T) {
	t.Parallel()

	var g errgroup.Group

	g.SetLimit(1)

	started := make(chan struct{})
	release := make(chan struct{})

	// First goroutine: occupies the single slot.
	accepted := g.TryGo(func() error {
		close(started)
		<-release

		return nil
	})

	if !accepted {
		t.Fatal("first TryGo should be accepted")
	}

	// Wait until the first goroutine is running so the limit is truly reached.
	<-started

	// Second TryGo should be rejected because the limit is reached.
	accepted = g.TryGo(func() error {
		return nil
	})

	if accepted {
		t.Error("TryGo should be rejected when limit is reached")
	}

	// Release the first goroutine.
	close(release)

	if err := g.Wait(); err != nil {
		t.Fatalf("Wait() = %v, want nil", err)
	}
}

func Test_Group_PanicError_Unwrap(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("oops")

	var g errgroup.Group

	g.Go(func() error {
		panic(sentinel)
	})

	err := waitPanic[error](t, &g)

	// PanicError.Unwrap exposes the original error to errors.Is/As.
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(%v, %v) = false, want true", err, sentinel)
	}

	var pe errgroup.PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("errors.As(%T, *errgroup.PanicError) = false, want true", err)
	}
}

func Test_Group_Panic_AlreadyPanicError(t *testing.T) {
	t.Parallel()

	orig := errgroup.PanicError{
		Recovered: errors.New("oops"),
		Stack:     []byte("original stack"),
	}

	var g errgroup.Group

	g.Go(func() error {
		panic(orig)
	})

	pe := waitPanic[errgroup.PanicError](t, &g)

	// An already-wrapped PanicError is propagated unchanged, not re-wrapped
	// (the original Stack is preserved).
	if !errors.Is(pe.Recovered, orig.Recovered) || !bytes.Equal(pe.Stack, orig.Stack) {
		t.Errorf("got %q, want %q", pe, orig)
	}
}

func Test_Group_Panic_AlreadyPanicValue(t *testing.T) {
	t.Parallel()

	orig := errgroup.PanicValue{
		Recovered: "oops",
		Stack:     []byte("original stack"),
	}

	var g errgroup.Group

	g.Go(func() error {
		panic(orig)
	})

	pv := waitPanic[errgroup.PanicValue](t, &g)

	// An already-wrapped PanicValue is propagated unchanged, not re-wrapped
	// (the original Stack is preserved).
	if pv.Recovered != "oops" || !bytes.Equal(pv.Stack, orig.Stack) {
		t.Errorf("got %q, want %q", pv, orig)
	}
}

func Test_PanicValue_String_WithoutStack(t *testing.T) {
	t.Parallel()

	pv := errgroup.PanicValue{Recovered: "oops"}

	if got, want := pv.String(), "recovered from errgroup.Group: oops"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func Test_PanicValue_String_WithStack(t *testing.T) {
	t.Parallel()

	pv := errgroup.PanicValue{Recovered: "oops", Stack: []byte("the stack")}

	if got, want := pv.String(), "recovered from errgroup.Group: oops\nthe stack"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func Test_Group_MultiplePanics(t *testing.T) {
	t.Parallel()

	// When several goroutines panic concurrently, Wait re-panics with a single
	// recovered value; the other panics are silently discarded rather than
	// collected. This exercises the throw drop path (channel already full) and
	// asserts Wait neither deadlocks nor races (run under -race).
	const n = 10

	var g errgroup.Group

	start := make(chan struct{})

	for i := range n {
		g.Go(func() error {
			<-start

			panic(fmt.Sprintf("panic %d", i))
		})
	}

	close(start)

	pv := waitPanic[errgroup.PanicValue](t, &g)

	if s, ok := pv.Recovered.(string); !ok || !strings.Contains(s, "panic ") {
		t.Errorf("Recovered = %v, want one of the panic values", pv.Recovered)
	}
}

func Test_Group_TryGo_Panic(t *testing.T) {
	t.Parallel()

	var g errgroup.Group

	accepted := g.TryGo(func() error {
		panic("oops from TryGo")
	})

	if !accepted {
		t.Fatal("TryGo should be accepted")
	}

	pv := waitPanic[errgroup.PanicValue](t, &g)

	if pv.Recovered != "oops from TryGo" {
		t.Errorf("Recovered = %v, want oops from TryGo", pv.Recovered)
	}

	if len(pv.Stack) == 0 {
		t.Error("Stack is empty")
	}
}

func Test_Group_Panic_WaitsForAll(t *testing.T) {
	t.Parallel()

	var (
		g        errgroup.Group
		finished atomic.Bool
	)

	started := make(chan struct{})

	g.Go(func() error {
		close(started)
		time.Sleep(50 * time.Millisecond)
		finished.Store(true)

		return nil
	})

	<-started

	g.Go(func() error {
		panic("oops")
	})

	waitPanic[errgroup.PanicValue](t, &g)

	if !finished.Load() {
		t.Error("Wait must not return while goroutines are running")
	}
}

func Test_PanicError_Error_WithoutStack(t *testing.T) {
	t.Parallel()

	pe := errgroup.PanicError{Recovered: errors.New("oops")}

	if got, want := pe.Error(), "recovered from errgroup.Group: oops"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func Test_PanicError_Error_WithStack(t *testing.T) {
	t.Parallel()

	pe := errgroup.PanicError{Recovered: errors.New("oops"), Stack: []byte("the stack")}

	if got, want := pe.Error(), "recovered from errgroup.Group: oops\nthe stack"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
