package interp_test

import (
	"context"
	"strings"
	"testing"
)

// Reused call frames start empty: nothing of an earlier call (variables,
// global or persistent links, nargin) leaks into the next.
func TestFrameReuseIsolation(t *testing.T) {
	in, out := newInterp()
	src := `1;
function r = setter(x)
  if nargin > 0, secret = x; end
  r = nargin;
end
function r = reader()
  r = exist('secret');
end
function r = g()
  global G
  G = G + 1;
  r = G;
end
function r = plain()
  r = exist('G');
end
function r = count()
  persistent n
  if isempty(n), n = 0; end
  n = n + 1;
  r = n;
end
function r = fact(n)
  if n <= 1, r = 1; else r = n * fact(n - 1); end
end
global G
G = 0;
a = setter(5);
b = reader();
c = g(); c = g();
d = plain();
e = count(); e = count(); e = count();
f = fact(10);
h = setter();
`
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatalf("%v (output %q)", err, out.String())
	}
	for _, cond := range []string{"a == 1", "b == 0", "c == 2", "d == 0", "e == 3", "f == 3628800", "h == 0"} {
		if !holds(t, in, cond) {
			t.Errorf("check failed: %s", cond)
		}
	}
	// An error inside a call releases its frame too; the next call is clean.
	err := in.EvalString(context.Background(), "t", "1;\nfunction r = boom()\n  junk = 1;\n  error('x:y', 'boom');\nend\nfunction r = clean()\n  r = exist('junk');\nend\ntry, boom(); catch, end\nk = clean();")
	if err != nil && !strings.Contains(err.Error(), "boom") {
		t.Fatal(err)
	}
	if !holds(t, in, "k == 0") {
		t.Errorf("a variable of a failed call leaked into the next call")
	}
}
