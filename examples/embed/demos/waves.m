% Built-in demo: output interleaved with two figures
t = linspace(0, 2*pi, 200);
printf("Plotting %d samples per curve\n", numel(t));

plot(t, sin(t), 'b-', t, cos(t), 'r--', 'LineWidth', 1.5);
title('Sine and cosine');
xlabel('t [rad]');
legend('sin(t)', 'cos(t)');
grid on

printf("max |sin - cos| = %.4f\n", max(abs(sin(t) - cos(t))));

figure;
bar([3 5 2 7 4]);
title('A bar chart');
disp('done');
