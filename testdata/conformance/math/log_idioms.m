% logarithm and floor-division idioms
printf("%d\n", floor(log10(12345)) + 1);
printf("%d\n", numel(num2str(12345)));
printf("%d %d\n", floor(log10(999)), floor(log10(1000)));
printf("%d\n", log2(1024) == 10);
printf("%d %d %d\n", nextpow2(100), nextpow2(64), nextpow2(65));
[f, e] = log2(8);
printf("%g %d\n", f, e);
printf("%d %d\n", floor(17 / 5), 17 - 5 * floor(17 / 5));
printf("%d %d\n", fix(-17 / 5), floor(-17 / 5));
n = 98765;
s = 0;
while n > 0
  s += mod(n, 10);
  n = floor(n / 10);
end
printf("%d\n", s);
n = 12345;
r = 0;
while n > 0
  r = r * 10 + mod(n, 10);
  n = floor(n / 10);
end
printf("%d\n", r);
printf("%d %d\n", floor(log2(255)) + 1, floor(log2(256)) + 1);
printf("%d\n", 10^floor(log10(4567)));
printf("%d\n", round(4567 / 100) * 100);
