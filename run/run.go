// Package run has the old name of [testable.Input]. The tests of older commands use it,
// and a module needs it to depend on them together with newer ones.
package run

import "github.com/gloo-foo/testable"

// Input is [testable.Input]. Use that name in new code.
type Input = testable.Input
