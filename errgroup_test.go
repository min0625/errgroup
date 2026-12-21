package errgroup_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/min0625/errgroup"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	require.NoError(t, g.Wait())
	assert.True(t, jobXIsDone)
	assert.True(t, jobYIsDone)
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
			assert.Fail(t, "context should be canceled")
		}

		return nil
	})

	require.ErrorIs(t, g.Wait(), myErr)
	assert.True(t, jobIsCanceled)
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
			assert.Fail(t, "context should be canceled when a goroutine panics")
		}

		return nil
	})

	g.Go(func() error {
		panic("oops")
	})

	assert.Panics(t, func() {
		_ = g.Wait()
	})
	assert.True(t, jobIsCanceled)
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

	require.ErrorIs(t, g.Wait(), myErr)
	assert.True(t, jobXIsDone)
	assert.True(t, jobYIsDone)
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

	assert.Panics(t, func() {
		_ = g.Wait()
	})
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

	defer func() {
		p := recover()
		require.NotNil(t, p)

		pv, ok := p.(errgroup.PanicValue)
		require.Truef(t, ok, "expected errgroup.PanicValue, got %T", p)

		assert.Equal(t, "oops", pv.Recovered)
		assert.Condition(t, func() (success bool) {
			return len(pv.Stack) > 0
		})

		t.Log(pv.String())
		t.Log(pv.Recovered)
		t.Log(string(pv.Stack))
	}()

	_ = g.Wait()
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

	defer func() {
		p := recover()
		require.NotNil(t, p)

		pe, ok := p.(errgroup.PanicError)
		require.Truef(t, ok, "expected errgroup.PanicError, got %T", p)

		assert.Equal(t, panicValue, pe.Recovered)
		assert.Condition(t, func() (success bool) {
			return len(pe.Stack) > 0
		})
		assert.Contains(
			t,
			pe.Error(),
			"Test_Group_PanicError.func",
			"Error must include the stack of the panicking goroutine",
		)

		t.Log(pe.Error())
		t.Log(pe.Recovered)
		t.Log(string(pe.Stack))
	}()

	_ = g.Wait()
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

	require.True(t, accepted, "first TryGo should be accepted")

	// Wait until the first goroutine is running so the limit is truly reached.
	<-started

	// Second TryGo should be rejected because the limit is reached.
	rejected := g.TryGo(func() error {
		return nil
	})

	assert.False(t, rejected, "TryGo should be rejected when limit is reached")

	// Release the first goroutine.
	close(release)

	require.NoError(t, g.Wait())
}

func Test_Group_PanicError_Unwrap(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("oops")

	var g errgroup.Group

	g.Go(func() error {
		panic(sentinel)
	})

	defer func() {
		p := recover()
		require.NotNil(t, p)

		err, ok := p.(error)
		require.True(t, ok)

		// PanicError.Unwrap exposes the original error to errors.Is/As.
		require.ErrorIs(t, err, sentinel)

		var pe errgroup.PanicError
		require.ErrorAs(t, err, &pe)
		assert.Equal(t, sentinel, pe.Recovered)
	}()

	_ = g.Wait()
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

	defer func() {
		p := recover()
		require.NotNil(t, p)

		// An already-wrapped PanicError is propagated unchanged, not
		// re-wrapped (the original Stack is preserved).
		pe, ok := p.(errgroup.PanicError)
		require.True(t, ok)
		assert.Equal(t, orig, pe)
	}()

	_ = g.Wait()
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

	defer func() {
		p := recover()
		require.NotNil(t, p)

		// An already-wrapped PanicValue is propagated unchanged, not
		// re-wrapped (the original Stack is preserved).
		pv, ok := p.(errgroup.PanicValue)
		require.True(t, ok)
		assert.Equal(t, orig, pv)
	}()

	_ = g.Wait()
}

func Test_PanicValue_String_WithoutStack(t *testing.T) {
	t.Parallel()

	pv := errgroup.PanicValue{Recovered: "oops"}

	assert.Equal(t, "recovered from errgroup.Group: oops", pv.String())
}

func Test_PanicValue_String_WithStack(t *testing.T) {
	t.Parallel()

	pv := errgroup.PanicValue{Recovered: "oops", Stack: []byte("the stack")}

	assert.Equal(t, "recovered from errgroup.Group: oops\nthe stack", pv.String())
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

	defer func() {
		p := recover()
		require.NotNil(t, p)

		pv, ok := p.(errgroup.PanicValue)
		require.True(t, ok)
		assert.Contains(t, pv.Recovered, "panic ")
	}()

	_ = g.Wait()
}

func Test_Group_TryGo_Panic(t *testing.T) {
	t.Parallel()

	var g errgroup.Group

	accepted := g.TryGo(func() error {
		panic("oops from TryGo")
	})

	require.True(t, accepted)

	defer func() {
		p := recover()
		require.NotNil(t, p)

		pv, ok := p.(errgroup.PanicValue)
		require.Truef(t, ok, "expected errgroup.PanicValue, got %T", p)

		assert.Equal(t, "oops from TryGo", pv.Recovered)
		assert.Condition(t, func() (success bool) {
			return len(pv.Stack) > 0
		})
	}()

	_ = g.Wait()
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

	assert.Panics(t, func() {
		_ = g.Wait()
	})
	assert.True(t, finished.Load(), "Wait must not return while goroutines are running")
}

func Test_PanicError_Error_WithoutStack(t *testing.T) {
	t.Parallel()

	pe := errgroup.PanicError{Recovered: errors.New("oops")}

	assert.Equal(t, "recovered from errgroup.Group: oops", pe.Error())
}

func Test_PanicError_Error_WithStack(t *testing.T) {
	t.Parallel()

	pe := errgroup.PanicError{Recovered: errors.New("oops"), Stack: []byte("the stack")}

	assert.Equal(t, "recovered from errgroup.Group: oops\nthe stack", pe.Error())
}
