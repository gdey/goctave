% One-dimensional heat diffusion solved with explicit finite differences
n = 51;                     % grid points
L = 1;                      % rod length
x = linspace(0, L, n);
dx = x(2) - x(1);
alpha = 0.01;               % thermal diffusivity
dt = 0.4 * dx^2 / alpha;    % stable time step (factor < 0.5)
u = zeros(1, n);
u(x > 0.4 & x < 0.6) = 100; % hot region in the middle

snapshots = [0 50 200 800];
styles = {'k-', 'r-', 'm-', 'b-'};
figure;
subplot(2, 1, 1);
hold on
step = 0;
history = [];
for s = 1:numel(snapshots)
  while step < snapshots(s)
    u(2:end - 1) = u(2:end - 1) + alpha * dt / dx^2 * (u(3:end) - 2 * u(2:end - 1) + u(1:end - 2));
    step++;
  end
  plot(x, u, styles{s});
  history = [history; u];
  printf("step %4d (t = %6.2f s): peak %6.2f, mean %5.2f\n", step, step * dt, max(u), mean(u));
end
hold off
grid on
title('Temperature profiles');
xlabel('position along rod');
ylabel('temperature');
legend('t_0', 't_1', 't_2', 't_3');

subplot(2, 1, 2);
stairs(x, history(1, :), 'k-');
hold on
area(x, history(end, :));
stem(x(1:5:end), history(3, 1:5:end), 'm');
hold off
title('Initial profile (stairs), sampled (stem) and final (area)');
xlabel('position along rod');
