1;
% binary search with a step counter
function [idx, steps] = bsearch(v, target)
  lo = 1;
  hi = numel(v);
  idx = 0;
  steps = 0;
  while lo <= hi
    steps++;
    mid = floor((lo + hi) / 2);
    if v(mid) == target
      idx = mid;
      return;
    elseif v(mid) < target
      lo = mid + 1;
    else
      hi = mid - 1;
    end
  end
end
v = 3:3:60;
for t = [3 30 60 33 31 0 100]
  [idx, steps] = bsearch(v, t);
  printf("target %3d: index %2d after %d steps\n", t, idx, steps);
end
big = 1:1000;
worst = 0;
for t = [1 500 1000 737 2]
  [~, s] = bsearch(big, t);
  worst = max(worst, s);
end
printf("%d %d\n", worst, ceil(log2(1001)));
[idx, steps] = bsearch([], 5);
printf("%d %d\n", idx, steps);
