% Newton, bisection and secant root finding with iteration tables
f = @(x) x.^3 - 2 * x - 5;
df = @(x) 3 * x.^2 - 2;
printf("Newton:\n");
x = 2;
for it = 1:6
  x_new = x - f(x) / df(x);
  printf("%d %.10f %.3e\n", it, x_new, abs(x_new - x));
  if abs(x_new - x) < 1e-12, break; end
  x = x_new;
end
newton_root = x_new;
printf("Bisection:\n");
a = 2; b = 3; it = 0;
while b - a > 1e-6
  it++;
  m = (a + b) / 2;
  if sign(f(m)) == sign(f(a))
    a = m;
  else
    b = m;
  end
  if it <= 5
    printf("%d [%.6f, %.6f]\n", it, a, b);
  end
end
bisect_iters = it
bisect_root = (a + b) / 2;
printf("Secant:\n");
x0 = 2; x1 = 3;
for it = 1:20
  x2 = x1 - f(x1) * (x1 - x0) / (f(x1) - f(x0));
  printf("%d %.8f\n", it, x2);
  if abs(x2 - x1) < 1e-10, break; end
  x0 = x1; x1 = x2;
end
secant_iters = it
printf("roots: %.6f %.6f %.6f\n", newton_root, bisect_root, x2);
agree = abs(newton_root - x2) < 1e-8
close_enough = abs(newton_root - bisect_root) < 1e-6
g = @(x) cos(x) - x;
x = 1;
for it = 1:100
  xn = cos(x);
  if abs(xn - x) < 1e-10, break; end
  x = xn;
end
printf("fixed point %.8f after %d iterations\n", xn, it);
residual_small = abs(g(xn)) < 1e-9
sq = 10;
for it = 1:6
  sq = (sq + 2 / sq) / 2;
end
printf("sqrt(2) by Heron: %.12f\n", sq);
sq == sqrt(2)
printf("done\n");
