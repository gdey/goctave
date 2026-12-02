% dynamic programming tables: knapsack, edit distance, LCS, coin change
1;
function [best, T] = knapsack(w, v, cap)
  n = numel(w);
  T = zeros(n + 1, cap + 1);
  for i = 1:n
    for c = 0:cap
      T(i + 1, c + 1) = T(i, c + 1);
      if w(i) <= c
        T(i + 1, c + 1) = max(T(i + 1, c + 1), T(i, c - w(i) + 1) + v(i));
      end
    end
  end
  best = T(end, end);
end
function [d, D] = edit_distance(a, b)
  D = zeros(numel(a) + 1, numel(b) + 1);
  D(:, 1) = 0:numel(a);
  D(1, :) = 0:numel(b);
  for i = 1:numel(a)
    for j = 1:numel(b)
      cost = a(i) != b(j);
      D(i + 1, j + 1) = min([D(i, j + 1) + 1, D(i + 1, j) + 1, D(i, j) + cost]);
    end
  end
  d = D(end, end);
end
function s = lcs(a, b)
  L = zeros(numel(a) + 1, numel(b) + 1);
  for i = 1:numel(a)
    for j = 1:numel(b)
      if a(i) == b(j)
        L(i + 1, j + 1) = L(i, j) + 1;
      else
        L(i + 1, j + 1) = max(L(i, j + 1), L(i + 1, j));
      end
    end
  end
  s = '';
  i = numel(a); j = numel(b);
  while i > 0 && j > 0
    if a(i) == b(j)
      s = [a(i) s];
      i--; j--;
    elseif L(i, j + 1) >= L(i + 1, j)
      i--;
    else
      j--;
    end
  end
end
[best, T] = knapsack([1 3 4 5], [1 4 5 7], 7)
[d, D] = edit_distance('kitten', 'sitting')
d2 = edit_distance('', 'abc')
d3 = edit_distance('same', 'same')
s = lcs('AGGTAB', 'GXTXAYB')
s2 = lcs('abc', 'xyz')
size(s2)
coins = [1 5 10 25];
amount = 30;
ways = zeros(1, amount + 1);
ways(1) = 1;
for c = coins
  for a = c:amount
    ways(a + 1) += ways(a - c + 1);
  end
end
ways_30 = ways(end)
fewest = Inf(1, amount + 1);
fewest(1) = 0;
for a = 1:amount
  for c = coins(coins <= a)
    fewest(a + 1) = min(fewest(a + 1), fewest(a - c + 1) + 1);
  end
end
fewest_30 = fewest(end)
fewest(1:12)
dims = [10 30 5 60];
n = numel(dims) - 1;
M = zeros(n);
for len = 2:n
  for i = 1:n - len + 1
    j = i + len - 1;
    M(i, j) = Inf;
    for k = i:j-1
      cost = M(i, k) + M(k + 1, j) + dims(i) * dims(k + 1) * dims(j + 1);
      M(i, j) = min(M(i, j), cost);
    end
  end
end
M
min_mults = M(1, n)
printf("done\n");
