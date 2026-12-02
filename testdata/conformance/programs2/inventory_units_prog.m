% inventory with nested structs and dynamic fields; unit conversion table
inv = struct();
items = {'bolt', 120, 0.25; 'nut', 300, 0.1; 'gear', 15, 12.5; 'belt', 0, 8};
for k = 1:rows(items)
  name = items{k, 1};
  inv.(name) = struct('qty', items{k, 2}, 'price', items{k, 3}, 'history', {{}});
end
fieldnames(inv)'
inv.gear
inv.bolt.qty -= 20;
inv.bolt.history{end+1} = 'sold 20';
inv.belt.qty += 5;
inv.belt.history{end+1} = 'restocked 5';
inv.belt.history{end+1} = 'audited';
inv.bolt
inv.belt.history
names = fieldnames(inv);
value = 0;
for k = 1:numel(names)
  it = inv.(names{k});
  line_value = it.qty * it.price;
  value += line_value;
  printf("%-5s %4d @ %6.2f = %8.2f (%d events)\n", names{k}, it.qty, it.price, line_value, numel(it.history));
end
printf("total value %.2f\n", value);
qtys = structfun(@(s) s.qty, inv)'
low = names(qtys < 20)'
inv = rmfield(inv, 'nut');
isfield(inv, {'nut', 'gear'})
inv.('washer') = struct('qty', 500, 'price', 0.02, 'history', {{}});
numfields(inv)
sorted_inv = orderfields(inv);
fieldnames(sorted_inv)'
units = {'mm', 'cm', 'in', 'ft', 'm'};
to_m = [0.001 0.01 0.0254 0.3048 1];
printf("%6s", ' ', units{:}); printf("\n");
for r = 1:numel(units)
  printf("%6s", units{r});
  printf("%6.3g", to_m(r) ./ to_m);
  printf("\n");
end
conv_row = cellfun(@(u, f) sprintf('1 m = %.4g %s', 1 / f, u), units, num2cell(to_m), 'UniformOutput', false);
printf("%s\n", conv_row{:});
c2f = @(c) c * 9 / 5 + 32;
temps = [-40 0 37 100];
table = [temps; c2f(temps)]
labels = arrayfun(@(c) sprintf('%dC=%gF', c, c2f(c)), temps, 'UniformOutput', false)
printf("done\n");
