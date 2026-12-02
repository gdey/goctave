% trapezoid, Simpson and Romberg integration tables for known integrals
1;
function s = trap_rule(f, a, b, n)
  x = linspace(a, b, n + 1);
  y = f(x);
  s = (b - a) / n * (sum(y) - (y(1) + y(end)) / 2);
end
function s = simpson_rule(f, a, b, n)
  x = linspace(a, b, n + 1);
  y = f(x);
  s = (b - a) / (3 * n) * (y(1) + y(end) + 4 * sum(y(2:2:end-1)) + 2 * sum(y(3:2:end-2)));
end
f = @(x) x.^2;
exact = 1 / 3;
printf("%4s %12s %12s %12s\n", 'n', 'trapezoid', 'simpson', 'trap error');
for n = [2 4 8 16 32]
  t = trap_rule(f, 0, 1, n);
  s = simpson_rule(f, 0, 1, n);
  printf("%4d %12.8f %12.8f %12.2e\n", n, t, s, abs(t - exact));
end
e4 = abs(trap_rule(f, 0, 1, 4) - exact);
e8 = abs(trap_rule(f, 0, 1, 8) - exact);
ratio = round(e4 / e8)
g = @(x) sin(x);
printf("sin on [0,pi]: %.8f %.8f\n", trap_rule(g, 0, pi, 100), simpson_rule(g, 0, pi, 100));
R = zeros(4);
for i = 1:4
  R(i, 1) = trap_rule(g, 0, pi, 2^(i - 1));
  for j = 2:i
    R(i, j) = R(i, j-1) + (R(i, j-1) - R(i-1, j-1)) / (4^(j - 1) - 1);
  end
end
for i = 1:4
  printf("%.8f ", R(i, 1:i)); printf("\n");
end
romberg_good = abs(R(4, 4) - 2) < 1e-5
h = @(x) exp(-x.^2);
approx = simpson_rule(h, 0, 2, 200);
printf("erf-like integral: %.6f\n", approx);
x = 0:0.5:2;
tz = trapz(x, x.^2)
ctz = cumtrapz(x, x.^2)
linear_exact = trap_rule(@(x) 3 * x + 1, 0, 2, 1) == 8
cubic_exact = abs(simpson_rule(@(x) x.^3, 0, 2, 2) - 4) < 1e-12
mid = sum(f((0.5:1:9.5) / 10)) / 10;
printf("midpoint: %.6f\n", mid);
printf("done\n");
