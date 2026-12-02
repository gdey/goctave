% closures, recursion through handles, handles to command-line functions
1;
function r = fh_fact(n)
  if n <= 1
    r = 1;
  else
    r = n * fh_fact(n - 1);
  end
end
function r = fh_apply(f, varargin)
  r = f(varargin{:});
end
function f = fh_make_adder(n)
  f = @(x) x + n;
end
function f = fh_make_counter()
  count = 0;
  f = @() count + 1;
end
h = @fh_fact;
h(5)
fh_apply(@fh_fact, 4)
fh_apply(@plus, 1, 2)
fh_apply(@(a, b) a * b, 3, 4)
add5 = fh_make_adder(5);
add5(1)
fs = cell(1, 3);
for k = 1:3
  fs{k} = @() k * 10;
end
fs{1}(), fs{2}(), fs{3}()
k = 99;
fs{1}()
cnt = fh_make_counter();
cnt(), cnt()
fib = @(f, n) (n <= 1) * n + (n > 1) * (n > 1 && f(f, n - 1) + f(f, n - 2));
try, fib(fib, 1), catch err, disp(err.message); end
compose = @(f, g) @(x) f(g(x));
inc = @(x) x + 1;
dbl = @(x) x * 2;
compose(inc, dbl)(5)
compose(dbl, inc)(5)
feval(@fh_fact, 3)
feval('fh_fact', 3)
feval(h, 3)
nargin(h)
nargout(h)
nargin(inc)
try, nargout(inc), catch err, disp(err.message); end
func2str(h)
func2str(add5)
is_function_handle(h)
g = @sin;
g(0)
a = 2;
f1 = @(x) a * x;
a = 3;
f1(1)
f2 = @() a;
clear a
f2()
printf("done\n");
