% Projectile trajectories for several launch angles (no air resistance)
g = 9.81;       % gravity [m/s^2]
v0 = 30;        % launch speed [m/s]
angles = [15 30 45 60 75];
colors = {'r-', 'g-', 'b-', 'm-', 'c-'};

figure;
hold on
labels = cell(1, numel(angles));
printf("angle  flight time  range    peak height\n");
for k = 1:numel(angles)
  theta = angles(k) * pi / 180;
  t_flight = 2 * v0 * sin(theta) / g;
  t = linspace(0, t_flight, 100);
  x = v0 * cos(theta) * t;
  y = v0 * sin(theta) * t - 0.5 * g * t .^ 2;
  plot(x, y, colors{k}, 'LineWidth', 1.5);
  labels{k} = sprintf('%d deg', angles(k));
  printf("%5d  %9.2f s  %6.1f m  %8.1f m\n", angles(k), t_flight, x(end), max(y));
end
hold off
grid on
axis([0 100 0 50]);
title('Projectile motion at 30 m/s');
xlabel('distance [m]');
ylabel('height [m]');
legend(labels{:});
printf("Maximum range %.1f m is reached at 45 degrees\n", v0^2 / g);
