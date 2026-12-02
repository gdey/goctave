% Population growth models: exponential versus logistic
t = 0:0.5:40;
p0 = 10;        % initial population
r = 0.25;       % growth rate
K = 5000;       % carrying capacity

p_exp = p0 * exp(r * t);
p_log = K ./ (1 + (K - p0) / p0 * exp(-r * t));

figure;
semilogy(t, p_exp, 'r-', t, p_log, 'b-', 'LineWidth', 1.5);
hold on
semilogy(t, K * ones(size(t)), 'k--');
hold off
grid on
title('Exponential and logistic growth');
xlabel('time [years]');
ylabel('population (log scale)');
legend('exponential', 'logistic', 'carrying capacity', 'location', 'southeast');

printf("%6s %14s %12s\n", "year", "exponential", "logistic");
for year = 0:10:40
  i = find(t == year);
  printf("%6d %14.1f %12.1f\n", year, p_exp(i), p_log(i));
end
t_half = log((K - p0) / p0) / r;
printf("Logistic model reaches K/2 after %.2f years\n", t_half);
printf("Doubling time of the exponential model: %.2f years\n", log(2) / r);
