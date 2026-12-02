% cell arrays of function handles
ops = {@sin, @cos, @(x) x^2};
names = {'sin', 'cos', 'sq'};
for k = 1:numel(ops)
  printf("%s(0)=%d\n", names{k}, ops{k}(0));
end
fs = {@(a, b) a + b, @(a, b) a * b, @max};
results = cellfun(@(f) f(3, 4), fs);
disp(results);
table = {'add', @plus; 'sub', @minus};
for r = 1:rows(table)
  printf("%s: %d\n", table{r, 1}, table{r, 2}(10, 4));
end
h = ops{3};
printf("%d\n", h(5));
printf("%d\n", is_function_handle(ops{1}));
composed = 2;
steps = {@(x) x + 1, @(x) x * 10};
for k = 1:2
  composed = steps{k}(composed);
end
printf("%d\n", composed);
printf("%s\n", func2str(ops{1}));
disp(cellfun(@is_function_handle, {@sin, 1, 'a'}));
