% finite series
printf("%.4f\n", sum(1 ./ (1:1000) .^ 2));
k = 0:999;
printf("%.4f\n", 4 * sum((-1) .^ k ./ (2 * k + 1)));
printf("%.6f\n", sum(1 ./ factorial(0:10)));
printf("%.4f\n", sum(0.5 .^ (0:10)));
printf("%d %d\n", sum(1:100), sum((1:10) .^ 2));
printf("%d\n", sum((1:10) .^ 3) == sum(1:10)^2);
printf("%d\n", prod(1:10));
printf("%.4f\n", sum(1 ./ (1:10)));
n = 1:1000;
printf("%.4f\n", sum((-1) .^ (n + 1) ./ n));
s = 0;
term = 1;
count = 0;
while term > 1e-6
  s += term;
  term /= 2;
  count++;
end
printf("%d %.4f\n", count, s);
