% Monte Carlo estimates with fixed seeds.
rand('seed', 42); randn('state', 1);
N = 1e5;
pts = rand(N, 2);
inside = sum(sum(pts.^2, 2) <= 1);
pi_est = 4 * inside / N;
printf('pi ~ %.4f (error %.2e)\n', pi_est, abs(pi_est - pi));

walk = cumsum(2 * (rand(1, 1000) > 0.5) - 1);
max_excursion = max(abs(walk));
returns = sum(walk == 0);

samples = randn(1, N);
mu = mean(samples); sigma = std(samples);
within = mean(abs(samples - mu) < sigma);

trials = 2000; hits = 0;
for t = 1:trials
  hand = randperm(52)(1:5);
  suits = ceil(hand / 13);
  if all(suits == suits(1))
    hits++;
  end
end
p_flush = hits / trials;
boot = zeros(1, 200);
data = randi(10, 1, 50);
for b = 1:numel(boot)
  boot(b) = mean(data(randi(numel(data), 1, numel(data))));
end
ci = quantile(boot, [0.025 0.975]);
hist(boot, 20); title('bootstrap means');
