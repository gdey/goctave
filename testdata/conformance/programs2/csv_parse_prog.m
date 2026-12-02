% CSV-like parsing from a string with strsplit and str2double
data = sprintf("name,qty,price\nwidget,4,2.50\ngadget,10,1.25\ngizmo,,7\nthing,3,abc\n");
lines = strsplit(strtrim(data), "\n");
header = strsplit(lines{1}, ',')
nrows = numel(lines) - 1
records = struct('name', {}, 'qty', {}, 'price', {});
for k = 2:numel(lines)
  parts = strsplit(lines{k}, ',', 'CollapseDelimiters', false);
  rec.name = parts{1};
  rec.qty = str2double(parts{2});
  rec.price = str2double(parts{3});
  records(end+1) = rec;
end
size(records)
records(1)
for k = 1:numel(records)
  r = records(k);
  if isnan(r.qty) || isnan(r.price)
    printf("%-8s invalid row\n", r.name);
  else
    printf("%-8s %3d x %6.2f = %7.2f\n", r.name, r.qty, r.price, r.qty * r.price);
  end
end
qty = [records.qty]
price = [records.price]
valid = !isnan(qty) & !isnan(price)
total = sum(qty(valid) .* price(valid));
printf("total: %.2f\n", total);
names = {records.name}
[~, order] = sort(names);
sorted_names = names(order)
table = cell(numel(records), 3);
for k = 1:numel(records)
  table(k, :) = {records(k).name, records(k).qty, records(k).price};
end
table
col2 = cell2mat(table(valid, 2))'
out = '';
for k = find(valid)
  out = [out sprintf('%s;%d;%.2f|', records(k).name, records(k).qty, records(k).price)];
end
out
fields = regexp('a, b ,c,, d', '\s*,\s*', 'split')
nums = cellfun(@str2double, strsplit('1.5;2;x;4e2', ';'))
printf("done\n");
