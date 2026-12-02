% Fourier series of a square wave
% f(x) = 4/pi * sum_{k odd} sin(k x) / k
x = linspace(-pi, pi, 800);
target = sign(sin(x));
terms = [1 3 9 25];
styles = {'r-', 'g-', 'b-', 'm-'};

figure;
plot(x, target, 'k--', 'LineWidth', 2);
hold on
labels = {'square wave'};
for n = 1:numel(terms)
  s = zeros(size(x));
  for k = 1:2:(2 * terms(n) - 1)
    s = s + 4 / pi * sin(k * x) / k;
  end
  plot(x, s, styles{n});
  labels{end + 1} = sprintf('%d terms', terms(n));
  err = sqrt(mean((s - target) .^ 2));
  printf("%2d terms: rms error %.4f, overshoot %.4f\n", terms(n), err, max(s) - 1);
end
hold off
grid on
axis([-pi pi -1.5 1.5]);
title('Fourier series approximation of a square wave');
xlabel('x');
ylabel('f(x)');
legend(labels{:});
printf("The overshoot does not vanish: this is the Gibbs phenomenon.\n");
