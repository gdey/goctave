% logical values in arithmetic and indexing-assignment growth
a = true + true
b = class(true + true)
c = true * false
d = class(true * false)
f = -true
g = class(-true)
h = true / 2
k = true & 3
m = class(true & 3)
n = !zeros(2)
p = ![]
q = size(![])
r = !zeros(0, 3)
s = xor([1 0], [1 1])
t = any([])
u = all([])
v = any(zeros(0, 3))
w = all(zeros(0, 3))
x = class(any([]))
y = [true 2]
z = class([true 2])
b2 = class([true 'a'])
c2 = [true int8(5)]
d2 = class([true int8(5)])
f2 = true:3
g2 = class(true:3)
h2 = sum([true true true])
k2 = class(sum([true true true]))
m2 = cumsum([true false true])
n2 = true(2) * true(2)
p2 = class(true(2) * true(2))
q2 = true .^ 2
r2 = class(true .^ 2)
s2 = ~true + 1
t2 = !true + 1
v2 = abs(true)
w2 = class(abs(true))
x2 = max(true, false)
y2 = class(max(true, false))
z2 = double(true) + 0.5
L = [true false];
L(4) = true
class(L)
L(2) = 5
class(L)
M = [true false];
M(2) = 0
class(M)
N = [1 2 3 4];
N(logical([1 0 0 1])) = []
N(logical([1 0])) = 9
N(logical([0 0 1])) = 7
P = true(2);
P(1, 1) = false
P(3, 3) = true
class(P)
try, Q = [1 2 3]; Q(logical([1 1 1 1])) = 5, catch err, disp(err.message); end
try, Q = [1 2 3]; Q(true(2, 2)) = 0, catch err, disp(err.message); end
try, R = true; R(2) = 'a'; class(R), catch err, disp(err.message); end
try, S = true; S += 1; class(S), catch err, disp(err.message); end
try, T = true; T(1) = 2; class(T), T, catch err, disp(err.message); end
try, U = true & [1 0; 0 1], catch err, disp(err.message); end
try, V = true | [], catch err, disp(err.message); end
try, W = xor(true, []), catch err, disp(err.message); end
try, X = true == 'a', catch err, disp(err.message); end
try, Y = true < 2, catch err, disp(err.message); end
try, Z = !!'a', catch err, disp(err.message); end
printf("done\n");
