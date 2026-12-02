% Dijkstra and Floyd-Warshall on a weighted graph with Inf for no edge
1;
function [dist, prev] = dijkstra(W, src)
  n = rows(W);
  dist = Inf(1, n);
  prev = zeros(1, n);
  done = false(1, n);
  dist(src) = 0;
  for iter = 1:n
    cand = dist;
    cand(done) = Inf;
    [best, u] = min(cand);
    if isinf(best), break; end
    done(u) = true;
    for v = find(isfinite(W(u, :)) & !done)
      alt = dist(u) + W(u, v);
      if alt < dist(v)
        dist(v) = alt;
        prev(v) = u;
      end
    end
  end
end
function p = path_to(prev, t)
  p = t;
  while prev(p(1)) != 0
    p = [prev(p(1)), p];
  end
end
W = Inf(6);
W(1, 2) = 7; W(1, 3) = 9; W(1, 6) = 14;
W(2, 3) = 10; W(2, 4) = 15;
W(3, 4) = 11; W(3, 6) = 2;
W(4, 5) = 6; W(5, 6) = 9;
W = min(W, W');
W(logical(eye(6))) = 0;
W
[dist, prev] = dijkstra(W, 1)
p15 = path_to(prev, 5)
p14 = path_to(prev, 4)
D = W;
for k = 1:6
  D = min(D, D(:, k) + D(k, :));
end
D
isequal(D(1, :), dist)
issymmetric(D)
diameter = max(D(:))
[r, c] = find(D == diameter);
far_pairs = [r c]
W2 = Inf(4);
W2(1, 2) = 1; W2(2, 3) = 2;
W2(logical(eye(4))) = 0;
[d2, pv2] = dijkstra(W2, 1)
unreachable = find(isinf(d2))
D2 = W2;
for k = 1:4
  D2 = min(D2, D2(:, k) + D2(k, :));
end
D2
any(isnan(D2(:)))
ecc = max(D, [], 2)'
center = find(ecc == min(ecc))
printf("done\n");
