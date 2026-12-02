1;
% dispatching on the class of cell contents
function r = describe(x)
  switch class(x)
    case 'double'
      r = sprintf('number(%d)', numel(x));
    case 'char'
      r = sprintf('text(%s)', x);
    case 'cell'
      r = sprintf('cell(%d)', numel(x));
    case 'logical'
      r = 'flag';
    otherwise
      r = class(x);
  end
end
items = {42, 'hi', {1, 2}, true, [1 2 3], @sin, int8(1)};
for k = 1:numel(items)
  printf("%s ", describe(items{k}));
end
printf("\n");
nums = items(cellfun(@isnumeric, items));
printf("%d\n", numel(nums));
strs = items(cellfun(@ischar, items));
printf("%d\n", numel(strs));
printf("%d\n", isequal({1, 'a'}, {1, 'a'}));
printf("%d\n", isequal({1, 'a'}, {1, 'b'}));
copy = items;
copy{1} = 0;
printf("%d %d\n", items{1}, copy{1});
total = 0;
for k = 1:numel(items)
  if isnumeric(items{k})
    total += sum(double(items{k}));
  end
end
printf("%d\n", total);
