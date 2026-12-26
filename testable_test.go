package testable_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/framework/patterns"

	"github.com/gloo-foo/testable"
)

func TestFailure(t *testing.T) {
	t.Parallel()

	err := errors.New("boom")
	if out, got := testable.Test(patterns.Fail[[]byte](err), "x"); out != "" || !errors.Is(got, err) {
		t.Errorf("Test: got %q, %v", out, got)
	}
	if lines, got := testable.TestLines(patterns.Fail[[]byte](err), "x"); lines != nil || !errors.Is(got, err) {
		t.Errorf("TestLines: got %q, %v", lines, got)
	}
}
