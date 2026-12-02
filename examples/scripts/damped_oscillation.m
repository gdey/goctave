% Damped oscillation: x(t) = A * exp(-g*t) * cos(w*t)
% Shows the signal, its exponential envelope and the peak decay.
t = linspace(0, 10, 500);
A = 1.0;        % initial amplitude
g = 0.35;       % damping coefficient
w = 2 * pi;     % angular frequency (1 Hz)

x = A * exp(-g * t) .* cos(w * t);
envelope = A * exp(-g * t);

figure;
plot(t, x, 'b-', 'LineWidth', 1.5);
hold on
plot(t, envelope, 'r--', t, -envelope, 'r--');
hold off
grid on
title('Damped oscillation');
xlabel('time [s]');
ylabel('displacement');
legend('x(t)', 'envelope');

% Report amplitude at the start of each period
printf("Period  Amplitude\n");
for k = 0:5
  printf("%6d  %9.4f\n", k, A * exp(-g * k));
end
half_life = log(2) / g;
printf("Amplitude half-life: %.3f s\n", half_life);
printf("Quality factor Q:    %.2f\n", w / (2 * g));
