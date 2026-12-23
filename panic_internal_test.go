package errgroup

import "testing"

// White-box test: the public callers always guard recover() != nil, so the
// nil branch of exception is only reachable from here.
func Test_exception_Nil(t *testing.T) {
	t.Parallel()

	if got := exception(nil); got != nil {
		t.Errorf("exception(nil) = %v, want nil", got)
	}
}
