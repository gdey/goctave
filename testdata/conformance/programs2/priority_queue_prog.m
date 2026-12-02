% binary min-heap priority queue on a matrix of [priority id] rows
1;
function h = heap_push(h, pr, id)
  h(end+1, :) = [pr id];
  k = rows(h);
  while k > 1
    parent = floor(k / 2);
    if h(parent, 1) <= h(k, 1), break; end
    h([parent k], :) = h([k parent], :);
    k = parent;
  end
end
function [h, item] = heap_pop(h)
  item = h(1, :);
  h(1, :) = h(end, :);
  h(end, :) = [];
  n = rows(h);
  k = 1;
  while true
    l = 2 * k; r = l + 1; m = k;
    if l <= n && h(l, 1) < h(m, 1), m = l; end
    if r <= n && h(r, 1) < h(m, 1), m = r; end
    if m == k, break; end
    h([m k], :) = h([k m], :);
    k = m;
  end
end
h = zeros(0, 2);
prios = [5 3 8 1 9 2 7];
for k = 1:numel(prios)
  h = heap_push(h, prios(k), k);
end
size(h)
top = h(1, :)
heap_ok = all(arrayfun(@(k) h(floor(k / 2), 1) <= h(k, 1), 2:rows(h)))
order = [];
ids = [];
while !isempty(h)
  [h, item] = heap_pop(h);
  order(end+1) = item(1);
  ids(end+1) = item(2);
end
order
ids
isequal(order, sort(prios))
size(h)
tasks = {'write', 'test', 'deploy', 'plan'};
tp = [3 2 4 1];
h = zeros(0, 2);
for k = 1:4
  h = heap_push(h, tp(k), k);
end
while rows(h) > 0
  [h, item] = heap_pop(h);
  printf("%d:%s ", item(1), tasks{item(2)});
end
printf("\n");
data = [9 4 7 1 8 2];
h = zeros(0, 2);
for v = data, h = heap_push(h, v, 0); end
k_smallest = zeros(1, 3);
for k = 1:3
  [h, item] = heap_pop(h);
  k_smallest(k) = item(1);
end
k_smallest
remaining = sort(h(:, 1))'
printf("done\n");
