% prime sieve and factorisation tables
1;
function p = sieve(n)
  is_p = true(1, n);
  is_p(1) = false;
  for k = 2:floor(sqrt(n))
    if is_p(k)
      is_p(k*k:k:n) = false;
    end
  end
  p = find(is_p);
end
function f = trial_factor(n)
  f = [];
  d = 2;
  while d * d <= n
    while mod(n, d) == 0
      f(end+1) = d;
      n = n / d;
    end
    d++;
  end
  if n > 1
    f(end+1) = n;
  end
end
p = sieve(60)
isequal(p, primes(60))
count_100 = numel(sieve(100))
gaps = diff(sieve(100));
max_gap = max(gaps)
twin_starts = p(find(diff(p) == 2))
for n = [12 97 360 1001 1024 9999]
  f = trial_factor(n);
  printf("%5d = %s\n", n, strjoin(arrayfun(@num2str, f, 'UniformOutput', false), ' x '));
end
f = trial_factor(360)
[bases, ~, idx] = unique(f);
exps = accumarray(idx(:), 1)'
bases
ndivisors = prod(exps + 1)
divisors = find(mod(360, 1:360) == 0);
numel(divisors)
divisors(1:8)
perfect = [];
for n = 2:500
  if sum(find(mod(n, 1:n-1) == 0)) == n
    perfect(end+1) = n;
  end
end
perfect
phi = arrayfun(@(n) sum(gcd(1:n, n) == 1), 1:12)
goldbach = zeros(0, 3);
ps = sieve(50);
for n = 10:10:40
  for a = ps
    if a > n / 2, break; end
    if any(ps == n - a)
      goldbach(end+1, :) = [n a n - a];
      break;
    end
  end
end
goldbach
mersenne = 2 .^ [2 3 5 7] - 1
all(isprime(mersenne))
printf("done\n");
