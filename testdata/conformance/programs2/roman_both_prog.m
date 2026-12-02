% Roman numerals: integer to roman and back
1;
function s = to_roman(n)
  vals = [1000 900 500 400 100 90 50 40 10 9 5 4 1];
  syms = {'M', 'CM', 'D', 'CD', 'C', 'XC', 'L', 'XL', 'X', 'IX', 'V', 'IV', 'I'};
  s = '';
  for k = 1:numel(vals)
    while n >= vals(k)
      s = [s syms{k}];
      n -= vals(k);
    end
  end
end
function n = from_roman(s)
  map = zeros(1, 128);
  map('IVXLCDM') = [1 5 10 50 100 500 1000];
  v = map(double(s));
  n = 0;
  for k = 1:numel(v)
    if k < numel(v) && v(k) < v(k+1)
      n -= v(k);
    else
      n += v(k);
    end
  end
end
for n = [1 4 9 14 40 90 400 1994 2024 3999]
  r = to_roman(n);
  printf("%4d %-12s %d\n", n, r, from_roman(r));
end
r = to_roman(1987)
back = from_roman('MCMLXXXVII')
ok = all(arrayfun(@(n) from_roman(to_roman(n)) == n, 1:500))
lens = arrayfun(@(n) numel(to_roman(n)), 1:100);
[mx, at] = max(lens)
longest = to_roman(at)
table = arrayfun(@to_roman, 1:10, 'UniformOutput', false)
total = from_roman('XLII') + from_roman('VIII')
sum_roman = to_roman(total)
valid = @(s) strcmp(to_roman(from_roman(s)), s);
valid('XIV')
valid('IIII')
valid('VX')
sorted = sort(cellfun(@from_roman, {'X', 'IV', 'C', 'XL', 'I'}))
printf("done\n");
