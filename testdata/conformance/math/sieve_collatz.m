1;
% number-theory loops
function len = collatz(n)
  len = 0;
  while n != 1
    if mod(n, 2) == 0
      n = n / 2;
    else
      n = 3 * n + 1;
    end
    len++;
  end
end
n = 50;
is_p = true(1, n);
is_p(1) = false;
for k = 2:floor(sqrt(n))
  if is_p(k)
    is_p(k * k:k:n) = false;
  end
end
p = find(is_p);
printf("%d ", p); printf("\n");
printf("%d\n", numel(p));
printf("%d ", arrayfun(@collatz, 1:10)); printf("\n");
twins = 0;
for k = 1:numel(p) - 1
  if p(k + 1) - p(k) == 2
    twins++;
  end
end
printf("%d\n", twins);
for m = 2:500
  if sum(find(mod(m, 1:m - 1) == 0)) == m
    printf("%d ", m);
  end
end
printf("\n");
a = 1071; b = 462;
while b != 0
  [a, b] = deal(b, mod(a, b));
end
printf("%d\n", a);
