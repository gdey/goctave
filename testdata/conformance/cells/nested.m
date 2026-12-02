1;
% cells inside cells
function d = depth(c)
  d = 0;
  if iscell(c)
    d = 1;
    for k = 1:numel(c)
      d = max(d, 1 + depth(c{k}));
    end
  end
end
c = {1, {2, {3, 'deep'}}};
printf("%s\n", c{2}{2}{2});
printf("%d %d\n", numel(c{2}), c{2}{1});
printf("%d\n", c{2}{2}{1});
c{2}{2}{2} = 'changed';
disp(c{2}{2}{2});
printf("%d %d\n", iscell(c{2}), iscell(c{2}{1}));
n = {{1, 2}, {3, 4, 5}};
printf("%d ", cellfun(@numel, n));
printf("\n");
total = 0;
for k = 1:numel(n)
  for j = 1:numel(n{k})
    total += n{k}{j};
  end
end
printf("%d\n", total);
m = {};
m{2}{3} = 'x';
printf("%d %d %d\n", numel(m), numel(m{2}), isempty(m{1}));
t = {'a', {'b', {'c'}}};
printf("%d %d %d\n", depth(t), depth(5), depth({}));
flat = [n{:}];
printf("%d %s %d\n", numel(flat), class(flat), sum([flat{:}]));
