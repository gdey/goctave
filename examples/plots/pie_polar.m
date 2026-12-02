% Pie chart and polar curves.
figure;
subplot(1, 2, 1);
share = [42 27 18 13];
pie(share, [0 1 0 0], {'rent', 'food', 'transport', 'other'});
title('Monthly budget');

subplot(1, 2, 2);
theta = linspace(0, 2 * pi, 400);
polar(theta, 1 + cos(theta), 'r-');
hold on
polar(theta, abs(sin(2 * theta)), 'b-');
hold off
title('Cardioid and four-leaved rose');
legend('1 + cos \theta', '|sin 2\theta|', 'location', 'southoutside');
