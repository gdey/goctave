% Bar charts and histograms: grouped, stacked, horizontal, normalised.
sales = [12 18 9; 15 14 11; 19 12 14; 22 10 17];
quarters = {'Q1', 'Q2', 'Q3', 'Q4'};

figure;
subplot(2, 2, 1);
bar(sales);
set(gca, 'xtick', 1:4, 'xticklabel', quarters);
title('Grouped');
legend('north', 'south', 'west', 'location', 'northwest');

subplot(2, 2, 2);
bar(sales, 'stacked');
set(gca, 'xtick', 1:4, 'xticklabel', quarters);
title('Stacked');

subplot(2, 2, 3);
h = barh(sum(sales, 2), 0.5, 'FaceColor', [0.2 0.6 0.5]);
set(gca, 'ytick', 1:4, 'yticklabel', quarters);
title('Horizontal totals');
xlabel('units');

subplot(2, 2, 4);
data = [3.1 3.4 3.6 3.9 4.0 4.1 4.1 4.3 4.4 4.6 4.6 4.7 4.9 5.0 5.2 5.3 5.6 5.9 6.3 6.8];
[nn, xx] = hist(data, 6, 1);
bar(xx, nn, 1, 'FaceColor', [0.85 0.55 0.2]);
title('Normalised histogram');
xlabel('value');
ylabel('fraction');
printf("histogram fractions sum to %.2f\n", sum(nn));
