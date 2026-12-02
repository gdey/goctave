% Monte-Carlo estimate of pi: fraction of random points inside the unit circle
rand('seed', 42);
n = 5000;
x = 2 * rand(1, n) - 1;
y = 2 * rand(1, n) - 1;
inside = x .^ 2 + y .^ 2 <= 1;

estimate = 4 * cumsum(inside) ./ (1:n);
printf("Samples   Estimate   Error\n");
for k = [10 100 1000 5000]
  printf("%7d   %8.5f   %7.5f\n", k, estimate(k), abs(estimate(k) - pi));
end

figure;
subplot(1, 2, 1);
scatter(x(inside), y(inside), 4, 'b');
hold on
scatter(x(!inside), y(!inside), 4, 'r');
theta = linspace(0, 2 * pi, 200);
plot(cos(theta), sin(theta), 'k-', 'LineWidth', 2);
hold off
axis equal
title(sprintf('%d random points', n));

subplot(1, 2, 2);
semilogx(1:n, estimate, 'b-');
hold on
semilogx([1 n], [pi pi], 'r--');
hold off
grid on
xlabel('number of samples');
ylabel('estimate of \pi');
legend('estimate', '\pi');
title('Convergence');
