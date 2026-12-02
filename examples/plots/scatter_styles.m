% Scatter plots: colour data, sizes, filled markers and marker symbols.
n = 60;
t = linspace(0, 4 * pi, n);
x = t .* cos(t);
y = t .* sin(t);

figure;
subplot(1, 2, 1);
scatter(x, y, 10 + 6 * t, t, 'filled');
colormap(gca, 'hot');
colorbar;
axis equal
title('size and colour follow the angle');

subplot(1, 2, 2);
k = 1:3:n;
scatter(x(k), y(k), 50, 'r', 's');
hold on
scatter(-x(k), -y(k), 50, [0 0.5 0], 'filled', 'd');
plot(x, y, 'k:');
hold off
axis equal
grid on
legend('squares', 'filled diamonds', 'spiral');
title('markers');
