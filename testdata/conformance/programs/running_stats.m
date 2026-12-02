1;
% running statistics kept in persistent variables
function [n, avg, mx] = track(x)
  persistent count total largest
  if isempty(count)
    count = 0;
    total = 0;
    largest = -Inf;
  end
  if nargin > 0
    count++;
    total += x;
    largest = max(largest, x);
  end
  n = count;
  avg = total / max(count, 1);
  mx = largest;
end
function r = moving_average(x, window)
  persistent buffer
  if nargin == 0
    buffer = [];
    r = [];
    return;
  end
  buffer(end + 1) = x;
  if numel(buffer) > window
    buffer(1) = [];
  end
  r = mean(buffer);
end
for x = [4 8 15 16 23 42]
  [n, avg, mx] = track(x);
  printf("n=%d avg=%.3f max=%d\n", n, avg, mx);
end
[n, avg] = track();
printf("%d %.1f\n", n, avg);
for x = [10 20 30 40 50]
  printf("%.2f ", moving_average(x, 3));
end
printf("\n");
moving_average();
printf("%.2f\n", moving_average(7, 3));
