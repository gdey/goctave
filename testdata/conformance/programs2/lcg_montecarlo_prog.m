% deterministic pseudo-random numbers from a hand-rolled LCG
1;
function [state, u] = lcg_next(state)
  state = mod(16807 * state, 2147483647);
  u = state / 2147483647;
end
state = 42;
vals = zeros(1, 5);
for k = 1:5
  [state, vals(k)] = lcg_next(state);
end
printf("%.6f ", vals); printf("\n");
state
state = 1;
inside = 0;
n = 2000;
for k = 1:n
  [state, x] = lcg_next(state);
  [state, y] = lcg_next(state);
  inside += x * x + y * y <= 1;
end
inside
pi_est = 4 * inside / n;
printf("pi estimate %.4f\n", pi_est);
reasonable = abs(pi_est - pi) < 0.2
state = 7;
pos = 0; maxpos = 0; minpos = 0; returns = 0;
for k = 1:500
  [state, u] = lcg_next(state);
  pos += 2 * (u < 0.5) - 1;
  maxpos = max(maxpos, pos);
  minpos = min(minpos, pos);
  returns += pos == 0;
end
walk = [pos maxpos minpos returns]
state = 99;
deck = 1:10;
for k = numel(deck):-1:2
  [state, u] = lcg_next(state);
  j = floor(u * k) + 1;
  deck([k j]) = deck([j k]);
end
deck
is_perm = isequal(sort(deck), 1:10)
state = 5;
counts = zeros(1, 6);
for k = 1:600
  [state, u] = lcg_next(state);
  face = floor(u * 6) + 1;
  counts(face) += 1;
end
counts
sum(counts)
chi2 = sum((counts - 100).^2 / 100);
printf("chi-square %.3f\n", chi2);
state = 3;
sample = zeros(1, 1000);
for k = 1:1000
  [state, sample(k)] = lcg_next(state);
end
printf("mean %.4f var %.4f\n", mean(sample), var(sample));
in_unit = all(sample >= 0 & sample < 1)
exact_integer_state = state == floor(state)
printf("done\n");
