package interp_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/gdey/goctave/parser"
	"github.com/gdey/goctave/value"
)

// Variables created at run time (eval, assignin, scripts) and cleared ones
// must behave exactly as before slots: undefined after clear, visible to
// exist/who, and functions sharing a parsed file across interpreters must
// not see each other's slots.
func TestSlotsDynamicNames(t *testing.T) {
	src := `
function r = f(x)
  eval('y = x * 2;');
  r = y + exist('y') + exist('zz');
  clear y
  r = r + exist('y');
end
function g()
  assignin('caller', 'fromg', 7);
end
a = f(3)
g();
fromg
b = 1; clear b; exist('b')
global G; G = 5;
function h()
  global G
  G = G + 1;
end
h(); h(); G
k = @(t) t + a;
k(1)
`
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "slots", "1;\n"+src); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"a = 7", "fromg = 7", "ans = 0", "G = 7", "ans = 8"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in output:\n%s", want, out.String())
		}
	}
}

func TestSlotsRecursion(t *testing.T) {
	src := `
function r = fib(n)
  if n < 2
    r = n;
  else
    a = fib(n-1); b = fib(n-2);
    r = a + b;
  end
end
fib(15)
`
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "fib", "1;\n"+src); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ans = 610") {
		t.Fatalf("got %s", out.String())
	}
}

// One parsed AST evaluated concurrently by several interpreters.
func TestSlotsSharedASTConcurrent(t *testing.T) {
	file, errs := parser.Parse("shared", []byte(`1;
function r = acc(n)
  r = 0;
  for i = 1:n
    t = i * 2;
    r = r + t;
  end
end
x = acc(100);
`))
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			in, _ := newInterp()
			for k := 0; k < 20; k++ {
				if err := in.EvalFile(context.Background(), file); err != nil {
					t.Error(err)
					return
				}
				v, ok := in.GetVar("x")
				if a, isArr := v.(*value.Array); !ok || !isArr || a.Float(0) != 10100 {
					t.Errorf("x = %#v", v)
					return
				}
			}
		}()
	}
	wg.Wait()
}
