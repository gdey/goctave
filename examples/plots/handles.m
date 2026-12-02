% Handle graphics: set / get, tick labels, log axes, error bars, stairs,
% stem and area.
figure('Name', 'handles', 'Position', [100 100 720 520]);

subplot(2, 2, 1);
f = logspace(0, 4, 50);
h = loglog(f, 1 ./ sqrt(1 + (f / 100).^2), f, 1 ./ (1 + (f / 100).^2));
set(h(1), 'LineWidth', 2, 'Color', [0.8 0.2 0.2], 'DisplayName', 'first order');
set(h(2), 'LineStyle', '--', 'DisplayName', 'second order');
legend('show', 'location', 'southwest');
grid on
xlabel('frequency [Hz]');
title('loglog with set()');

subplot(2, 2, 2);
x = 1:6;
y = [2.1 2.9 4.2 4.8 6.1 6.8];
errorbar(x, y, 0.2 * x, 0.1 * x, 'ko-');
set(gca, 'xtick', x, 'xticklabel', {'a', 'b', 'c', 'd', 'e', 'f'}, 'ygrid', 'on');
xlim([0.5 6.5]);
title('asymmetric error bars');

subplot(2, 2, 3);
k = 0:12;
stairs(k, cos(k / 2), 'b-', 'LineWidth', 1.5);
hold on
stem(k, sin(k / 2), 'r', 'filled');
hold off
legend('stairs', 'stem', 'location', 'southwest');
title('stairs and stem');

subplot(2, 2, 4);
m = [1 2 1; 2 3 2; 3 3 4; 2 4 5; 1 3 4];
ha = area(m);
set(ha(2), 'FaceColor', [0.9 0.8 0.3]);
legend('a', 'b', 'c', 'location', 'northwest');
title(sprintf('stacked area, limits [%s]', num2str(axis())));
printf("line width of first curve: %g\n", get(h(1), 'linewidth'));
