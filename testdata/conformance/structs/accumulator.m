% structs as accumulators
words = {'the', 'cat', 'the', 'dog', 'the', 'cat'};
counts = struct();
for k = 1:numel(words)
  w = words{k};
  if isfield(counts, w)
    counts.(w) += 1;
  else
    counts.(w) = 1;
  end
end
f = fieldnames(counts);
for k = 1:numel(f)
  printf("%s %d\n", f{k}, counts.(f{k}));
end
stats = struct('n', 0, 'sum', 0, 'max', -Inf);
for x = [4 9 2 7]
  stats.n += 1;
  stats.sum += x;
  stats.max = max(stats.max, x);
end
printf("%d %d %d %.2f\n", stats.n, stats.sum, stats.max, stats.sum / stats.n);
inventory = struct('item', {'bolt', 'nut'}, 'qty', {10, 0});
for k = 1:numel(inventory)
  if inventory(k).qty == 0
    status = 'out';
  else
    status = 'ok';
  end
  printf("%s %s\n", inventory(k).item, status);
end
