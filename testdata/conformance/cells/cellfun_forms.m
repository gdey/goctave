% cellfun call forms
c = {[1 2 3], 'ab', [], {1, 2}};
disp(cellfun(@numel, c));
disp(cellfun('isempty', c));
disp(cellfun(@ischar, c));
disp(cellfun(@iscell, c));
k = cellfun(@class, c, 'UniformOutput', false);
printf("%s ", k{:});
printf("\n");
disp(cellfun(@(x) x * 2, {1, 2, 3}));
r = cellfun(@(x, y) [x y], {'a', 'b'}, {'c', 'd'}, 'UniformOutput', false);
printf("%s %s\n", r{:});
printf("%d\n", isempty(cellfun(@isempty, {})));
[mn, mx] = cellfun(@(v) deal(min(v), max(v)), {[3 1 2], [9 7]});
printf("%d %d %d %d\n", mn, mx);
s = cellfun(@(v) sum(v), {[1 2], [3 4 5]});
disp(s);
m = cellfun(@(x) x', {[1 2], [3 4]}, 'UniformOutput', false);
printf("%d %d\n", size(m{1}));
printf("%d %d\n", size(cellfun(@numel, {1, 2; 3, 4})));
disp(cellfun(@length, {'a', 'bb'; 'ccc', ''}));
try
  bad = cellfun(@(x) [x x], {1, 2});
catch
  disp("caught non-uniform");
end
disp(class(cellfun(@numel, c)));
