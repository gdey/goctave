% Random walks: sample paths and the distribution of end points
randn('seed', 7);
n_steps = 400;
n_walks = 500;
steps = randn(n_walks, n_steps);
paths = cumsum(steps, 2);
final = paths(:, end);

figure;
subplot(2, 1, 1);
plot(1:n_steps, paths(1:5, :));
hold on
plot(1:n_steps, sqrt(1:n_steps), 'k--', 1:n_steps, -sqrt(1:n_steps), 'k--');
hold off
grid on
title('Five sample random walks');
xlabel('step');
ylabel('position');

subplot(2, 1, 2);
hist(final, 25);
title('Distribution of end positions');
xlabel('final position');
ylabel('count');

printf("Walks: %d, steps per walk: %d\n", n_walks, n_steps);
printf("Mean end position:  %8.3f (expected 0)\n", mean(final));
printf("Std of end position:%8.3f (expected %.3f)\n", std(final), sqrt(n_steps));
printf("Farthest excursion: %8.3f\n", max(abs(paths(:))));
