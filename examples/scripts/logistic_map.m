% Bifurcation diagram of the logistic map x -> r * x * (1 - x)
r_values = linspace(2.5, 4, 300);
n_transient = 200;   % iterations discarded
n_keep = 60;         % iterations plotted per r

R = zeros(numel(r_values), n_keep);
X = zeros(numel(r_values), n_keep);
for i = 1:numel(r_values)
  r = r_values(i);
  x = 0.5;
  for k = 1:n_transient
    x = r * x * (1 - x);
  end
  for k = 1:n_keep
    x = r * x * (1 - x);
    X(i, k) = x;
  end
  R(i, :) = r;
end

figure;
plot(R(:), X(:), 'k.', 'MarkerSize', 1);
xlabel('growth rate r');
ylabel('long-term population x');
title('Logistic map bifurcation diagram');
axis([2.5 4 0 1]);
grid on

% Count distinct attractor values for a few growth rates
for r = [2.8 3.2 3.5 3.9]
  [~, i] = min(abs(r_values - r));
  distinct = numel(unique(round(X(i, :) * 1e4)));
  printf("r = %.2f: %d distinct long-term value(s)\n", r_values(i), distinct);
end
