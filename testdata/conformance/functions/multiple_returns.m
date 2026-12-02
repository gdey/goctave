1;
% functions with several return values
function [s, p] = sum_prod(a, b)
  s = a + b;
  p = a * b;
end
function [mn, mx, avg] = stats(v)
  mn = min(v);
  mx = max(v);
  avg = sum(v) / numel(v);
end
[s, p] = sum_prod(3, 4);
printf("%d %d\n", s, p);
only = sum_prod(3, 4);
printf("%d\n", only);
[a, b, c] = stats([4 8 6]);
printf("%d %d %d\n", a, b, c);
[a, b] = stats([1 2 3 10]);
printf("%d %d\n", a, b);
printf("%d\n", sum_prod(5, 6) + 1);
[q, r] = deal(floor(17 / 5), mod(17, 5));
printf("%d %d\n", q, r);
[v(1), v(2)] = sum_prod(1, 2);
disp(v);
[m, idx] = max([3 9 4]);
printf("%d %d\n", m, idx);
[rr, cc] = size(ones(2, 5));
printf("%d %d\n", rr, cc);
