package assertion_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gloo-foo/testable/assertion"
)

// spy records the errors of an assertion. Its Errorf fails without Helper, because
// the line of the caller would then be missing in the report.
type spy struct {
	report   string
	isHelper bool
}

func (s *spy) Helper() { s.isHelper = true }

func (s *spy) Errorf(format string, args ...any) {
	if !s.isHelper {
		panic("Errorf before Helper")
	}
	s.report += fmt.Sprintf(format, args...)
}

func TestAssertions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		check func(s *spy)
		name  string
		want  string
	}{
		{name: "lines/equal", check: func(s *spy) { assertion.Lines(s, []string{"a"}, []string{"a"}) }},
		{
			name: "lines/other_line", check: func(s *spy) { assertion.Lines(s, []string{"a", "x"}, []string{"a", "b"}) },
			want: "lines:\n  got:  [\"a\" \"x\"]\n  want: [\"a\" \"b\"]",
		},
		{
			name: "lines/other_count", check: func(s *spy) { assertion.Lines(s, []string{"a"}, []string{"a", ""}) },
			want: "lines:\n  got:  [\"a\"]\n  want: [\"a\" \"\"]",
		},
		{name: "empty/no_lines", check: func(s *spy) { assertion.Empty(s, []string{}) }},
		{
			name: "empty/one_line", check: func(s *spy) { assertion.Empty(s, []string{""}) },
			want: "lines:\n  got:  [\"\"]\n  want: []",
		},
		{name: "equal/same", check: func(s *spy) { assertion.Equal(s, 1, 1, "count") }},
		{
			name: "equal/other", check: func(s *spy) { assertion.Equal(s, 1, 2, "count") },
			want: "count:\n  got:  1\n  want: 2",
		},
		{name: "no_error/nil", check: func(s *spy) { assertion.NoError(s, nil) }},
		{
			name: "no_error/error", check: func(s *spy) { assertion.NoError(s, errors.New("boom")) },
			want: "unexpected error: boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var s spy
			tt.check(&s)
			if s.report != tt.want {
				t.Errorf("got %q, want %q", s.report, tt.want)
			}
		})
	}
}
