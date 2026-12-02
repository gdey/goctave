% Least-squares line fit through noisy measurements
randn('seed', 3);
x = linspace(0, 10, 25)';
y_true = 1.8 * x + 4;
y = y_true + 1.5 * randn(size(x));

% Solve the normal equations for [slope; intercept]
A = [x ones(size(x))];
coef = A \ y;
y_fit = A * coef;
residuals = y - y_fit;
r2 = 1 - sum(residuals .^ 2) / sum((y - mean(y)) .^ 2);

printf("Fitted line: y = %.3f * x + %.3f\n", coef(1), coef(2));
printf("True line:   y = 1.800 * x + 4.000\n");
printf("R^2 = %.4f, residual std = %.3f\n", r2, std(residuals));

figure;
plot(x, y, 'bo', 'MarkerSize', 6);
hold on
plot(x, y_fit, 'r-', 'LineWidth', 2);
plot(x, y_true, 'k--');
errorbar(x(1:4:end), y_fit(1:4:end), 1.5 * ones(size(x(1:4:end))), 'g.');
hold off
grid on
title('Linear regression');
xlabel('x');
ylabel('y');
legend('data', 'least-squares fit', 'true line', '\pm 1 \sigma', 'location', 'northwest');
text(0.5, max(y) - 1, sprintf('y = %.2f x + %.2f', coef(1), coef(2)));
