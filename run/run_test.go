package run_test

import (
	"testing"

	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"
)

// TestInput pins that a command test with the old name still compiles and runs.
func TestInput(t *testing.T) {
	t.Parallel()

	out, err := testable.Test(patterns.Tap(func([]byte) error { return nil }), run.Input("a\n"))
	if out != "a\n" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
}
