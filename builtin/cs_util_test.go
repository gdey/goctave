package builtin_test

import (
	"context"
	"os"
	"strings"
	"testing"
)

// csRun runs src in a fresh interpreter and returns what it printed,
// followed by the uncaught error (if any) the way Octave prints it.
func csRun(src string) string {
	in, out := newInterp()
	in.SetStderr(out)
	if err := in.EvalString(context.Background(), "test", src); err != nil {
		out.WriteString(err.Error() + "\n")
	}
	return out.String()
}

// csCase is one table entry: a script and its exact expected output.
type csCase struct {
	name, src, want string
}

func csRunCases(t *testing.T, cases []csCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := csRun(tc.src); got != tc.want {
				t.Errorf("script:\n%s\ngot:\n%s\nwant:\n%s", tc.src, got, tc.want)
			}
		})
	}
}

// csErrCase runs code inside try/catch and prints the error message.
func csErrCase(name, code, msg string) csCase {
	return csCase{name, "try\n" + code + "\ndisp('no error');\ncatch err\ndisp(err.message);\nend", msg + "\n"}
}

// TestCsScratch runs the script named by $CS_SCRIPT and logs its output;
// it is a development aid and is skipped by default.
func TestCsScratch(t *testing.T) {
	path := os.Getenv("CS_SCRIPT")
	if path == "" {
		t.Skip("CS_SCRIPT not set")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + strings.TrimRight(csRun(string(src)), "\n"))
}
