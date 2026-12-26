// Package testable runs a gloo command in a test: a text goes in, and the output
// comes back. The command runs as [github.com/gloo-foo/fn] runs it in a program.
package testable

import (
	"github.com/gloo-foo/fn"
	gloo "github.com/gloo-foo/framework"
)

// Input is the text that a command reads.
type Input string

// Test returns the output of cmd, with a newline after each line. If cmd fails, it
// returns only the error.
func Test(cmd gloo.Command[[]byte, []byte], input Input) (string, error) {
	return fn.Of(cmd).String(string(input))
}

// TestLines returns the lines of the output of cmd, without their newlines. If cmd
// fails, it returns only the error.
func TestLines(cmd gloo.Command[[]byte, []byte], input Input) ([]string, error) {
	return fn.Of(cmd).Lines([]byte(input))
}
