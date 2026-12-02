% Anonymous functions and handles.
sq = @(x) x.^2;
add = @(a, b) a + b;
compose = @(f, g) @(x) f(g(x));
inc_then_sq = compose(sq, @(x) x + 1);
r = inc_then_sq(3);
const = @() 42;
ignore = @(~, y) y;
vals = cellfun(@(c) numel(c), {'a', 'bb', 'ccc'});
sorted = sort(arrayfun(@(k) mod(k * 7, 5), 1:10));
h = @sin;
g = @plus;
table = {@sin, @cos, @(t) tan(t) + 1};
out = zeros(1, numel(table));
for i = 1:numel(table)
  out(i) = table{i}(pi / 4);
end
pick = @(m, varargin) m(varargin{:});
corner = pick(magic(4), end, 1);
fn_with_cell = @(c) c{end}(1);
cond = @(x) (x > 0) * 1 + (x <= 0) * -1;
integrand = @(x) exp(-x.^2) .* (x >= 0);
area = quad(integrand, 0, 3);
is_even = @(n) ~mod(n, 2);
evens = find(arrayfun(is_even, 1:10));
name = func2str(sq); back = str2func('@(z) z + 1');
apply_twice = @(f, x) f(f(x));
y = apply_twice(@(v) [v v], 1);
logical_fn = @(a, b) a && b || !a;
range_fn = @(n) 1:n;
m = (@(x) x * 2)(21);
