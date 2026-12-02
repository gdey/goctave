% classical RK4 for y' = -2y + t, compared with the exact solution
1;
function [t, y] = rk4(f, t0, y0, h, nsteps)
  t = zeros(1, nsteps + 1);
  y = zeros(numel(y0), nsteps + 1);
  t(1) = t0;
  y(:, 1) = y0;
  for k = 1:nsteps
    k1 = f(t(k), y(:, k));
    k2 = f(t(k) + h / 2, y(:, k) + h / 2 * k1);
    k3 = f(t(k) + h / 2, y(:, k) + h / 2 * k2);
    k4 = f(t(k) + h, y(:, k) + h * k3);
    y(:, k + 1) = y(:, k) + h / 6 * (k1 + 2 * k2 + 2 * k3 + k4);
    t(k + 1) = t(k) + h;
  end
end
f = @(t, y) -2 * y + t;
exact = @(t) t / 2 - 1 / 4 + 5 / 4 * exp(-2 * t);
[t, y] = rk4(f, 0, 1, 0.1, 20);
printf("%5s %10s %10s %10s\n", 't', 'rk4', 'exact', 'error');
for k = [1 6 11 16 21]
  printf("%5.2f %10.6f %10.6f %10.2e\n", t(k), y(k), exact(t(k)), abs(y(k) - exact(t(k))));
end
max_err_small = max(abs(y - exact(t))) < 1e-4
ye = 1;
for k = 1:20
  ye = ye + 0.1 * f((k - 1) * 0.1, ye);
end
printf("euler at t=2: %.6f  rk4: %.6f  exact: %.6f\n", ye, y(end), exact(2));
rk4_better = abs(y(end) - exact(2)) < abs(ye - exact(2))
osc = @(t, u) [u(2); -u(1)];
[t2, u] = rk4(osc, 0, [1; 0], pi / 50, 100);
size(u)
printf("after one period: %.6f %.6f\n", u(1, end), u(2, end));
energy = u(1, :).^2 + u(2, :).^2;
energy_drift_small = max(abs(energy - 1)) < 1e-6
quarter = round(u(:, 26)' * 1e4) / 1e4 + 0
[~, y_half] = rk4(f, 0, 1, 0.05, 40);
order_estimate = round(log2(abs(y(end) - exact(2)) / abs(y_half(end) - exact(2))))
printf("done\n");
