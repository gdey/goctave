1;
% Roman numerals in both directions
function s = to_roman(n)
  vals = [1000 900 500 400 100 90 50 40 10 9 5 4 1];
  syms = {"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"};
  s = "";
  for k = 1:numel(vals)
    while n >= vals(k)
      s = [s syms{k}];
      n -= vals(k);
    end
  end
end
function n = from_roman(s)
  map = struct("I", 1, "V", 5, "X", 10, "L", 50, "C", 100, "D", 500, "M", 1000);
  n = 0;
  for k = 1:length(s)
    v = map.(s(k));
    if k < length(s) && v < map.(s(k + 1))
      n -= v;
    else
      n += v;
    end
  end
end
for n = [1 4 9 14 40 90 400 1994 2024 3999]
  r = to_roman(n);
  printf("%4d %-10s %d\n", n, r, from_roman(r));
end
ok = true;
for n = 1:500
  if from_roman(to_roman(n)) != n
    ok = false;
  end
end
printf("%d\n", ok);
