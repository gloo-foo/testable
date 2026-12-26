// Package assertion compares the result of a command with the expected one, and
// reports each difference as an error of the test.
package assertion

import "slices"

// reporter is what this package needs of a *testing.T.
type reporter interface {
	Helper()
	Errorf(format string, args ...any)
}

// Label names the value that [Equal] compares.
type Label string

// Lines reports an error if the lines differ.
func Lines(t reporter, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("lines:\n  got:  %q\n  want: %q", got, want)
	}
}

// Empty reports an error if there is a line.
func Empty(t reporter, got []string) {
	t.Helper()
	Lines(t, got, nil)
}

// Equal reports an error if the values differ.
func Equal[T comparable](t reporter, got, want T, label Label) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n  got:  %v\n  want: %v", label, got, want)
	}
}

// NoError reports err, if it is one.
func NoError(t reporter, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
