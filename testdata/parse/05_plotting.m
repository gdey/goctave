% Plotting script using command syntax liberally.
close all
clear x y
graphics_toolkit gnuplot
x = linspace(0, 2*pi, 200);
y = sin(x);
figure 1
plot(x, y, 'b-', 'LineWidth', 2);
hold on
plot(x, cos(x), 'r--');
plot(x, y.^2, 'g:', x, -y.^2, 'k-.');
hold off
grid on
axis tight
axis([0 2*pi -1.5 1.5]);
xlabel('angle (rad)'); ylabel('value');
title('Trigonometric functions');
legend('sin', 'cos', 'sin^2', '-sin^2', 'Location', 'southwest');
print -dpng -r150 'trig plot.png'

figure
subplot(2, 1, 1)
bar([3 1 4 1 5 9 2 6]);
title 'Digits of pi'
subplot(2, 1, 2)
hist(randn(1, 1000), 30);
colormap gray
format long
pi
format short
more off
warning off all
pkg load statistics
