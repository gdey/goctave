% root finding written in Octave
x = 1;
for k = 1:6
  x = (x + 2 / x) / 2;
  printf("%d %.10f\n", k, x);
end
f = @(x) x^3 - x - 2;
a = 1; b = 2; n = 0;
while b - a > 1e-6
  m = (a + b) / 2;
  n++;
  if f(a) * f(m) <= 0
    b = m;
  else
    a = m;
  end
end
printf("%d %.4f\n", n, (a + b) / 2);
v = 2;
for k = 1:8
  v = v - (v^3 - 10) / (3 * v^2);
end
printf("%.8f\n", v);
c = 1;
for k = 1:100
  c = cos(c);
end
printf("%.4f\n", c);
g = @(x) x^2 - 2;
dg = @(x) 2 * x;
xn = 1; iters = 0;
while abs(g(xn)) > 1e-12 && iters < 50
  xn = xn - g(xn) / dg(xn);
  iters++;
end
printf("%d %d\n", iters < 10, abs(xn - sqrt(2)) < 1e-10);
