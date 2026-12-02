1;
% control flow combined with recursion and loops
function r = collatz_len(n)
  r = 1;
  while n != 1
    if mod(n, 2)
      n = 3 * n + 1;
    else
      n /= 2;
    end
    r++;
  end
end
function r = is_prime(n)
  r = n > 1;
  for d = 2:floor(sqrt(n))
    if mod(n, d) == 0
      r = false;
      return;
    end
  end
end
best = 0; arg = 0;
for n = 1:30
  len = collatz_len(n);
  if len > best
    best = len;
    arg = n;
  end
end
printf("%d %d\n", arg, best);
for n = 1:20
  if is_prime(n)
    printf("%d ", n);
  end
end
printf("\n");
count = 0;
n = 2;
do
  if is_prime(n), count++; end
  n++;
until count == 10
printf("%d\n", n - 1);
