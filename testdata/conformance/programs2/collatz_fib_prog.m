% Collatz statistics and Fibonacci with int64 saturation
1;
function n = collatz_len(x)
  n = 0;
  while x != 1
    if mod(x, 2) == 0
      x = x / 2;
    else
      x = 3 * x + 1;
    end
    n++;
  end
end
lens = arrayfun(@collatz_len, 1:30)
[longest, at] = max(lens)
total_steps = sum(lens)
seq = 27; peak = 27; steps = 0;
while seq != 1
  if mod(seq, 2), seq = 3 * seq + 1; else, seq /= 2; end
  peak = max(peak, seq);
  steps++;
end
printf("27: %d steps, peak %d\n", steps, peak);
hist_counts = histc(lens, 0:20:120)
f = zeros(1, 20);
f(1:2) = 1;
for k = 3:20
  f(k) = f(k-1) + f(k-2);
end
f
ratio = f(20) / f(19);
printf("ratio %.10f\n", ratio);
a = int64(1); b = int64(1); n = 2;
while b < intmax('int64')
  t = a + b;
  a = b;
  b = t;
  n++;
end
printf("int64 saturates at fib index %d\n", n);
b
a
class(b)
b == intmax('int64')
fd = [1 1];
while fd(end) < flintmax
  fd(end+1) = fd(end) + fd(end-1);
end
last_exact_index = numel(fd) - 1
printf("%d\n", fd(end-1));
u = uint8(1); v = uint8(1); k = 2;
while v < 255
  t = u + v; u = v; v = t; k++;
end
printf("uint8 saturates at index %d with value %d\n", k, v);
even_sum = sum(f(mod(f, 2) == 0))
gcd(f(12), f(18)) == f(gcd(12, 18))
digits_f20 = num2str(f(20)) - '0'
printf("done\n");
