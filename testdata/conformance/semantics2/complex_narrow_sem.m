% complex results narrowing to real, comparisons and ordering
a = (1 + 2i) * (1 - 2i)
b = isreal((1 + 2i) * (1 - 2i))
c = 1i^2
d = isreal(1i^2)
f = complex(1, 0)
g = isreal(complex(1, 0))
h = complex(1, 0) + 0
k = isreal(complex(1, 0) + 0)
m = sqrt(-4)
n = (-8)^(1/3)
p = abs(3 + 4i)
q = angle(1i) * 2 / pi
r = real(1)
s = class(real(1))
t = [1+2i 3] - [2i 0]
u = isreal([1+2i 3] - [2i 0])
v = (1 + 2i) > (1 + 1i)
w = (1 + 2i) == (1 + 2i)
x = (2 + 0i) > 1i
y = sort([1+1i, 1-1i, -2, 0.5])
z = 1i * 1i
a2 = (1 + 1i)'
b2 = (1 + 1i).'
c2 = conj(1 + 1i) == (1 + 1i)'
d2 = [1+1i 2]'
f2 = [1+1i 2].'
g2 = exp(1i * pi) + 1 == 0
h2 = abs(exp(1i * pi) + 1) < 1e-15
k2 = real(exp(1i * pi))
m2 = isreal(sqrt(4))
n2 = isreal(sqrt(-4))
p2 = isreal(sqrt(-4)^2)
q2 = sqrt(-4)^2
r2 = 2i / 1i
s2 = isreal(2i / 1i)
t2 = max([1+1i, 2])
u2 = 1i < 2
v2 = 3 + 0i
w2 = isreal(3 + 0i)
x2 = z = complex(3, 0);
y2 = isreal(z)
z2 = z(1)
a3 = isreal(z(1))
b3 = [z z]
c3 = isreal([z z])
try, if 1i, disp('1i true'); else, disp('1i false'); end, catch err, disp(err.message); end
try, if 1 + 0i, disp('1+0i true'); end, catch err, disp(err.message); end
try, if complex(0, 0), disp('true'); else, disp('complex zero false'); end, catch err, disp(err.message); end
try, while 1i, disp('while 1i entered'); break; end, catch err, disp(err.message); end
try, d3 = 1i && true, catch err, disp(err.message); end
try, f3 = !1i, catch err, disp(err.message); end
try, g3 = any(1i), catch err, disp(err.message); end
try, h3 = (1:3)(1 + 0i), catch err, disp(err.message); end
try, k3 = zeros(2)(complex(1, 0)), catch err, disp(err.message); end
try, m3 = 1:3i, catch err, disp(err.message); end
try, n3 = isreal(complex(1:3, 0)(2)), catch err, disp(err.message); end
try, p3 = round(2.5 + 2.5i), catch err, disp(err.message); end
try, q3 = mod(5 + 3i, 2), catch err, disp(err.message); end
try, r3 = (1 + 2i) < 5, catch err, disp(err.message); end
try, s3 = min([3+4i, 5]), catch err, disp(err.message); end
printf("done\n");
