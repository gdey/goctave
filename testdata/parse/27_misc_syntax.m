% Assorted corner cases of the grammar.
s.end = 1; s.if = 2; s.for = s.end + s.if;
t = s.('end');
x = 1:10;
last = x(end); mid = x(end/2); tail = x(end-2:end);
y = x(x > 3 & x < 8 | x == 10);
c = {x, {x, 'q'}};
deep = c{2}{1}(end);
z = [x(1) x(end)]';
e = [];
e(end+1).name = 'first';
q = {}; q{end+1} = 1; q(end+1) = {2};
f = @() x(end);
g = @(varargin) numel(varargin);
n = g(x(:)');
a.b(2).c{3} = 'deep';
[a.b(1).c{1:2}] = deal(0);
[mn, imn] = min(x); [~, imx] = max(x); [q1, ~, q3] = deal(1, 2, 3);
if ~isempty(x) && x(1) == 1 || false, r = "yes"; else r = 'no'; end
v = x'; vv = x''; vt = x.'; str = 'x'''; both = [x' x'];
w = 3; w += 2; w -= 1; w *= 4; w /= 2; w ^= 2;
flag = true; flag |= false; flag &= true;
k = 0; k++; k--; ++k; --k;
p = 2^-2; pp = -2^2; ppp = 2^3^2; neg = - -1; nn = !~1;
rng = 1:2:9; rr = (1:3)(2); emp = zeros(0, 3);
m = [1, 2
     3, 4];
while ((k += 1) < 3) end
A = eye(2)(1, :);
b = "double ""quoted"" string"; b2 = 'single ''quoted'' string';
val = ifelse_like(true, 1, 2);
function r = ifelse_like(c, a, b)
  if c, r = a; else, r = b; end
end
