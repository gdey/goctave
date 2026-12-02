1;
% converting numbers between bases by hand
function s = to_base(n, base)
  digits = "0123456789ABCDEF";
  if n == 0
    s = "0";
    return;
  end
  s = "";
  while n > 0
    s = [digits(mod(n, base) + 1) s];
    n = floor(n / base);
  end
end
function n = from_base(s, base)
  digits = "0123456789ABCDEF";
  n = 0;
  for ch = upper(s)
    n = n * base + (find(digits == ch) - 1);
  end
end
for n = [0 5 10 255 1000]
  printf("%4d: bin %-10s oct %-4s hex %s\n", n, to_base(n, 2), to_base(n, 8), to_base(n, 16));
end
printf("%d %d %d\n", from_base("1010", 2), from_base("ff", 16), from_base("777", 8));
printf("%d\n", strcmp(to_base(1234, 2), dec2bin(1234)));
printf("%d\n", strcmp(to_base(48879, 16), dec2hex(48879)));
printf("%d\n", from_base(to_base(98765, 7), 7));
printf("%s %s\n", to_base(35, 16), to_base(35, 2));
