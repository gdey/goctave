1;
% trapezoid rule versus Simpson's rule
function r = trapezoid(f, a, b, n)
  x = linspace(a, b, n + 1);
  y = f(x);
  h = (b - a) / n;
  r = h * (sum(y) - (y(1) + y(end)) / 2);
end
function r = simpson(f, a, b, n)
  x = linspace(a, b, n + 1);
  y = f(x);
  h = (b - a) / n;
  r = h / 3 * (y(1) + y(end) + 4 * sum(y(2:2:end - 1)) + 2 * sum(y(3:2:end - 2)));
end
exact = e - 1;
printf("%4s %12s %12s %10s %10s\n", "n", "trapezoid", "simpson", "err T", "err S");
for n = [2 4 8 16]
  t = trapezoid(@exp, 0, 1, n);
  s = simpson(@exp, 0, 1, n);
  printf("%4d %12.8f %12.8f %10.2e %10.2e\n", n, t, s, abs(t - exact), abs(s - exact));
end
t = trapezoid(@(x) x .^ 2, 0, 3, 6);
s = simpson(@(x) x .^ 2, 0, 3, 6);
printf("%.4f %.4f\n", t, s);
printf("%.6f\n", simpson(@sin, 0, pi, 20));
printf("%d\n", abs(trapezoid(@(x) 2 * x + 1, 0, 4, 3) - 20) < 1e-12);
