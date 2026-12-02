% Sieve of Eratosthenes and related number theory.
limit = 100;
is_prime = true(1, limit);
is_prime(1) = false;
for p = 2:floor(sqrt(limit))
  if is_prime(p)
    is_prime(p*p:p:limit) = false;
  end
end
primes_found = find(is_prime);
printf('%d primes below %d\n', numel(primes_found), limit);
twins = primes_found(diff(primes_found) == 2);
gaps = diff(primes_found);
[biggest, where] = max(gaps);
n = 600851475143; f = 2; factors = [];
while n > 1
  if mod(n, f) == 0
    factors(end+1) = f;
    n /= f;
  else
    f += 1 + (f > 2);
  end
end
collatz = @(n) (mod(n, 2) == 0) * (n / 2) + (mod(n, 2) == 1) * (3*n + 1);
len = 0; c = 27;
while c ~= 1, c = collatz(c); len++; end
perfect = [];
for k = 2:500
  d = 1:k-1;
  if sum(d(mod(k, d) == 0)) == k, perfect = [perfect k]; end
end
bits = dec2bin(255) - '0';
