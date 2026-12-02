% for over a cell array yields 1x1 cells
c = {1, 'two', [3 4 5]};
for item = c
  printf("%s %d ", class(item), numel(item));
  v = item{1};
  printf("%s %d\n", class(v), numel(v));
end
names = {'ann', 'bob', 'cy'};
for k = 1:numel(names)
  printf("%d:%s\n", k, names{k});
end
total = 0;
for item = {10, 20, 30}
  total += item{1};
end
printf("%d\n", total);
n = 0;
for item = {}
  n++;
end
printf("%d\n", n);
