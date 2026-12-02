% integer arithmetic exercises
d = find(mod(28, 1:28) == 0);
disp(d);
printf("%d\n", sum(d));
a = 1071; b = 462;
x = a; y = b;
while y != 0
  t = mod(x, y);
  x = y;
  y = t;
end
printf("%d %d\n", x, a * b / x);
printf("%d\n", x == gcd(a, b) && a * b / x == lcm(a, b));
n = 12321;
digits = num2str(n) - '0';
printf("%d\n", isequal(digits, fliplr(digits)));
printf("%d\n", sum(isprime(1:100)));
printf("%d\n", sum(num2str(2^15) - '0'));
n = 37;
bits = '';
while n > 0
  bits = [char('0' + mod(n, 2)) bits];
  n = floor(n / 2);
end
disp(bits);
printf("%d\n", floor(sqrt(50)));
base = 3; ex = 200; m = 13; result = 1;
while ex > 0
  if mod(ex, 2) == 1
    result = mod(result * base, m);
  end
  base = mod(base * base, m);
  ex = floor(ex / 2);
end
printf("%d\n", result);
tri = cumsum(1:10);
disp(tri(end - 2:end));
