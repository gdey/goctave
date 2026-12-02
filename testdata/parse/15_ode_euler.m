% Explicit Euler and RK4 integration of a damped oscillator.
omega = 2 * pi;  zeta = 0.1;
rhs = @(t, y) [y(2); -2*zeta*omega*y(2) - omega^2*y(1)];
t0 = 0; t1 = 5; h = 1e-3;
steps = round((t1 - t0) / h);
y_euler = zeros(2, steps + 1);
y_rk4 = y_euler;
y_euler(:, 1) = [1; 0];
y_rk4(:, 1) = [1; 0];
t = t0 + (0:steps) * h;
for n = 1:steps
  y_euler(:, n+1) = y_euler(:, n) + h * rhs(t(n), y_euler(:, n));
  k1 = rhs(t(n), y_rk4(:, n));
  k2 = rhs(t(n) + h/2, y_rk4(:, n) + h/2 * k1);
  k3 = rhs(t(n) + h/2, y_rk4(:, n) + h/2 * k2);
  k4 = rhs(t(n) + h, y_rk4(:, n) + h * k3);
  y_rk4(:, n+1) = y_rk4(:, n) + h/6 * (k1 + 2*k2 + 2*k3 + k4);
end
err = max(abs(y_euler(1, :) - y_rk4(1, :)));
printf('max difference: %.3e\n', err);
energy = 0.5 * (y_rk4(2, :).^2 + omega^2 * y_rk4(1, :).^2);
assert(all(diff(energy) <= 1e-9));
plot(t, y_rk4(1, :), t, y_euler(1, :), '--');
legend rk4 euler
xlabel time
