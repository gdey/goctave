% sorting and set operations on cell arrays of strings
c = {'pear', 'apple', 'fig', 'apple'};
s = sort(c);
printf("%s ", s{:});
printf("\n");
u = unique(c);
printf("%d: ", numel(u));
printf("%s ", u{:});
printf("\n");
printf("%d\n", ismember('fig', c));
[tf, loc] = ismember({'fig', 'kiwi'}, c);
disp(tf);
disp(loc);
[u, i, j] = unique(c);
printf("%d ", j);
printf("\n");
d = setdiff(c, {'apple'});
printf("%s ", d{:});
printf("\n");
n = union({'b', 'a'}, {'c', 'a'});
printf("%s ", n{:});
printf("\n");
x = intersect({'a', 'b', 'c'}, {'b', 'c', 'd'});
printf("%s ", x{:});
printf("\n");
[s, idx] = sort({'b', 'c', 'a'});
disp(idx);
printf("%d\n", numel(unique({'x', 'x', 'x'})));
for k = 1:numel(u)
  printf("%s=%d ", u{k}, sum(strcmp(c, u{k})));
end
printf("\n");
